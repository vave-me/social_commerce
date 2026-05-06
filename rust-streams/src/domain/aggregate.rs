use async_trait::async_trait;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use super::events::DomainEvent;
use super::errors::DomainError;

#[async_trait]
pub trait Aggregate: Send + Sync {
    type Command;
    type Event: DomainEvent;
    type Error: std::error::Error;

    fn aggregate_id(&self) -> Uuid;
    fn aggregate_type() -> &'static str;
    fn version(&self) -> i64;
    fn increment_version(&mut self);
    
    async fn handle_command(&mut self, command: Self::Command) -> Result<Vec<Self::Event>, Self::Error>;
    fn apply_event(&mut self, event: &Self::Event);
    fn replay_events(&mut self, events: Vec<Self::Event>);
    
    fn pending_events(&self) -> &[Self::Event];
    fn mark_events_committed(&mut self);
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AggregateMetadata {
    pub id: Uuid,
    pub version: i64,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
}

impl Default for AggregateMetadata {
    fn default() -> Self {
        let now = Utc::now();
        Self {
            id: Uuid::new_v4(),
            version: 0,
            created_at: now,
            updated_at: now,
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EventEnvelope<E: DomainEvent> {
    pub aggregate_id: Uuid,
    pub aggregate_type: String,
    pub sequence: i64,
    pub event_type: String,
    pub event_version: String,
    pub event_data: E,
    pub metadata: EventMetadata,
    pub timestamp: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EventMetadata {
    pub correlation_id: Uuid,
    pub causation_id: Uuid,
    pub user_id: Option<String>,
    pub session_id: Option<String>,
    pub ip_address: Option<String>,
}

impl Default for EventMetadata {
    fn default() -> Self {
        Self {
            correlation_id: Uuid::new_v4(),
            causation_id: Uuid::new_v4(),
            user_id: None,
            session_id: None,
            ip_address: None,
        }
    }
}