use serde::{Deserialize, Serialize};
use std::env;

#[derive(Debug, Clone, Deserialize, Serialize)]
pub struct Config {
    // Database
    pub database_url: String,
    pub database_max_connections: u32,
    pub database_min_connections: u32,
    
    // Server
    pub grpc_host: String,
    pub grpc_port: u16,
    pub http_host: String,
    pub http_port: u16,
    
    // Event Sourcing
    pub snapshot_frequency: u32,
    
    // Message Queue
    pub nats_url: String,
    pub nats_cluster_id: String,
    pub nats_client_id: String,
    
    // Streaming
    pub rtmp_server_url: String,
    pub srt_server_url: String,
    pub hls_segment_duration: u32,
    pub dash_segment_duration: u32,
    
    // CDN
    pub cdn_base_url: String,
    pub cdn_cache_ttl: u32,
    
    // DRM
    pub drm_license_server_url: Option<String>,
    pub drm_certificate: Option<String>,
    
    // Security
    pub jwt_secret: String,
    pub jwt_expiration_hours: u32,
    pub api_key: Option<String>,
    
    // Background Tasks
    pub outbox_interval_seconds: u64,
    pub access_expiry_check_interval: u64,
    pub analytics_update_interval: u64,
    
    // Webhooks
    pub webhook_timeout_seconds: u64,
    pub webhook_max_retries: u32,
    
    // Features
    pub enable_live_streaming: bool,
    pub enable_drm: bool,
    pub enable_analytics: bool,
    pub enable_webhooks: bool,
}

impl Config {
    pub fn from_env() -> Result<Self, config::ConfigError> {
        let config = Self {
            // Database
            database_url: env::var("DATABASE_URL")
                .unwrap_or_else(|_| "postgres://postgres:password@localhost/streams".to_string()),
            database_max_connections: env::var("DATABASE_MAX_CONNECTIONS")
                .unwrap_or_else(|_| "20".to_string())
                .parse()
                .unwrap_or(20),
            database_min_connections: env::var("DATABASE_MIN_CONNECTIONS")
                .unwrap_or_else(|_| "5".to_string())
                .parse()
                .unwrap_or(5),
            
            // Server
            grpc_host: env::var("GRPC_HOST")
                .unwrap_or_else(|_| "0.0.0.0".to_string()),
            grpc_port: env::var("GRPC_PORT")
                .unwrap_or_else(|_| "50051".to_string())
                .parse()
                .unwrap_or(50051),
            http_host: env::var("HTTP_HOST")
                .unwrap_or_else(|_| "0.0.0.0".to_string()),
            http_port: env::var("HTTP_PORT")
                .unwrap_or_else(|_| "8080".to_string())
                .parse()
                .unwrap_or(8080),
            
            // Event Sourcing
            snapshot_frequency: env::var("SNAPSHOT_FREQUENCY")
                .unwrap_or_else(|_| "100".to_string())
                .parse()
                .unwrap_or(100),
            
            // Message Queue
            nats_url: env::var("NATS_URL")
                .unwrap_or_else(|_| "nats://localhost:4222".to_string()),
            nats_cluster_id: env::var("NATS_CLUSTER_ID")
                .unwrap_or_else(|_| "streams-cluster".to_string()),
            nats_client_id: env::var("NATS_CLIENT_ID")
                .unwrap_or_else(|_| format!("streams-service-{}", uuid::Uuid::new_v4())),
            
            // Streaming
            rtmp_server_url: env::var("RTMP_SERVER_URL")
                .unwrap_or_else(|_| "rtmp://localhost:1935/live".to_string()),
            srt_server_url: env::var("SRT_SERVER_URL")
                .unwrap_or_else(|_| "srt://localhost:9998".to_string()),
            hls_segment_duration: env::var("HLS_SEGMENT_DURATION")
                .unwrap_or_else(|_| "6".to_string())
                .parse()
                .unwrap_or(6),
            dash_segment_duration: env::var("DASH_SEGMENT_DURATION")
                .unwrap_or_else(|_| "4".to_string())
                .parse()
                .unwrap_or(4),
            
            // CDN
            cdn_base_url: env::var("CDN_BASE_URL")
                .unwrap_or_else(|_| "https://cdn.example.com".to_string()),
            cdn_cache_ttl: env::var("CDN_CACHE_TTL")
                .unwrap_or_else(|_| "3600".to_string())
                .parse()
                .unwrap_or(3600),
            
            // DRM
            drm_license_server_url: env::var("DRM_LICENSE_SERVER_URL").ok(),
            drm_certificate: env::var("DRM_CERTIFICATE").ok(),
            
            // Security
            jwt_secret: env::var("JWT_SECRET")
                .unwrap_or_else(|_| "change-me-in-production".to_string()),
            jwt_expiration_hours: env::var("JWT_EXPIRATION_HOURS")
                .unwrap_or_else(|_| "24".to_string())
                .parse()
                .unwrap_or(24),
            api_key: env::var("API_KEY").ok(),
            
            // Background Tasks
            outbox_interval_seconds: env::var("OUTBOX_INTERVAL_SECONDS")
                .unwrap_or_else(|_| "5".to_string())
                .parse()
                .unwrap_or(5),
            access_expiry_check_interval: env::var("ACCESS_EXPIRY_CHECK_INTERVAL")
                .unwrap_or_else(|_| "300".to_string())
                .parse()
                .unwrap_or(300),
            analytics_update_interval: env::var("ANALYTICS_UPDATE_INTERVAL")
                .unwrap_or_else(|_| "60".to_string())
                .parse()
                .unwrap_or(60),
            
            // Webhooks
            webhook_timeout_seconds: env::var("WEBHOOK_TIMEOUT_SECONDS")
                .unwrap_or_else(|_| "30".to_string())
                .parse()
                .unwrap_or(30),
            webhook_max_retries: env::var("WEBHOOK_MAX_RETRIES")
                .unwrap_or_else(|_| "3".to_string())
                .parse()
                .unwrap_or(3),
            
            // Features
            enable_live_streaming: env::var("ENABLE_LIVE_STREAMING")
                .unwrap_or_else(|_| "true".to_string())
                .parse()
                .unwrap_or(true),
            enable_drm: env::var("ENABLE_DRM")
                .unwrap_or_else(|_| "false".to_string())
                .parse()
                .unwrap_or(false),
            enable_analytics: env::var("ENABLE_ANALYTICS")
                .unwrap_or_else(|_| "true".to_string())
                .parse()
                .unwrap_or(true),
            enable_webhooks: env::var("ENABLE_WEBHOOKS")
                .unwrap_or_else(|_| "false".to_string())
                .parse()
                .unwrap_or(false),
        };
        
        Ok(config)
    }
    
    pub fn validate(&self) -> Result<(), String> {
        if self.database_url.is_empty() {
            return Err("DATABASE_URL is required".to_string());
        }
        
        if self.jwt_secret == "change-me-in-production" {
            eprintln!("WARNING: Using default JWT secret. Please set JWT_SECRET in production!");
        }
        
        if self.database_max_connections < self.database_min_connections {
            return Err("DATABASE_MAX_CONNECTIONS must be >= DATABASE_MIN_CONNECTIONS".to_string());
        }
        
        Ok(())
    }
}