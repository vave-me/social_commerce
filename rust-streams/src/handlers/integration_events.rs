use serde::{Deserialize, Serialize};
use uuid::Uuid;
use chrono::{DateTime, Utc};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamPublishedEvent {
    pub stream_id: Uuid,
    pub title: String,
    pub stream_type: String,
    pub published_at: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UserAccessGrantedEvent {
    pub stream_id: Uuid,
    pub user_id: String,
    pub access_type: String,
    pub expires_at: Option<DateTime<Utc>>,
}