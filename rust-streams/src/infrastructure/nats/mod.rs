use async_nats::jetstream::{self, stream::{Config as StreamConfig, RetentionPolicy}, consumer::pull::Config as ConsumerConfig};
use async_trait::async_trait;
use serde::{Deserialize, Serialize};
use std::time::Duration;
use anyhow::Result;
use tracing::{info, error, warn};
use uuid::Uuid;

#[async_trait]
pub trait MessagePublisher: Send + Sync {
    async fn publish(&self, subject: &str, message: impl Serialize + Send) -> Result<()>;
    async fn publish_with_reply(&self, subject: &str, message: impl Serialize + Send, reply_to: &str) -> Result<()>;
}

#[async_trait]
pub trait MessageSubscriber: Send + Sync {
    async fn subscribe(&self, subject: &str) -> Result<()>;
    async fn subscribe_with_handler<F>(&self, subject: &str, handler: F) -> Result<()>
    where
        F: Fn(Vec<u8>) -> Result<()> + Send + Sync + 'static;
}

pub struct NatsClient {
    client: async_nats::Client,
    jetstream: jetstream::Context,
}

impl NatsClient {
    pub async fn new(url: &str, cluster_id: &str, client_id: &str) -> Result<Self> {
        info!("Connecting to NATS at {} with client_id: {}", url, client_id);
        
        let client = async_nats::connect(url).await?;
        let jetstream = jetstream::new(client.clone());
        
        // Create streams if they don't exist
        Self::ensure_streams(&jetstream).await?;
        
        info!("Successfully connected to NATS");
        
        Ok(Self {
            client,
            jetstream,
        })
    }

    async fn ensure_streams(js: &jetstream::Context) -> Result<()> {
        // Create streams for different event types
        let streams = vec![
            ("STREAMS", vec!["streams.>", "live-streams.>"]),
            ("EVENTS", vec!["events.>"]),
            ("NOTIFICATIONS", vec!["notifications.>"]),
        ];

        for (stream_name, subjects) in streams {
            match js.get_stream(stream_name).await {
                Ok(_) => {
                    info!("Stream {} already exists", stream_name);
                }
                Err(_) => {
                    info!("Creating stream: {}", stream_name);
                    
                    let config = StreamConfig {
                        name: stream_name.to_string(),
                        subjects: subjects.iter().map(|s| s.to_string()).collect(),
                        retention: RetentionPolicy::Limits,
                        max_messages: 1_000_000,
                        max_bytes: 1_073_741_824, // 1GB
                        max_age: Duration::from_days(7),
                        storage: jetstream::stream::StorageType::File,
                        num_replicas: 1,
                        ..Default::default()
                    };
                    
                    js.create_stream(config).await?;
                    info!("Stream {} created successfully", stream_name);
                }
            }
        }
        
        Ok(())
    }

    pub async fn create_consumer(&self, stream_name: &str, consumer_name: &str) -> Result<()> {
        let stream = self.jetstream.get_stream(stream_name).await?;
        
        let config = ConsumerConfig {
            durable_name: Some(consumer_name.to_string()),
            ack_policy: jetstream::consumer::AckPolicy::Explicit,
            ack_wait: Duration::from_secs(30),
            max_deliver: 3,
            ..Default::default()
        };
        
        stream.create_consumer(config).await?;
        info!("Consumer {} created for stream {}", consumer_name, stream_name);
        
        Ok(())
    }
}

#[async_trait]
impl MessagePublisher for NatsClient {
    async fn publish(&self, subject: &str, message: impl Serialize + Send) -> Result<()> {
        let payload = serde_json::to_vec(&message)?;
        
        self.jetstream
            .publish(subject, payload.into())
            .await?
            .await?;
        
        Ok(())
    }

    async fn publish_with_reply(&self, subject: &str, message: impl Serialize + Send, reply_to: &str) -> Result<()> {
        let payload = serde_json::to_vec(&message)?;
        
        let mut headers = async_nats::HeaderMap::new();
        headers.insert("reply-to", reply_to);
        
        self.jetstream
            .publish_with_headers(subject, headers, payload.into())
            .await?
            .await?;
        
        Ok(())
    }
}

#[async_trait]
impl MessageSubscriber for NatsClient {
    async fn subscribe(&self, subject: &str) -> Result<()> {
        let mut subscriber = self.client.subscribe(subject.to_string()).await?;
        
        tokio::spawn(async move {
            while let Some(message) = subscriber.next().await {
                info!("Received message on subject {}: {:?}", subject, message);
                
                if let Err(e) = message.ack().await {
                    error!("Failed to acknowledge message: {}", e);
                }
            }
        });
        
        Ok(())
    }

    async fn subscribe_with_handler<F>(&self, subject: &str, handler: F) -> Result<()>
    where
        F: Fn(Vec<u8>) -> Result<()> + Send + Sync + 'static,
    {
        let mut subscriber = self.client.subscribe(subject.to_string()).await?;
        
        tokio::spawn(async move {
            while let Some(message) = subscriber.next().await {
                match handler(message.payload.to_vec()) {
                    Ok(_) => {
                        if let Err(e) = message.ack().await {
                            error!("Failed to acknowledge message: {}", e);
                        }
                    }
                    Err(e) => {
                        error!("Handler error for message on {}: {}", subject, e);
                        // Don't ack on error - will be retried
                    }
                }
            }
        });
        
        Ok(())
    }
}

