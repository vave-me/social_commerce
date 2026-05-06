package constants

// ServiceName The name of this module/service
const ServiceName = "streams"

// GRPC Service Names
const (
	StreamsServiceName = "STREAMS"
)

// Dependency Injection Keys
const (
	RegistryKey                 = "registry"
	DomainDispatcherKey         = "domainDispatcher"
	DatabaseTransactionKey      = "tx"
	MessagePublisherKey         = "messagePublisher"
	MessageSubscriberKey        = "messageSubscriber"
	EventPublisherKey           = "eventPublisher"
	CommandPublisherKey         = "commandPublisher"
	ReplyPublisherKey           = "replyPublisher"
	AggregateStoreKey           = "aggregateStore"
	SagaStoreKey                = "sagaStore"
	InboxStoreKey               = "inboxStore"
	ApplicationKey              = "app"
	DomainEventHandlersKey      = "domainEventHandlers"
	IntegrationEventHandlersKey = "integrationEventHandlers"
	CommandHandlersKey          = "commandHandlers"
	ReplyHandlersKey            = "replyHandlers"
	RedisPoolKey                = "redisPool"
	CatalogHandlersKey          = "catalogHandlers"
	CatalogVariantHandlersKey   = "catalogVariantHandlers"
	SeriesHandlersKey           = "seriesHandlers"

	StreamsRepoKey = "streamsRepo"
	SeriesRepoKey  = "seriesRepo"
	RecordingRepoKey = "recordingRepo"
	CatalogRepoKey = "catalogRepo"
	CatalogVariantRepoKey = "catalogVariantRepo"
	StreamCatalogRepoKey = "streamCatalogRepo"
	LiveStreamCatalogRepoKey = "liveStreamCatalogRepo"
	
	// Live streaming keys
	LiveStreamsRepoKey = "liveStreamsRepo"
	StreamSessionRepoKey = "streamSessionRepo"
	
	// HLS Streaming keys
	StreamingServerKey      = "streamingServer"
	CDNManagerKey          = "cdnManager"
	HLSHandlerKey         = "hlsHandler"
	StreamManagerKey       = "streamManager"
	WebhookClientKey       = "webhookClient"
	WebhookIntegrationKey  = "webhookIntegration"
	WebhookManagerKey      = "webhookManager"
	StreamAuthenticatorKey = "streamAuthenticator"
	StreamingConfigKey     = "streamingConfig"
)

// Repository Table Names
const (
	OutboxTableName    = "outbox"
	InboxTableName     = "inbox"
	EventsTableName    = "events"
	SnapshotsTableName = "snapshots"
	SagasTableName     = "sagas"

	CatalogTableName = "streams"
	LiveStreamsCatalogTableName = "live_streams"
)

// Event store streams
const (
	StreamEventStream = "stream-events"
	SeriesEventStream = "series-events"
)

// Default values
const (
	DefaultPageSize        = 20
	MaxPageSize            = 100
	DefaultRentalDuration  = 48  // hours
	DefaultPPVDuration     = 48  // hours
	MaxSearchResults       = 1000
	DefaultStreamQuality   = "1080p"
)

// Cache TTL values
const (
	CatalogCacheTTL    = 300  // 5 minutes
	StreamCacheTTL     = 600  // 10 minutes
	UserAccessCacheTTL = 60   // 1 minute
)
