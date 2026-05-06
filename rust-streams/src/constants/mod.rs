// Service Constants
pub const SERVICE_NAME: &str = "streams-service";
pub const SERVICE_VERSION: &str = env!("CARGO_PKG_VERSION");

// Streaming Constants
pub const DEFAULT_HLS_SEGMENT_DURATION: u32 = 6;
pub const DEFAULT_DASH_SEGMENT_DURATION: u32 = 4;
pub const DEFAULT_KEYFRAME_INTERVAL: u32 = 2;
pub const DEFAULT_BUFFER_SIZE: u32 = 4096;

// Quality Presets
pub const QUALITY_PRESETS: &[(&str, u32, u32, u32)] = &[
    ("144p", 256, 144, 500_000),
    ("240p", 426, 240, 800_000),
    ("360p", 640, 360, 1_200_000),
    ("480p", 854, 480, 2_000_000),
    ("720p", 1280, 720, 4_000_000),
    ("1080p", 1920, 1080, 8_000_000),
    ("1440p", 2560, 1440, 12_000_000),
    ("2160p", 3840, 2160, 20_000_000),
];

// Cache TTLs (in seconds)
pub const STREAM_CACHE_TTL: u64 = 300; // 5 minutes
pub const CATALOG_CACHE_TTL: u64 = 600; // 10 minutes
pub const USER_ACCESS_CACHE_TTL: u64 = 60; // 1 minute

// Limits
pub const MAX_CONCURRENT_VIEWERS: u32 = 10_000;
pub const MAX_UPLOAD_SIZE_BYTES: u64 = 10_737_418_240; // 10 GB
pub const MAX_STREAM_DURATION_SECONDS: u64 = 14_400; // 4 hours
pub const MAX_SUBTITLE_SIZE_BYTES: u64 = 10_485_760; // 10 MB

// Pagination
pub const DEFAULT_PAGE_SIZE: i32 = 20;
pub const MAX_PAGE_SIZE: i32 = 100;

// Retry Configuration
pub const MAX_RETRY_ATTEMPTS: u32 = 3;
pub const RETRY_DELAY_MS: u64 = 1000;
pub const RETRY_BACKOFF_MULTIPLIER: u64 = 2;

// Health Check
pub const HEALTH_CHECK_INTERVAL_SECONDS: u64 = 30;
pub const HEALTH_CHECK_TIMEOUT_SECONDS: u64 = 5;