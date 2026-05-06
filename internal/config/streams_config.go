package config

// StreamsConfig holds configuration for the streams service
type StreamsConfig struct {
	// Streaming server settings
	StreamingEnabled bool   `envconfig:"STREAMING_ENABLED" default:"false"`
	StreamingPort    int    `envconfig:"STREAMING_PORT" default:"8040"`
	IngestPort       int    `envconfig:"INGEST_PORT" default:"1935"`
	
	// Protocol support
	RTMPEnabled   bool `envconfig:"RTMP_ENABLED" default:"true"`
	SRTEnabled    bool `envconfig:"SRT_ENABLED" default:"true"`
	WebRTCEnabled bool `envconfig:"WEBRTC_ENABLED" default:"false"`
	HLSEnabled    bool `envconfig:"HLS_ENABLED" default:"true"`
	DASHEnabled   bool `envconfig:"DASH_ENABLED" default:"false"`
	
	// Streaming settings
	SegmentDuration  int    `envconfig:"SEGMENT_DURATION" default:"2"`
	PlaylistSize     int    `envconfig:"PLAYLIST_SIZE" default:"10"`
	StoragePath      string `envconfig:"HLS_STORAGE_PATH" default:"/var/lib/streams/hls"`
	CDNUploadEnabled bool   `envconfig:"CDN_UPLOAD_ENABLED" default:"false"`
	LowLatencyMode   bool   `envconfig:"LOW_LATENCY_MODE" default:"true"`
	DVRWindowMinutes int    `envconfig:"DVR_WINDOW_MINUTES" default:"60"`
	
	// Security
	RequireAuth    bool     `envconfig:"REQUIRE_AUTH" default:"true"`
	AllowedOrigins []string `envconfig:"ALLOWED_ORIGINS" default:"*"`
	
	// CDN Configuration
	CDNProvider string `envconfig:"CDN_PROVIDER"`
	
	// MinIO/S3 settings
	MinioEndpoint  string `envconfig:"MINIO_ENDPOINT"`
	MinioAccessKey string `envconfig:"MINIO_ACCESS_KEY_ID"`
	MinioSecretKey string `envconfig:"MINIO_SECRET_ACCESS_KEY"`
	MinioBucket    string `envconfig:"MINIO_BUCKET"`
	MinioUseSSL    bool   `envconfig:"MINIO_USE_SSL" default:"false"`
	
	// Cloudflare settings
	CloudflareAccountID string `envconfig:"CLOUDFLARE_ACCOUNT_ID"`
	CloudflareAPIToken  string `envconfig:"CLOUDFLARE_API_TOKEN"`
	CloudflareZoneID    string `envconfig:"CLOUDFLARE_ZONE_ID"`
	CloudflareCDNDomain string `envconfig:"CLOUDFLARE_CDN_DOMAIN"`
}