pub mod commands;
pub mod queries;
pub mod services;

use async_trait::async_trait;
use uuid::Uuid;
use chrono::{DateTime, Utc};

use crate::domain::{
    errors::DomainError,
    value_objects::*,
    events::{StreamingConfig, LiveEventType},
};

pub use commands::*;
pub use queries::*;
pub use services::*;

#[async_trait]
pub trait StreamApplication: Send + Sync {
    // Commands
    async fn create_stream(&self, cmd: CreateStreamCommand) -> Result<Uuid, DomainError>;
    async fn init_stream(&self, cmd: InitStreamCommand) -> Result<(), DomainError>;
    async fn publish_stream(&self, stream_id: Uuid) -> Result<(), DomainError>;
    async fn archive_stream(&self, stream_id: Uuid) -> Result<(), DomainError>;
    async fn set_stream_pricing(&self, cmd: SetStreamPricingCommand) -> Result<(), DomainError>;
    async fn grant_user_access(&self, cmd: GrantUserAccessCommand) -> Result<(), DomainError>;
    async fn revoke_user_access(&self, stream_id: Uuid, user_id: String) -> Result<(), DomainError>;
    async fn update_watch_progress(&self, cmd: UpdateWatchProgressCommand) -> Result<(), DomainError>;
    
    // Queries
    async fn get_stream(&self, stream_id: Uuid) -> Result<StreamDto, DomainError>;
    async fn get_streams(&self, query: GetStreamsQuery) -> Result<Vec<StreamDto>, DomainError>;
    async fn get_user_streams(&self, user_id: String, limit: i32, offset: i32) -> Result<Vec<StreamDto>, DomainError>;
    async fn get_trending_streams(&self, limit: i32) -> Result<Vec<StreamDto>, DomainError>;
    async fn search_streams(&self, query: String, limit: i32, offset: i32) -> Result<Vec<StreamDto>, DomainError>;
}

#[async_trait]
pub trait LiveStreamApplication: Send + Sync {
    // Commands
    async fn create_live_stream(&self, cmd: CreateLiveStreamCommand) -> Result<Uuid, DomainError>;
    async fn configure_live_stream(&self, cmd: ConfigureLiveStreamCommand) -> Result<(), DomainError>;
    async fn start_live_stream(&self, stream_id: Uuid) -> Result<(), DomainError>;
    async fn end_live_stream(&self, stream_id: Uuid) -> Result<(), DomainError>;
    async fn add_viewer(&self, cmd: AddViewerCommand) -> Result<Uuid, DomainError>;
    async fn remove_viewer(&self, stream_id: Uuid, session_id: Uuid) -> Result<(), DomainError>;
    
    // Queries
    async fn get_live_stream(&self, stream_id: Uuid) -> Result<LiveStreamDto, DomainError>;
    async fn get_active_live_streams(&self, limit: i32, offset: i32) -> Result<Vec<LiveStreamDto>, DomainError>;
    async fn get_scheduled_live_streams(&self, from: DateTime<Utc>, to: DateTime<Utc>) -> Result<Vec<LiveStreamDto>, DomainError>;
}

// DTOs
#[derive(Debug, Clone)]
pub struct StreamDto {
    pub id: Uuid,
    pub title: String,
    pub description: Option<String>,
    pub stream_type: StreamType,
    pub status: StreamStatus,
    pub stream_url: Option<String>,
    pub thumbnail_url: Option<String>,
    pub duration_seconds: Option<i64>,
    pub content_rating: ContentRating,
    pub pricing: StreamPricing,
    pub is_premium: bool,
    pub published_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Clone)]
pub struct LiveStreamDto {
    pub id: Uuid,
    pub title: String,
    pub description: Option<String>,
    pub event_type: String,
    pub status: String,
    pub scheduled_start: DateTime<Utc>,
    pub stream_key: Option<String>,
    pub playback_urls: Vec<(String, String)>,
    pub current_viewers: u32,
    pub peak_viewers: u32,
}