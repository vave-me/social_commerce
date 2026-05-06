package streams

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"middleman/internal/am"
	"middleman/internal/amotel"
	"middleman/internal/amprom"
	"middleman/internal/ddd"
	"middleman/internal/di"
	"middleman/internal/es"
	"middleman/internal/jetstream"
	pg "middleman/internal/postgres"
	"middleman/internal/postgresotel"
	"middleman/internal/registry"
	"middleman/internal/registry/serdes"
	"middleman/internal/streaming"
	"middleman/internal/system"
	"middleman/internal/tm"
	"middleman/streams/internal/application"
	"middleman/streams/internal/auth"
	"middleman/streams/internal/constants"
	"middleman/streams/internal/domain"
	"middleman/streams/internal/grpc"
	"middleman/streams/internal/handlers"
	"middleman/streams/internal/hls"
	"middleman/streams/internal/postgres"
	"middleman/streams/internal/rest"
	"middleman/streams/internal/webhooks"
	"middleman/streams/streamspb"

	"github.com/rs/zerolog"
	"go.uber.org/zap"
)

type Module struct{}

func (m *Module) Startup(ctx context.Context, mono system.Service) (err error) {
	return Root(ctx, mono)
}

func Root(ctx context.Context, svc system.Service) (err error) {

	container := di.New()
	// setup Driven adapters
	container.AddSingleton(constants.RegistryKey, func(c di.Container) (any, error) {
		reg := registry.New()
		if err := registrations(reg); err != nil {
			return nil, err
		}
		if err := streamspb.Registrations(reg); err != nil {
			return nil, err
		}
		return reg, nil
	})

	stream := jetstream.NewStream(svc.Config().Nats.Stream, svc.JS(), svc.Logger())

	container.AddSingleton(constants.DomainDispatcherKey, func(c di.Container) (any, error) {
		return ddd.NewEventDispatcher[ddd.Event](), nil
	})

	container.AddScoped(constants.DatabaseTransactionKey, func(c di.Container) (any, error) {
		return svc.DB().Begin()
	})
	sentCounter := amprom.SentMessagesCounter(constants.ServiceName)

	container.AddScoped(constants.MessagePublisherKey, func(c di.Container) (any, error) {
		tx := postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx))
		outboxStore := pg.NewOutboxStore(constants.OutboxTableName, tx)
		return am.NewMessagePublisher(
			stream,
			svc.Logger(),
			amotel.OtelMessageContextInjector(),
			sentCounter,
			tm.OutboxPublisher(outboxStore),
		), nil
	})
	container.AddSingleton(constants.MessageSubscriberKey, func(c di.Container) (any, error) {
		return am.NewMessageSubscriber(
			stream,
			svc.Logger(),
			amotel.OtelMessageContextExtractor(),
			amprom.ReceivedMessagesCounter(constants.ServiceName),
		), nil
	})
	container.AddScoped(constants.EventPublisherKey, func(c di.Container) (any, error) {
		return am.NewEventPublisher(
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.MessagePublisherKey).(am.MessagePublisher),
			svc.Logger(),
		), nil
	})
	container.AddScoped(constants.ReplyPublisherKey, func(c di.Container) (any, error) {
		return am.NewReplyPublisher(
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.MessagePublisherKey).(am.MessagePublisher),
			svc.Logger(),
		), nil
	})
	container.AddScoped(constants.InboxStoreKey, func(c di.Container) (any, error) {
		tx := postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx))
		return pg.NewInboxStore(constants.InboxTableName, tx), nil
	})
	container.AddScoped(constants.AggregateStoreKey, func(c di.Container) (any, error) {
		tx := postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx))
		reg := c.Get(constants.RegistryKey).(registry.Registry)
		return es.AggregateStoreWithMiddleware(
			pg.NewEventStore(constants.EventsTableName, tx, reg),
			pg.NewSnapshotStore(constants.SnapshotsTableName, tx, reg),
		), nil
	})

	container.AddScoped(constants.StreamsRepoKey, func(c di.Container) (any, error) {
		esRepo := es.NewAggregateRepository[*domain.Stream](
			domain.StreamAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		)
		return postgres.NewStreamRepository(esRepo), nil
	})

	container.AddScoped(constants.LiveStreamsRepoKey, func(c di.Container) (any, error) {
		esRepo := es.NewAggregateRepository[*domain.LiveStream](
			domain.LiveStreamAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		)
		return postgres.NewLiveStreamRepository(esRepo), nil
	})

	container.AddScoped(constants.RecordingRepoKey, func(c di.Container) (any, error) {
		esRepo := es.NewAggregateRepository[*domain.Recording](
			domain.RecordingAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		)
		return postgres.NewRecordingRepository(esRepo), nil
	})

	container.AddScoped(constants.SeriesRepoKey, func(c di.Container) (any, error) {
		esRepo := es.NewAggregateRepository[*domain.Series](
			domain.SeriesAggregate,
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.AggregateStoreKey).(es.AggregateStore),
		)
		return postgres.NewSeriesRepository(esRepo), nil
	})

	container.AddScoped(constants.StreamCatalogRepoKey, func(c di.Container) (any, error) {
		return postgres.NewStreamCatalogRepository(
			"streams", // table name
			postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx)),
		), nil
	})

	container.AddScoped(constants.LiveStreamCatalogRepoKey, func(c di.Container) (any, error) {
		return postgres.NewLiveStreamCatalogRepository(
			"live_streams", // table name
			postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx)),
		), nil
	})

	container.AddScoped(constants.StreamSessionRepoKey, func(c di.Container) (any, error) {
		return postgres.NewStreamSessionRepository(
			"stream_sessions", // table name
			postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx)),
		), nil
	})

	container.AddScoped(constants.ApplicationKey, func(c di.Container) (any, error) {
		return application.New(
			c.Get(constants.StreamsRepoKey).(domain.StreamRepository),
			c.Get(constants.LiveStreamsRepoKey).(domain.LiveStreamRepository),
			c.Get(constants.StreamCatalogRepoKey).(domain.StreamCatalogRepository),
			c.Get(constants.LiveStreamCatalogRepoKey).(domain.LiveStreamCatalogRepository),
			c.Get(constants.StreamSessionRepoKey).(domain.StreamSessionRepository),
			c.Get(constants.DomainDispatcherKey).(ddd.EventPublisher[ddd.Event]),
		), nil
	})
	container.AddScoped(constants.CatalogHandlersKey, func(c di.Container) (any, error) {
		return handlers.NewCatalogHandlers(
			c.Get(constants.StreamCatalogRepoKey).(domain.StreamCatalogRepository),
			c.Get(constants.LiveStreamCatalogRepoKey).(domain.LiveStreamCatalogRepository),
		), nil
	})

	container.AddScoped(constants.DomainEventHandlersKey, func(c di.Container) (any, error) {
		return handlers.NewDomainEventHandlers(c.Get(constants.EventPublisherKey).(am.EventPublisher)), nil
	})

	container.AddScoped(constants.CommandHandlersKey, func(c di.Container) (any, error) {
		return handlers.NewCommandHandlers(
			c.Get(constants.RegistryKey).(registry.Registry),
			c.Get(constants.ApplicationKey).(application.App),
			c.Get(constants.ReplyPublisherKey).(am.ReplyPublisher),
			tm.InboxHandler(c.Get(constants.InboxStoreKey).(tm.InboxStore)),
		), nil
	})

	outboxProcessor := tm.NewOutboxProcessor(
		stream,
		pg.NewOutboxStore(constants.OutboxTableName, svc.DB()),
	)

	if err = grpc.RegisterServerTx(container, svc.RPC()); err != nil {
		return err
	}

	// Register REST gateway for gRPC endpoints
	if err = rest.RegisterGateway(ctx, svc.Mux(), svc.Config().Rpc.Address()); err != nil {
		return err
	}

	// Register Swagger documentation
	if err = rest.RegisterSwagger(svc.Mux()); err != nil {
		return err
	}

	// Register webhook endpoints for streaming events
	// Get the application from the scoped container
	ctxScoped := container.Scoped(ctx)
	appInterface := di.Get(ctxScoped, constants.ApplicationKey)
	if app, ok := appInterface.(application.App); ok {
		rest.RegisterWebhookRoute(container, svc.Mux(), app)
	}

	// Generate test content for development environments
	if os.Getenv("ENVIRONMENT") != "production" {
		storagePath := os.Getenv("STREAMING_STORAGE_PATH")
		if storagePath == "" {
			storagePath = "/var/lib/streams/hls"
		}
		if err := os.MkdirAll(storagePath, 0755); err == nil {
			if err := rest.EnsureTestContent(storagePath); err != nil {
				return err
			}
		}
	}
	handlers.RegisterCatalogHandlersTx(container)
	handlers.RegisterDomainEventHandlersTx(container)

	if err = handlers.RegisterCommandHandlersTx(container); err != nil {
		return err
	}

	startOutboxProcessor(ctx, outboxProcessor, svc.Logger())

	// Initialize streaming components if enabled
	// This must be called BEFORE RegisterStreamingRoutes because it registers the HLS handler
	if err := initializeStreaming(ctx, container, svc); err != nil {
		// Don't fail the service if streaming fails to initialize
		return err
	}

	// Register streaming routes (HLS, health checks, etc.)
	// This handles both enabled and disabled streaming scenarios
	// Must be called AFTER initializeStreaming which registers the necessary dependencies
	if err = rest.RegisterStreamingRoutes(container, svc.Mux(), svc.Logger()); err != nil {
		return fmt.Errorf("failed to register streaming routes: %w", err)
	}

	return nil
}
func registrations(reg registry.Registry) (err error) {
	serde := serdes.NewJsonSerde(reg)

	// Register Stream aggregate
	if err = serde.Register(domain.Stream{}, func(v any) error {
		stream := v.(*domain.Stream)
		stream.Aggregate = es.NewAggregate("", domain.StreamAggregate)
		return nil
	}); err != nil {
		return
	}

	// Register LiveStream aggregate
	if err = serde.Register(domain.LiveStream{}, func(v any) error {
		stream := v.(*domain.LiveStream)
		stream.Aggregate = es.NewAggregate("", domain.LiveStreamAggregate)
		return nil
	}); err != nil {
		return
	}

	// Register Recording aggregate
	if err = serde.Register(&domain.Recording{}, func(v any) error {
		recording := v.(*domain.Recording)
		recording.Aggregate = es.NewAggregate("", domain.RecordingAggregate)
		return nil
	}); err != nil {
		return
	}

	// Register Series aggregate
	if err = serde.Register(domain.Series{}, func(v any) error {
		series := v.(*domain.Series)
		series.Aggregate = es.NewAggregate("", domain.SeriesAggregate)
		return nil
	}); err != nil {
		return
	}

	// Stream events - following products pattern: use serde.Register() not RegisterKey()
	if err = serde.Register(domain.StreamCreated{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamUpdated{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamPublished{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamArchived{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamDeleted{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamPriceSet{}); err != nil {
		return
	}
	if err = serde.Register(domain.UserAccessGranted{}); err != nil {
		return
	}
	if err = serde.Register(domain.UserAccessRevoked{}); err != nil {
		return
	}
	if err = serde.Register(domain.WatchProgressUpdated{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamViewed{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamRated{}); err != nil {
		return
	}

	// LiveStream events - following products pattern: use serde.Register()
	if err = serde.Register(domain.LiveStreamCreated{}); err != nil {
		return
	}
	if err = serde.Register(domain.LiveStreamStarted{}); err != nil {
		return
	}
	if err = serde.Register(domain.LiveStreamStopped{}); err != nil {
		return
	}
	if err = serde.Register(domain.LiveStreamConfigured{}); err != nil {
		return
	}
	if err = serde.Register(domain.ViewerJoined{}); err != nil {
		return
	}
	if err = serde.Register(domain.ViewerLeft{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamingConfigured{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamQualityChanged{}); err != nil {
		return
	}
	if err = serde.Register(domain.StreamHealthUpdated{}); err != nil {
		return
	}
	if err = serde.Register(domain.CDNEndpointAdded{}); err != nil {
		return
	}
	if err = serde.Register(domain.DRMConfigured{}); err != nil {
		return
	}

	// Snapshots
	if err = serde.RegisterKey(domain.StreamV1{}.SnapshotName(), domain.StreamV1{}); err != nil {
		return
	}

	return
}

func initializeStreaming(ctx context.Context, container di.Container, svc system.Service) error {
	// Check if streaming is enabled via environment variable
	enabled := os.Getenv("STREAMING_ENABLED") == "true"
	if !enabled {
		return nil
	}

	// Build streaming configuration from environment
	streamingConfig := &streaming.StreamingConfig{
		IngestPort:    1935, // RTMP port
		StreamingPort: 8040, // HLS HTTP port

		RTMPEnabled:   true,
		SRTEnabled:    os.Getenv("STREAMING_SRT_ENABLED") == "true",
		WebRTCEnabled: os.Getenv("STREAMING_WEBRTC_ENABLED") == "true",
		HLSEnabled:    true,
		DASHEnabled:   false,

		SegmentDuration:  2,  // 2 second segments for low latency
		PlaylistSize:     10, // Keep 10 segments in playlist
		StoragePath:      os.Getenv("STREAMING_STORAGE_PATH"),
		CDNUploadEnabled: os.Getenv("STREAMING_CDN_ENABLED") == "true",
		LowLatencyMode:   true,
		DVRWindowMinutes: 60,
		
		// FFmpeg configuration
		FFmpegPath: os.Getenv("FFMPEG_PATH"),

		// Default quality profiles
		QualityProfiles: []streaming.QualityProfile{
			{
				Name:         "1080p",
				Width:        1920,
				Height:       1080,
				Bitrate:      5000,
				AudioBitrate: 192,
				Framerate:    30,
				Codec:        "h264",
				Profile:      "high",
				Level:        "4.1",
				Preset:       "veryfast",
				Resolution:   "1920x1080",
			},
			{
				Name:         "720p",
				Width:        1280,
				Height:       720,
				Bitrate:      2500,
				AudioBitrate: 128,
				Framerate:    30,
				Codec:        "h264",
				Profile:      "main",
				Level:        "3.1",
				Preset:       "veryfast",
				Resolution:   "1280x720",
			},
			{
				Name:         "480p",
				Width:        854,
				Height:       480,
				Bitrate:      1000,
				AudioBitrate: 96,
				Framerate:    30,
				Codec:        "h264",
				Profile:      "main",
				Level:        "3.0",
				Preset:       "veryfast",
				Resolution:   "854x480",
			},
		},

		RequireAuth:     true,
		AllowedOrigins:  []string{"*"}, // TODO: Configure from env
		StreamKeyLength: 32,
	}

	// Set default storage path if not provided
	if streamingConfig.StoragePath == "" {
		streamingConfig.StoragePath = "/var/lib/streams/hls"
	}
	
	// Set default FFmpeg path if not provided
	if streamingConfig.FFmpegPath == "" {
		streamingConfig.FFmpegPath = "/usr/bin/ffmpeg"
	}

	// Add streaming server - use the existing one from StreamsSystem
	container.AddSingleton(constants.StreamingServerKey, func(c di.Container) (any, error) {
		// Type assert to StreamsService to access the streaming server
		streamsSvc, ok := svc.(system.StreamsService)
		if !ok {
			return nil, fmt.Errorf("service does not implement StreamsService interface")
		}

		// Get the existing streaming server that was already initialized by StreamsSystem
		server := streamsSvc.StreamingServer()
		if server == nil {
			return nil, fmt.Errorf("StreamingServer not initialized in StreamsSystem")
		}

		// Just register it in DI container - DON'T start it again!
		// The server is already running from system initialization

		return server, nil
	})

	// Add CDN manager if configured
	container.AddSingleton(constants.CDNManagerKey, func(c di.Container) (any, error) {
		cdnProvider := os.Getenv("STREAMING_CDN_PROVIDER")
		if cdnProvider == "" {
			return (*streaming.CDNManager)(nil), nil
		}

		cdnConfig := &streaming.CDNConfig{
			MinioEndpoint:  os.Getenv("MINIO_ENDPOINT"),
			MinioAccessKey: os.Getenv("MINIO_ACCESS_KEY_ID"),
			MinioSecretKey: os.Getenv("MINIO_SECRET_ACCESS_KEY"),
			MinioBucket:    os.Getenv("MINIO_BUCKET"),
			MinioUseSSL:    os.Getenv("MINIO_USE_SSL") == "true",

			CloudflareAccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
			CloudflareAPIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
			CloudflareZoneID:    os.Getenv("CLOUDFLARE_ZONE_ID"),
			CloudflareCDNDomain: os.Getenv("CLOUDFLARE_CDN_DOMAIN"),

			EnableCDNSync: streamingConfig.CDNUploadEnabled,
		}

		zapLogger, _ := zap.NewProduction()
		cdnManager, err := streaming.NewCDNManager(cdnConfig, zapLogger)
		if err != nil {
			zapLogger.Warn("Failed to initialize CDN manager, continuing without CDN", zap.Error(err))
			return (*streaming.CDNManager)(nil), nil
		}
		return cdnManager, nil
	})

	// Add HLS handler to container (but don't register routes here)
	// Routes are registered via RegisterStreamingRoutes in module Root
	container.AddSingleton(constants.HLSHandlerKey, func(c di.Container) (any, error) {
		streamingServer := c.Get(constants.StreamingServerKey).(*streaming.StreamingServer)
		cdnManager, _ := c.Get(constants.CDNManagerKey).(*streaming.CDNManager)

		handler, err := hls.NewHandler(streamingServer, cdnManager, svc.Logger())
		if err != nil {
			return nil, err
		}

		// Routes are registered in rest.RegisterStreamingRoutes, not here
		return handler, nil
	})

	// Add webhook manager for scoped transactions
	container.AddScoped(constants.WebhookManagerKey, func(c di.Container) (any, error) {
		logger := svc.Logger()
		webhookManager := webhooks.NewWebhookManager(logger)
		return webhookManager, nil
	})

	// Add webhook integration (singleton for global webhook handling)
	container.AddSingleton(constants.WebhookIntegrationKey, func(c di.Container) (any, error) {
		logger := svc.Logger()
		webhookIntegration := webhooks.NewStreamingWebhookIntegration(logger)

		// Start webhook delivery workers
		webhookIntegration.Start(ctx)

		// Register default webhook endpoints from environment (if configured)
		if webhookURL := os.Getenv("WEBHOOK_URL"); webhookURL != "" {
			endpoint := webhooks.WebhookEndpoint{
				URL:    webhookURL,
				Secret: os.Getenv("WEBHOOK_SECRET"),
				Active: true,
				// Subscribe to all events by default
				Events: []webhooks.EventType{},
			}
			if err := webhookIntegration.RegisterEndpoint(endpoint); err != nil {
				logger.Error().Err(err).Msg("Failed to register webhook endpoint")
			}
		}

		return webhookIntegration, nil
	})

	// Add stream authenticator
	container.AddSingleton(constants.StreamAuthenticatorKey, func(c di.Container) (any, error) {
		jwtSecret := os.Getenv("JWT_SECRET")
		if jwtSecret == "" {
			jwtSecret = "default-jwt-secret-change-in-production"
		}

		logger := svc.Logger()
		authenticator := auth.NewStreamAuthenticator(jwtSecret, logger)
		return authenticator, nil
	})

	return nil
}
func startOutboxProcessor(ctx context.Context, outboxProcessor tm.OutboxProcessor, logger zerolog.Logger) {
	go func() {
		logger.Debug().Msg("[STREAMS MODULE] Outbox processor started")
		err := outboxProcessor.Start(ctx)
		if err != nil {
			logger.Error().Err(err).Msg("[STREAMS MODULE] Outbox processor encountered an error")
		} else {
			logger.Info().Msg("[STREAMS MODULE] Outbox processor stopped normally")
		}
	}()
}