// Event definitions for publishing
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamPublishedEvent {
    pub stream_id: Uuid,
    pub title: String,
    pub stream_type: String,
    pub published_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamArchivedEvent {
    pub stream_id: Uuid,
    pub archived_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UserAccessGrantedEvent {
    pub stream_id: Uuid,
    pub user_id: String,
    pub access_type: String,
    pub expires_at: Option<chrono::DateTime<chrono::Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LiveStreamStartedEvent {
    pub stream_id: Uuid,
    pub title: String,
    pub started_at: chrono::DateTime<chrono::Utc>,
    pub stream_key: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LiveStreamEndedEvent {
    pub stream_id: Uuid,
    pub ended_at: chrono::DateTime<chrono::Utc>,
    pub duration_seconds: u64,
    pub peak_viewers: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerJoinedEvent {
    pub stream_id: Uuid,
    pub session_id: Uuid,
    pub user_id: Option<String>,
    pub joined_at: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerLeftEvent {
    pub stream_id: Uuid,
    pub session_id: Uuid,
    pub left_at: chrono::DateTime<chrono::Utc>,
    pub watch_duration_seconds: u64,
}

// Event publisher service
pub struct EventPublisher {
    nats_client: Arc<NatsClient>,
}

impl EventPublisher {
    pub fn new(nats_client: Arc<NatsClient>) -> Self {
        Self { nats_client }
    }

    pub async fn publish_stream_published(&self, event: StreamPublishedEvent) -> Result<()> {
        self.nats_client
            .publish("streams.published", event)
            .await?;
        Ok(())
    }

    pub async fn publish_stream_archived(&self, event: StreamArchivedEvent) -> Result<()> {
        self.nats_client
            .publish("streams.archived", event)
            .await?;
        Ok(())
    }

    pub async fn publish_user_access_granted(&self, event: UserAccessGrantedEvent) -> Result<()> {
        self.nats_client
            .publish("streams.access.granted", event)
            .await?;
        Ok(())
    }

    pub async fn publish_live_stream_started(&self, event: LiveStreamStartedEvent) -> Result<()> {
        self.nats_client
            .publish("live-streams.started", event)
            .await?;
        Ok(())
    }

    pub async fn publish_live_stream_ended(&self, event: LiveStreamEndedEvent) -> Result<()> {
        self.nats_client
            .publish("live-streams.ended", event)
            .await?;
        Ok(())
    }

    pub async fn publish_viewer_joined(&self, event: ViewerJoinedEvent) -> Result<()> {
        self.nats_client
            .publish("live-streams.viewer.joined", event)
            .await?;
        Ok(())
    }

    pub async fn publish_viewer_left(&self, event: ViewerLeftEvent) -> Result<()> {
        self.nats_client
            .publish("live-streams.viewer.left", event)
            .await?;
        Ok(())
    }
}

use std::sync::Arc;

// Outbox processor for reliable event publishing
pub struct OutboxProcessor {
    db_pool: sqlx::PgPool,
    event_publisher: Arc<EventPublisher>,
}

impl OutboxProcessor {
    pub fn new(db_pool: sqlx::PgPool, event_publisher: Arc<EventPublisher>) -> Self {
        Self {
            db_pool,
            event_publisher,
        }
    }

    pub async fn process_outbox(&self) -> Result<()> {
        let events = sqlx::query!(
            r#"
            SELECT id, aggregate_id, event_type, payload
            FROM outbox
            WHERE processed_at IS NULL
            AND retry_count < 3
            ORDER BY created_at
            LIMIT 100
            FOR UPDATE SKIP LOCKED
            "#
        )
        .fetch_all(&self.db_pool)
        .await?;

        for event in events {
            match self.publish_event(&event.event_type, event.payload).await {
                Ok(_) => {
                    sqlx::query!(
                        "UPDATE outbox SET processed_at = NOW() WHERE id = $1",
                        event.id
                    )
                    .execute(&self.db_pool)
                    .await?;
                }
                Err(e) => {
                    error!("Failed to publish event {}: {}", event.id, e);
                    
                    sqlx::query!(
                        "UPDATE outbox SET retry_count = retry_count + 1, error_message = $2 WHERE id = $1",
                        event.id,
                        e.to_string()
                    )
                    .execute(&self.db_pool)
                    .await?;
                }
            }
        }

        Ok(())
    }

    async fn publish_event(&self, event_type: &str, payload: serde_json::Value) -> Result<()> {
        match event_type {
            "StreamPublished" => {
                let event: StreamPublishedEvent = serde_json::from_value(payload)?;
                self.event_publisher.publish_stream_published(event).await?;
            }
            "StreamArchived" => {
                let event: StreamArchivedEvent = serde_json::from_value(payload)?;
                self.event_publisher.publish_stream_archived(event).await?;
            }
            "UserAccessGranted" => {
                let event: UserAccessGrantedEvent = serde_json::from_value(payload)?;
                self.event_publisher.publish_user_access_granted(event).await?;
            }
            "LiveStreamStarted" => {
                let event: LiveStreamStartedEvent = serde_json::from_value(payload)?;
                self.event_publisher.publish_live_stream_started(event).await?;
            }
            "LiveStreamEnded" => {
                let event: LiveStreamEndedEvent = serde_json::from_value(payload)?;
                self.event_publisher.publish_live_stream_ended(event).await?;
            }
            _ => {
                warn!("Unknown event type: {}", event_type);
            }
        }

        Ok(())
    }
}