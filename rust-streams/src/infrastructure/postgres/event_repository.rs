use async_trait::async_trait;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use serde_json::Value as JsonValue;
use sqlx::{PgPool, Row};
use uuid::Uuid;

use crate::domain::{
    aggregate::{Aggregate, EventEnvelope, EventMetadata},
    events::DomainEvent,
    errors::DomainError,
};

#[async_trait]
pub trait EventStore: Send + Sync {
    type Event: DomainEvent;

    async fn append_events(
        &self,
        aggregate_id: Uuid,
        aggregate_type: &str,
        expected_version: i64,
        events: Vec<Self::Event>,
        metadata: EventMetadata,
    ) -> Result<(), DomainError>;

    async fn load_events(
        &self,
        aggregate_id: Uuid,
        from_version: Option<i64>,
    ) -> Result<Vec<EventEnvelope<Self::Event>>, DomainError>;

    async fn get_snapshot(
        &self,
        aggregate_id: Uuid,
    ) -> Result<Option<AggregateSnapshot>, DomainError>;

    async fn save_snapshot(
        &self,
        snapshot: AggregateSnapshot,
    ) -> Result<(), DomainError>;
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AggregateSnapshot {
    pub aggregate_id: Uuid,
    pub aggregate_type: String,
    pub version: i64,
    pub data: JsonValue,
    pub created_at: DateTime<Utc>,
}

pub struct PostgresEventStore {
    pool: PgPool,
}

impl PostgresEventStore {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    async fn store_event(
        &self,
        aggregate_id: Uuid,
        aggregate_type: &str,
        sequence: i64,
        event_type: &str,
        event_data: JsonValue,
        metadata: &EventMetadata,
    ) -> Result<(), sqlx::Error> {
        sqlx::query!(
            r#"
            INSERT INTO events (
                aggregate_id,
                aggregate_type,
                sequence,
                event_type,
                event_data,
                metadata,
                created_at
            ) VALUES ($1, $2, $3, $4, $5, $6, $7)
            "#,
            aggregate_id,
            aggregate_type,
            sequence,
            event_type,
            event_data,
            serde_json::to_value(metadata).unwrap(),
            Utc::now()
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn publish_to_outbox(
        &self,
        aggregate_id: Uuid,
        event_type: &str,
        payload: JsonValue,
    ) -> Result<(), sqlx::Error> {
        sqlx::query!(
            r#"
            INSERT INTO outbox (
                id,
                aggregate_id,
                event_type,
                payload,
                created_at
            ) VALUES ($1, $2, $3, $4, $5)
            "#,
            Uuid::new_v4(),
            aggregate_id,
            event_type,
            payload,
            Utc::now()
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }
}

#[async_trait]
impl<E: DomainEvent> EventStore for PostgresEventStore {
    type Event = E;

    async fn append_events(
        &self,
        aggregate_id: Uuid,
        aggregate_type: &str,
        expected_version: i64,
        events: Vec<Self::Event>,
        metadata: EventMetadata,
    ) -> Result<(), DomainError> {
        let mut tx = self.pool.begin().await?;

        // Check for optimistic concurrency control
        let current_version: Option<i64> = sqlx::query_scalar!(
            r#"
            SELECT MAX(sequence)
            FROM events
            WHERE aggregate_id = $1
            "#,
            aggregate_id
        )
        .fetch_one(&mut *tx)
        .await?;

        let current_version = current_version.unwrap_or(0);
        if current_version != expected_version {
            return Err(DomainError::VersionMismatch {
                expected: expected_version,
                actual: current_version,
            });
        }

        // Append events
        let mut sequence = current_version;
        for event in events {
            sequence += 1;
            
            let event_data = serde_json::to_value(&event)
                .map_err(|e| DomainError::SerializationError(e.to_string()))?;

            sqlx::query!(
                r#"
                INSERT INTO events (
                    aggregate_id,
                    aggregate_type,
                    sequence,
                    event_type,
                    event_version,
                    event_data,
                    metadata,
                    created_at
                ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
                "#,
                aggregate_id,
                aggregate_type,
                sequence,
                event.event_type(),
                event.event_version(),
                event_data.clone(),
                serde_json::to_value(&metadata).unwrap(),
                event.occurred_at()
            )
            .execute(&mut *tx)
            .await?;

            // Publish to outbox for eventual consistency
            sqlx::query!(
                r#"
                INSERT INTO outbox (
                    id,
                    aggregate_id,
                    event_type,
                    payload,
                    created_at
                ) VALUES ($1, $2, $3, $4, $5)
                "#,
                Uuid::new_v4(),
                aggregate_id,
                event.event_type(),
                event_data,
                Utc::now()
            )
            .execute(&mut *tx)
            .await?;
        }

        tx.commit().await?;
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
            SELECT 
                aggregate_id,
                aggregate_type,
                sequence,
                event_type,
                event_version,
                event_data,
                metadata,
                created_at
            FROM events
            WHERE aggregate_id = $1 AND sequence > $2
            ORDER BY sequence ASC
            "#,
            aggregate_id,
            from_version
        )
        .fetch_all(&self.pool)
        .await?;

        let mut events = Vec::new();
        for row in rows {
            let event: Self::Event = serde_json::from_value(row.event_data.clone())
                .map_err(|e| DomainError::SerializationError(e.to_string()))?;

            let metadata: EventMetadata = serde_json::from_value(row.metadata.clone())
                .map_err(|e| DomainError::SerializationError(e.to_string()))?;

            events.push(EventEnvelope {
                aggregate_id: row.aggregate_id,
                aggregate_type: row.aggregate_type,
                sequence: row.sequence,
                event_type: row.event_type,
                event_version: row.event_version.unwrap_or_else(|| "1.0.0".to_string()),
                event_data: event,
                metadata,
                timestamp: row.created_at,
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
            SELECT 
                aggregate_id,
                aggregate_type,
                version,
                data,
                created_at
            FROM snapshots
            WHERE aggregate_id = $1
            ORDER BY version DESC
            LIMIT 1
            "#,
            aggregate_id
        )
        .fetch_optional(&self.pool)
        .await?;

        match row {
            Some(r) => Ok(Some(AggregateSnapshot {
                aggregate_id: r.aggregate_id,
                aggregate_type: r.aggregate_type,
                version: r.version,
                data: r.data,
                created_at: r.created_at,
            })),
            None => Ok(None),
        }
    }

    async fn save_snapshot(
        &self,
        snapshot: AggregateSnapshot,
    ) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            INSERT INTO snapshots (
                aggregate_id,
                aggregate_type,
                version,
                data,
                created_at
            ) VALUES ($1, $2, $3, $4, $5)
            ON CONFLICT (aggregate_id, version) 
            DO UPDATE SET 
                data = EXCLUDED.data,
                created_at = EXCLUDED.created_at
            "#,
            snapshot.aggregate_id,
            snapshot.aggregate_type,
            snapshot.version,
            snapshot.data,
            snapshot.created_at
        )
        .execute(&self.pool)
        .await?;

        // Clean up old snapshots (keep last 3)
        sqlx::query!(
            r#"
            DELETE FROM snapshots
            WHERE aggregate_id = $1
            AND version < (
                SELECT version
                FROM snapshots
                WHERE aggregate_id = $1
                ORDER BY version DESC
                LIMIT 1 OFFSET 2
            )
            "#,
            snapshot.aggregate_id
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }
}

#[derive(Clone)]
pub struct AggregateRepository<A: Aggregate> {
    event_store: std::sync::Arc<dyn EventStore<Event = A::Event>>,
    snapshot_frequency: u32,
}

impl<A: Aggregate> AggregateRepository<A> {
    pub fn new(
        event_store: std::sync::Arc<dyn EventStore<Event = A::Event>>,
        snapshot_frequency: u32,
    ) -> Self {
        Self {
            event_store,
            snapshot_frequency,
        }
    }

    pub async fn load(&self, aggregate_id: Uuid) -> Result<Option<A>, DomainError> {
        // Try to load from snapshot first
        let snapshot = self.event_store.get_snapshot(aggregate_id).await?;
        
        let (mut aggregate, from_version) = if let Some(snap) = snapshot {
            let aggregate: A = serde_json::from_value(snap.data)
                .map_err(|e| DomainError::SerializationError(e.to_string()))?;
            (aggregate, Some(snap.version))
        } else {
            // Check if aggregate exists
            let events = self.event_store.load_events(aggregate_id, None).await?;
            if events.is_empty() {
                return Ok(None);
            }
            
            // Create new aggregate and replay all events
            // This would need a factory method in practice
            return Err(DomainError::InternalError(
                "Cannot create aggregate from scratch without factory".to_string()
            ));
        };

        // Load and apply events since snapshot
        let events = self.event_store.load_events(aggregate_id, from_version).await?;
        let domain_events: Vec<A::Event> = events
            .into_iter()
            .map(|e| e.event_data)
            .collect();
        
        aggregate.replay_events(domain_events);
        
        Ok(Some(aggregate))
    }

    pub async fn save(&self, aggregate: &mut A) -> Result<(), DomainError> {
        let events = aggregate.pending_events().to_vec();
        if events.is_empty() {
            return Ok(());
        }

        let metadata = EventMetadata::default();
        let version = aggregate.version();

        self.event_store
            .append_events(
                aggregate.aggregate_id(),
                A::aggregate_type(),
                version - events.len() as i64,
                events,
                metadata,
            )
            .await?;

        // Create snapshot if needed
        if version % self.snapshot_frequency as i64 == 0 {
            let snapshot_data = serde_json::to_value(aggregate)
                .map_err(|e| DomainError::SerializationError(e.to_string()))?;

            let snapshot = AggregateSnapshot {
                aggregate_id: aggregate.aggregate_id(),
                aggregate_type: A::aggregate_type().to_string(),
                version,
                data: snapshot_data,
                created_at: Utc::now(),
            };

            self.event_store.save_snapshot(snapshot).await?;
        }

        aggregate.mark_events_committed();
        Ok(())
    }
}