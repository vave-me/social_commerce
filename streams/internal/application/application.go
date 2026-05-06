package application

import (
	"context"
	"middleman/internal/ddd"
	"middleman/streams/internal/application/commands"
	"middleman/streams/internal/application/queries"
	"middleman/streams/internal/domain"
)

type (
	App interface {
		Commands
		Queries
	}

	Commands interface {
		// Basic stream commands - matching products pattern
		CreateStream(ctx context.Context, cmd commands.CreateStream) error
		UpdateStream(ctx context.Context, cmd commands.UpdateStream) error
		PublishStream(ctx context.Context, cmd commands.PublishStream) error
		ArchiveStream(ctx context.Context, cmd commands.ArchiveStream) error
		RemoveStream(ctx context.Context, cmd commands.RemoveStream) error
		SetStreamPricing(ctx context.Context, cmd commands.SetStreamPricing) error
		CreateLiveStream(ctx context.Context, cmd commands.CreateLiveStream) error
		StartLiveStream(ctx context.Context, cmd commands.StartLiveStream) error
		StopLiveStream(ctx context.Context, cmd commands.StopLiveStream) error
		AddViewer(ctx context.Context, cmd commands.AddViewer) error
		RemoveViewer(ctx context.Context, cmd commands.RemoveViewer) error

		// Webhook-related commands
		UpdateStreamStatus(ctx context.Context, cmd commands.UpdateStreamStatus) error
		UpdateStreamTranscoding(ctx context.Context, cmd commands.UpdateStreamTranscoding) error
		StartStream(ctx context.Context, cmd commands.StartStream) error
		StopStream(ctx context.Context, cmd commands.StopStream) error

		// Metrics commands
		RecordViewerMetrics(ctx context.Context, cmd commands.RecordViewerMetrics) error
	}

	Queries interface {
		// Basic stream queries - matching products pattern
		GetCatalog(ctx context.Context, query queries.GetCatalog) ([]*domain.CatalogStream, int64, error)
		GetStream(ctx context.Context, query queries.GetStream) (*domain.CatalogStream, error)
		GetStreams(ctx context.Context, query queries.GetStreams) ([]*domain.CatalogStream, int64, error)
		GetStreamsByCategory(ctx context.Context, query queries.GetStreamsByCategory) ([]*domain.CatalogStream, int64, error)
		GetStreamsByUser(ctx context.Context, query queries.GetStreamsByUser) ([]*domain.CatalogStream, int64, error)
		GetStreamsWithFilters(ctx context.Context, query queries.GetStreamsWithFilters) ([]*domain.CatalogStream, int64, error)

		// Live stream queries - simplified
		GetLiveStream(ctx context.Context, query queries.GetLiveStream) (*domain.LiveStreamCatalogItem, error)
		GetActiveLiveStreams(ctx context.Context, query queries.GetActiveLiveStreams) ([]*domain.LiveStreamCatalogItem, error)

		// Stream session queries
		ValidateStreamKey(ctx context.Context, query queries.ValidateStreamKey) (*queries.ValidateStreamKeyResult, error)
		GetStreamSession(ctx context.Context, query queries.GetStreamSession) (*queries.StreamSessionResult, error)
	}

	Application struct {
		appCommands
		appQueries
	}

	appCommands struct {
		// Basic stream command handlers - matching products pattern
		commands.CreateStreamHandler
		commands.UpdateStreamHandler
		commands.PublishStreamHandler
		commands.ArchiveStreamHandler
		commands.RemoveStreamHandler
		commands.SetStreamPricingHandler

		// Live stream command handlers - simplified
		commands.CreateLiveStreamHandler
		commands.StartLiveStreamHandler
		commands.StopLiveStreamHandler
		commands.AddViewerHandler
		commands.RemoveViewerHandler

		// Webhook-related command handlers
		commands.UpdateStreamStatusHandler
		commands.UpdateStreamTranscodingHandler
		commands.StartStreamHandler
		commands.StopStreamHandler

		// Metrics command handlers
		commands.RecordViewerMetricsHandler
	}

	appQueries struct {
		// Basic stream query handlers - matching products pattern
		queries.GetCatalogHandler
		queries.GetStreamHandler
		queries.GetStreamsHandler
		queries.GetStreamsByCategoryHandler
		queries.GetStreamsByUserHandler
		queries.GetStreamsWithFiltersHandler

		// Live stream query handlers - simplified
		queries.GetLiveStreamHandler
		queries.GetActiveLiveStreamsHandler

		// Stream session query handlers
		queries.ValidateStreamKeyHandler
		queries.GetStreamSessionHandler
	}
)

