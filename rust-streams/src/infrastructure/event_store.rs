use async_trait::async_trait;
use sqlx::{PgPool, Transaction, Postgres};
use uuid::Uuid;
use chrono::Utc;
use serde_json;
use tracing::{info, warn, error};

use crate::domain::{
    aggregate::{EventMetadata, EventEnvelope},
    errors::DomainError,
    events::{StreamEvent, LiveStreamEvent},
};

use super::postgres::event_repository::{EventStore, AggregateSnapshot};

pub struct PostgresEventStore {
    pool: PgPool,
}

impl PostgresEventStore {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    async fn check_version(
        &self,
        tx: &mut Transaction<'_, Postgres>,
        aggregate_id: Uuid,
        expected_version: i64,
    ) -> Result<(), DomainError> {
        let current_version = sqlx::query_scalar!(
            r#"
            SELECT COALESCE(MAX(version), 0) as "version!"
            FROM events
            WHERE aggregate_id = $1
            "#,
            aggregate_id
        )
        .fetch_one(&mut **tx)
        .await
        .map_err(|e| DomainError::DatabaseError(e.to_string()))?;

        if current_version != expected_version {
            return Err(DomainError::ConcurrencyConflict(
                format!("Expected version {} but found {}", expected_version, current_version)
            ));
        }

        Ok(())
    }
}

#[async_trait]
impl EventStore for PostgresEventStore {
    type Event = StreamEvent;

    async fn append_events(
        &self,
        aggregate_id: Uuid,
        aggregate_type: &str,
        expected_version: i64,
        events: Vec<Self::Event>,
        metadata: EventMetadata,
    ) -> Result<(), DomainError> {
        let mut tx = self.pool.begin().await
            .map_err(|e| DomainError::DatabaseError(e.to_string()))?;

        // Check for version conflict
        self.check_version(&mut tx, aggregate_id, expected_version).await?;

        let mut version = expected_version;
        
        for event in events {
            version += 1;
            
            let event_type = match &event {
                StreamEvent::StreamCreated(_) => "StreamCreated",
                StreamEvent::StreamPublished(_) => "StreamPublished",
                StreamEvent::StreamArchived(_) => "StreamArchived",
                StreamEvent::PricingSet(_) => "PricingSet",
                StreamEvent::UserAccessGranted(_) => "UserAccessGranted",
                StreamEvent::UserAccessRevoked(_) => "UserAccessRevoked",
                StreamEvent::ViewerJoined(_) => "ViewerJoined",
                StreamEvent::ViewerLeft(_) => "ViewerLeft",
                StreamEvent::QualityChanged(_) => "QualityChanged",
                StreamEvent::RecordingStarted(_) => "RecordingStarted",
                StreamEvent::RecordingStopped(_) => "RecordingStopped",
            };

            let event_data = serde_json::to_value(&event)
                .map_err(|e| DomainError::SerializationError(e.to_string()))?;
            
            let metadata_json = serde_json::to_value(&metadata)
                .map_err(|e| DomainError::SerializationError(e.to_string()))?;

            sqlx::query!(
                r#"
                INSERT INTO events (
                    id, aggregate_id, aggregate_type, event_type,
                    event_data, metadata, version, created_at
                ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
                "#,
                Uuid::new_v4(),
                aggregate_id,
                aggregate_type,
                event_type,
                event_data,
                metadata_json,
                version,
                Utc::now()
            )
            .execute(&mut *tx)
            .await
            .map_err(|e| DomainError::DatabaseError(e.to_string()))?;

            // Add to outbox for publishing
            sqlx::query!(
                r#"
                INSERT INTO outbox (
                    id, aggregate_id, event_type, event_data, 
                    metadata, created_at, processed
                ) VALUES ($1, $2, $3, $4, $5, $6, false)
                "#,
                Uuid::new_v4(),
                aggregate_id,
                event_type,
                event_data,
                metadata_json,
                Utc::now()
            )
            .execute(&mut *tx)
            .await
            .map_err(|e| DomainError::DatabaseError(e.to_string()))?;
        }

        tx.commit().await
            .map_err(|e| DomainError::DatabaseError(e.to_string()))?;

        info!("Appended {} events for aggregate {}", events.len(), aggregate_id);
        Ok(())
    }

    async fn load_events(
        &self,
        aggregate_id: Uuid,
        from_version: Option<i64>,
    ) -> Result<Vec<EventEnvelope<Self::Event>>, DomainError> {
        let from_version = from_version.unwrap_or(0);
        
        let rows = sqlx::query!(
            r#"
            SELECT id, event_type, event_data, metadata, version, created_at
            FROM events
            WHERE aggregate_id = $1 AND version > $2
            ORDER BY version ASC
            "#,
            aggregate_id,
            from_version
        )
        .fetch_all(&self.pool)
        .await
        .map_err(|e| DomainError::DatabaseError(e.to_string()))?;

        let mut events = Vec::new();
        
        for row in rows {
            let event: StreamEvent = serde_json::from_value(row.event_data)
                .map_err(|e| DomainError::DeserializationError(
                    format!("Failed to deserialize event: {}", e)
                ))?;
            
            let metadata: EventMetadata = serde_json::from_value(row.metadata)
                .map_err(|e| DomainError::DeserializationError(
                    format!("Failed to deserialize metadata: {}", e)
                ))?;

            events.push(EventEnvelope {
                id: row.id,
                aggregate_id,
                event,
                metadata,
                version: row.version,
                created_at: row.created_at,
            });
        }

        Ok(events)
    }

    async fn get_snapshot(
        &self,
        aggregate_id: Uuid,
    ) -> Result<Option<AggregateSnapshot>, DomainError> {
        let row = sqlx::query!(
            r#"
            SELECT aggregate_type, data, version, created_at
            FROM snapshots
            WHERE aggregate_id = $1
            ORDER BY version DESC
            LIMIT 1
            "#,
            aggregate_id
        )
        .fetch_optional(&self.pool)
        .await
        .map_err(|e| DomainError::DatabaseError(e.to_string()))?;

        match row {
            Some(r) => {
                Ok(Some(AggregateSnapshot {
                    aggregate_id,
                    aggregate_type: r.aggregate_type,
                    data: r.data,
                    version: r.version,
                    created_at: r.created_at,
                }))
            }
            None => Ok(None)
        }
    }

    async fn save_snapshot(
        &self,
        snapshot: AggregateSnapshot,
    ) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            INSERT INTO snapshots (
                id, aggregate_id, aggregate_type, data, version, created_at
            ) VALUES ($1, $2, $3, $4, $5, $6)
            ON CONFLICT (aggregate_id) DO UPDATE
            SET data = EXCLUDED.data,
                version = EXCLUDED.version,
                created_at = EXCLUDED.created_at
            WHERE EXCLUDED.version > snapshots.version
            "#,
            Uuid::new_v4(),
            snapshot.aggregate_id,
            snapshot.aggregate_type,
            snapshot.data,
            snapshot.version,
            snapshot.created_at
        )
        .execute(&self.pool)
        .await
        .map_err(|e| DomainError::DatabaseError(e.to_string()))?;

        info!("Saved snapshot for aggregate {} at version {}", 
              snapshot.aggregate_id, snapshot.version);
        Ok(())
    }
}