use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::domain::{
    value_objects::*,
    events::{StreamingConfig, LiveEventType},
};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateStreamCommand {
    pub title: String,
    pub stream_type: StreamType,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct InitStreamCommand {
    pub stream_id: Uuid,
    pub description: String,
    pub stream_url: StreamUrl,
    pub duration_seconds: u64,
    pub content_rating: ContentRating,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SetStreamPricingCommand {
    pub stream_id: Uuid,
    pub pricing: StreamPricing,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GrantUserAccessCommand {
    pub stream_id: Uuid,
    pub user_id: String,
    pub access_type: AccessType,
    pub expires_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UpdateWatchProgressCommand {
    pub stream_id: Uuid,
    pub user_id: String,
    pub watched_seconds: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateLiveStreamCommand {
    pub title: String,
    pub event_type: LiveEventType,
    pub scheduled_start: DateTime<Utc>,
    pub scheduled_end: Option<DateTime<Utc>>,
    pub description: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ConfigureLiveStreamCommand {
    pub stream_id: Uuid,
    pub streaming_config: StreamingConfig,
    pub cdn_config: CDNConfig,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AddViewerCommand {
    pub stream_id: Uuid,
    pub user_id: Option<String>,
    pub ip_address: String,
    pub user_agent: String,
}