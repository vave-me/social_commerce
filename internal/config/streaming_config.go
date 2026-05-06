package config

// StreamingConfig contains configuration for streaming services
type StreamingConfig struct {
	// Server ports
	IngestPort    int `envconfig:"STREAMING_INGEST_PORT" default:"1935"`
	StreamingPort int `envconfig:"STREAMING_HTTP_PORT" default:"8080"`
	
	// Storage
	StoragePath string `envconfig:"STREAMING_STORAGE_PATH" default:"/var/lib/streaming"`
	
	// MinIO Storage configuration
	MinioEndpoint   string `envconfig:"MINIO_ENDPOINT" default:"minio:9096"`
	MinioAccessKey  string `envconfig:"MINIO_ACCESS_KEY_ID" required:"true"`
	MinioSecretKey  string `envconfig:"MINIO_SECRET_ACCESS_KEY" required:"true"`
	MinioBucket     string `envconfig:"MINIO_BUCKET" default:"streaming"`
	MinioUseSSL     bool   `envconfig:"MINIO_USE_SSL" default:"false"`
	
	// Cloudflare CDN configuration (optional)
	CloudflareAccountID string `envconfig:"CLOUDFLARE_ACCOUNT_ID"`
	CloudflareAPIToken  string `envconfig:"CLOUDFLARE_API_TOKEN"`
	CloudflareZoneID    string `envconfig:"CLOUDFLARE_ZONE_ID"`
	CloudflareCDNDomain string `envconfig:"CLOUDFLARE_CDN_DOMAIN"`
	
	// CDN configuration
	EnableCDNSync    bool `envconfig:"ENABLE_CDN_SYNC" default:"false"`
	CDNUploadWorkers int  `envconfig:"CDN_UPLOAD_WORKERS" default:"4"`
	
	// Streaming settings
	SegmentDuration  int  `envconfig:"SEGMENT_DURATION" default:"4"`
	PlaylistSize     int  `envconfig:"PLAYLIST_SIZE" default:"10"`
	DVRWindowMinutes int  `envconfig:"DVR_WINDOW_MINUTES" default:"120"`
	LowLatencyMode   bool `envconfig:"LOW_LATENCY_MODE" default:"false"`
	
	// Protocol support
	RTMPEnabled   bool `envconfig:"RTMP_ENABLED" default:"true"`
	SRTEnabled    bool `envconfig:"SRT_ENABLED" default:"true"`
	WebRTCEnabled bool `envconfig:"WEBRTC_ENABLED" default:"false"`
	HLSEnabled    bool `envconfig:"HLS_ENABLED" default:"true"`
	DASHEnabled   bool `envconfig:"DASH_ENABLED" default:"true"`
	
	// Security
	RequireAuth     bool   `envconfig:"STREAMING_REQUIRE_AUTH" default:"true"`
	StreamKeyLength int    `envconfig:"STREAM_KEY_LENGTH" default:"32"`
	AllowedOrigins  string `envconfig:"STREAMING_ALLOWED_ORIGINS" default:"*"`
	
	// Quality profiles
	Enable1080p bool `envconfig:"ENABLE_1080P" default:"true"`
	Enable720p  bool `envconfig:"ENABLE_720P" default:"true"`
	Enable480p  bool `envconfig:"ENABLE_480P" default:"true"`
	Enable360p  bool `envconfig:"ENABLE_360P" default:"true"`
	
	// FFmpeg settings
	FFmpegPath  string `envconfig:"FFMPEG_PATH" default:"ffmpeg"`
	FFprobePath string `envconfig:"FFPROBE_PATH" default:"ffprobe"`
	
	// Monitoring
	EnableMetrics bool   `envconfig:"STREAMING_ENABLE_METRICS" default:"true"`
	MetricsPort   int    `envconfig:"STREAMING_METRICS_PORT" default:"9090"`
	
	// Webhook settings
	WebhookTimeout      int `envconfig:"WEBHOOK_TIMEOUT_SECONDS" default:"30"`
	WebhookMaxRetries   int `envconfig:"WEBHOOK_MAX_RETRIES" default:"3"`
	WebhookRetryDelay   int `envconfig:"WEBHOOK_RETRY_DELAY_SECONDS" default:"1"`
}