var _ App = (*Application)(nil)

func New(
	streamRepo domain.StreamRepository,
	liveStreamRepo domain.LiveStreamRepository,
	catalogRepo domain.StreamCatalogRepository,
	liveCatalogRepo domain.LiveStreamCatalogRepository,
	sessionRepo domain.StreamSessionRepository,
	publisher ddd.EventPublisher[ddd.Event],
) *Application {
	return &Application{
		appCommands: appCommands{
			// Basic stream commands - matching products pattern
			CreateStreamHandler:     commands.NewCreateStreamHandler(streamRepo, catalogRepo, publisher),
			UpdateStreamHandler:     commands.NewUpdateStreamHandler(streamRepo, publisher),
			PublishStreamHandler:    commands.NewPublishStreamHandler(streamRepo, catalogRepo, publisher),
			ArchiveStreamHandler:    commands.NewArchiveStreamHandler(streamRepo, publisher),
			RemoveStreamHandler:     commands.NewRemoveStreamHandler(streamRepo, publisher),
			SetStreamPricingHandler: commands.NewSetStreamPricingHandler(streamRepo, publisher),

			// Live stream commands - simplified
			CreateLiveStreamHandler: commands.NewCreateLiveStreamHandler(liveStreamRepo, liveCatalogRepo, publisher),
			StartLiveStreamHandler:  commands.NewStartLiveStreamHandler(liveStreamRepo, publisher),
			StopLiveStreamHandler:   commands.NewStopLiveStreamHandler(liveStreamRepo, publisher),
			AddViewerHandler:        commands.NewAddViewerHandler(liveStreamRepo, publisher),
			RemoveViewerHandler:     commands.NewRemoveViewerHandler(liveStreamRepo, publisher),

			// Webhook-related commands
			UpdateStreamStatusHandler:      commands.NewUpdateStreamStatusHandler(streamRepo, catalogRepo, publisher),
			UpdateStreamTranscodingHandler: commands.NewUpdateStreamTranscodingHandler(streamRepo, catalogRepo, publisher),
			StartStreamHandler:             commands.NewStartStreamHandler(streamRepo, catalogRepo, publisher),
			StopStreamHandler:              commands.NewStopStreamHandler(streamRepo, catalogRepo, publisher),

			// Metrics commands
			RecordViewerMetricsHandler: commands.NewRecordViewerMetricsHandler(publisher),
		},
		appQueries: appQueries{
			// Basic stream queries - matching products pattern
			GetCatalogHandler:            queries.NewGetCatalogHandler(catalogRepo),
			GetStreamHandler:             queries.NewGetStreamHandler(catalogRepo),
			GetStreamsHandler:            queries.NewGetStreamsHandler(catalogRepo),
			GetStreamsByCategoryHandler:  queries.NewGetStreamsByCategoryHandler(catalogRepo),
			GetStreamsByUserHandler:      queries.NewGetStreamsByUserHandler(catalogRepo),
			GetStreamsWithFiltersHandler: queries.NewGetStreamsWithFiltersHandler(catalogRepo),

			// Live stream queries - simplified
			GetLiveStreamHandler:        queries.NewGetLiveStreamHandler(liveCatalogRepo),
			GetActiveLiveStreamsHandler: queries.NewGetActiveLiveStreamsHandler(liveCatalogRepo),

			// Stream session queries
			ValidateStreamKeyHandler: queries.NewValidateStreamKeyHandler(sessionRepo),
			GetStreamSessionHandler:  queries.NewGetStreamSessionHandler(sessionRepo),
		},
	}
}
