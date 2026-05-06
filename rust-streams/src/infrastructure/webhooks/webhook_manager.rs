use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;
use async_trait::async_trait;
use thiserror::Error;
use tracing::{info, warn, error, debug};
use chrono::{DateTime, Utc};
use uuid::Uuid;
use sqlx::PgPool;
use serde::{Serialize, Deserialize};

use super::webhook_events::{WebhookEvent, WebhookPayload};
use super::webhook_sender::{WebhookSender, DeliveryResult};

#[derive(Error, Debug)]
pub enum WebhookError {
    #[error("Webhook not found: {0}")]
    NotFound(String),
    #[error("Invalid webhook URL: {0}")]
    InvalidUrl(String),
    #[error("Database error: {0}")]
    DatabaseError(#[from] sqlx::Error),
    #[error("Serialization error: {0}")]
    SerializationError(#[from] serde_json::Error),
    #[error("Delivery failed: {0}")]
    DeliveryFailed(String),
    #[error("Rate limit exceeded")]
    RateLimitExceeded,
    #[error("Webhook disabled")]
    WebhookDisabled,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WebhookConfig {
    pub id: String,
    pub user_id: String,
    pub url: String,
    pub secret: String,
    pub events: Vec<String>,
    pub enabled: bool,
    pub retry_policy: RetryPolicy,
    pub headers: HashMap<String, String>,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
    pub last_triggered_at: Option<DateTime<Utc>>,
    pub failure_count: u32,
    pub success_count: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RetryPolicy {
    pub max_retries: u32,
    pub initial_delay_ms: u64,
    pub max_delay_ms: u64,
    pub exponential_base: f32,
}

impl Default for RetryPolicy {
    fn default() -> Self {
        Self {
            max_retries: 5,
            initial_delay_ms: 1000,
            max_delay_ms: 60000,
            exponential_base: 2.0,
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WebhookDelivery {
    pub id: String,
    pub webhook_id: String,
    pub event_type: String,
    pub payload: serde_json::Value,
    pub status: DeliveryStatus,
    pub attempts: u32,
    pub response_status: Option<u16>,
    pub response_body: Option<String>,
    pub error_message: Option<String>,
    pub created_at: DateTime<Utc>,
    pub delivered_at: Option<DateTime<Utc>>,
    pub next_retry_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum DeliveryStatus {
    Pending,
    InProgress,
    Success,
    Failed,
    Retrying,
}

pub struct WebhookManager {
    pool: Arc<PgPool>,
    sender: Arc<WebhookSender>,
    webhooks: Arc<RwLock<HashMap<String, WebhookConfig>>>,
    delivery_queue: Arc<RwLock<Vec<WebhookDelivery>>>,
    event_filters: Arc<RwLock<HashMap<String, Vec<String>>>>,
    rate_limiter: Arc<RwLock<HashMap<String, RateLimitState>>>,
}

#[derive(Debug, Clone)]
struct RateLimitState {
    requests_count: u32,
    window_start: DateTime<Utc>,
    max_requests_per_minute: u32,
}

impl WebhookManager {
    pub async fn new(pool: Arc<PgPool>) -> Result<Self, WebhookError> {
        let sender = Arc::new(WebhookSender::new());
        
        let manager = Self {
            pool: pool.clone(),
            sender,
            webhooks: Arc::new(RwLock::new(HashMap::new())),
            delivery_queue: Arc::new(RwLock::new(Vec::new())),
            event_filters: Arc::new(RwLock::new(HashMap::new())),
            rate_limiter: Arc::new(RwLock::new(HashMap::new())),
        };

        // Load webhooks from database
        manager.load_webhooks().await?;

        // Start background workers
        manager.start_delivery_worker();
        manager.start_retry_worker();

        Ok(manager)
    }

    async fn load_webhooks(&self) -> Result<(), WebhookError> {
        let webhooks = sqlx::query_as!(
            WebhookConfigRow,
            r#"
            SELECT id, user_id, url, secret, events, enabled,
                   retry_policy, headers, created_at, updated_at,
                   last_triggered_at, failure_count, success_count
            FROM webhooks
            WHERE enabled = true
            "#
        )
        .fetch_all(self.pool.as_ref())
        .await?;

        let mut webhook_map = self.webhooks.write().await;
        let mut event_filters = self.event_filters.write().await;

        for row in webhooks {
            let config = row.into_webhook_config()?;
            
            // Build event filters for efficient routing
            for event in &config.events {
                event_filters
                    .entry(event.clone())
                    .or_insert_with(Vec::new)
                    .push(config.id.clone());
            }

            webhook_map.insert(config.id.clone(), config);
        }

        info!("Loaded {} webhooks", webhook_map.len());
        Ok(())
    }

    pub async fn register_webhook(
        &self,
        user_id: String,
        url: String,
        secret: String,
        events: Vec<String>,
    ) -> Result<String, WebhookError> {
        // Validate URL
        if !Self::validate_url(&url) {
            return Err(WebhookError::InvalidUrl(url));
        }

        let webhook_id = Uuid::new_v4().to_string();
        let now = Utc::now();

        let config = WebhookConfig {
            id: webhook_id.clone(),
            user_id: user_id.clone(),
            url: url.clone(),
            secret,
            events: events.clone(),
            enabled: true,
            retry_policy: RetryPolicy::default(),
            headers: HashMap::new(),
            created_at: now,
            updated_at: now,
            last_triggered_at: None,
            failure_count: 0,
            success_count: 0,
        };

        // Store in database
        sqlx::query!(
            r#"
            INSERT INTO webhooks (id, user_id, url, secret, events, enabled,
                                  retry_policy, headers, created_at, updated_at)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
            "#,
            webhook_id,
            user_id,
            url,
            config.secret,
            &events,
            true,
            serde_json::to_value(&config.retry_policy)?,
            serde_json::to_value(&config.headers)?,
            now,
            now
        )
        .execute(self.pool.as_ref())
        .await?;

        // Update in-memory cache
        self.webhooks.write().await.insert(webhook_id.clone(), config.clone());
        
        // Update event filters
        let mut event_filters = self.event_filters.write().await;
        for event in events {
            event_filters
                .entry(event)
                .or_insert_with(Vec::new)
                .push(webhook_id.clone());
        }

        info!("Registered webhook {} for user {}", webhook_id, user_id);
        Ok(webhook_id)
    }

    pub async fn update_webhook(
        &self,
        webhook_id: &str,
        url: Option<String>,
        events: Option<Vec<String>>,
        enabled: Option<bool>,
    ) -> Result<(), WebhookError> {
        let mut webhooks = self.webhooks.write().await;
        
        let config = webhooks
            .get_mut(webhook_id)
            .ok_or_else(|| WebhookError::NotFound(webhook_id.to_string()))?;

        if let Some(new_url) = url {
            if !Self::validate_url(&new_url) {
                return Err(WebhookError::InvalidUrl(new_url));
            }
            config.url = new_url.clone();
        }

        if let Some(new_events) = events {
            config.events = new_events.clone();
            
            // Update event filters
            let mut event_filters = self.event_filters.write().await;
            
            // Remove old filters
            for (_, webhook_ids) in event_filters.iter_mut() {
                webhook_ids.retain(|id| id != webhook_id);
            }
            
            // Add new filters
            for event in new_events {
                event_filters
                    .entry(event)
                    .or_insert_with(Vec::new)
                    .push(webhook_id.to_string());
            }
        }

        if let Some(new_enabled) = enabled {
            config.enabled = new_enabled;
        }

        config.updated_at = Utc::now();

        // Update in database
        sqlx::query!(
            r#"
            UPDATE webhooks
            SET url = COALESCE($2, url),
                events = COALESCE($3, events),
                enabled = COALESCE($4, enabled),
                updated_at = $5
            WHERE id = $1
            "#,
            webhook_id,
            url,
            events.as_deref(),
            enabled,
            config.updated_at
        )
        .execute(self.pool.as_ref())
        .await?;

        info!("Updated webhook {}", webhook_id);
        Ok(())
    }

    pub async fn delete_webhook(&self, webhook_id: &str) -> Result<(), WebhookError> {
        // Remove from cache
        self.webhooks.write().await.remove(webhook_id);
        
        // Remove from event filters
        let mut event_filters = self.event_filters.write().await;
        for (_, webhook_ids) in event_filters.iter_mut() {
            webhook_ids.retain(|id| id != webhook_id);
        }

        // Delete from database
        sqlx::query!(
            "DELETE FROM webhooks WHERE id = $1",
            webhook_id
        )
        .execute(self.pool.as_ref())
        .await?;

        info!("Deleted webhook {}", webhook_id);
        Ok(())
    }

    pub async fn trigger_event(&self, event: WebhookEvent) -> Result<(), WebhookError> {
        let event_type = Self::get_event_type(&event);
        
        // Find webhooks subscribed to this event
        let webhook_ids = {
            let filters = self.event_filters.read().await;
            filters.get(&event_type).cloned().unwrap_or_default()
        };

        if webhook_ids.is_empty() {
            debug!("No webhooks subscribed to event type: {}", event_type);
            return Ok(());
        }

        let webhooks = self.webhooks.read().await;
        
        for webhook_id in webhook_ids {
            if let Some(config) = webhooks.get(&webhook_id) {
                if !config.enabled {
                    continue;
                }

                // Check rate limit
                if !self.check_rate_limit(&webhook_id).await {
                    warn!("Rate limit exceeded for webhook {}", webhook_id);
                    continue;
                }

                // Create delivery
                let delivery = WebhookDelivery {
                    id: Uuid::new_v4().to_string(),
                    webhook_id: webhook_id.clone(),
                    event_type: event_type.clone(),
                    payload: serde_json::to_value(&event)?,
                    status: DeliveryStatus::Pending,
                    attempts: 0,
                    response_status: None,
                    response_body: None,
                    error_message: None,
                    created_at: Utc::now(),
                    delivered_at: None,
                    next_retry_at: None,
                };

                // Queue for delivery
                self.queue_delivery(delivery).await?;
            }
        }

        Ok(())
    }

    async fn queue_delivery(&self, delivery: WebhookDelivery) -> Result<(), WebhookError> {
        // Store in database
        sqlx::query!(
            r#"
            INSERT INTO webhook_deliveries 
            (id, webhook_id, event_type, payload, status, attempts, created_at)
            VALUES ($1, $2, $3, $4, $5, $6, $7)
            "#,
            delivery.id,
            delivery.webhook_id,
            delivery.event_type,
            delivery.payload,
            serde_json::to_value(&delivery.status)?,
            delivery.attempts as i32,
            delivery.created_at
        )
        .execute(self.pool.as_ref())
        .await?;

        // Add to queue
        self.delivery_queue.write().await.push(delivery);
        
        Ok(())
    }

    async fn check_rate_limit(&self, webhook_id: &str) -> bool {
        let mut rate_limiter = self.rate_limiter.write().await;
        let now = Utc::now();
        
        let state = rate_limiter
            .entry(webhook_id.to_string())
            .or_insert_with(|| RateLimitState {
                requests_count: 0,
                window_start: now,
                max_requests_per_minute: 60,
            });

        // Reset window if needed
        if now.signed_duration_since(state.window_start).num_seconds() >= 60 {
            state.requests_count = 0;
            state.window_start = now;
        }

        if state.requests_count >= state.max_requests_per_minute {
            return false;
        }

        state.requests_count += 1;
        true
    }

    fn start_delivery_worker(&self) {
        let manager = self.clone();
        
        tokio::spawn(async move {
            let mut interval = tokio::time::interval(std::time::Duration::from_secs(1));
            
            loop {
                interval.tick().await;
                
                if let Err(e) = manager.process_delivery_queue().await {
                    error!("Error processing delivery queue: {}", e);
                }
            }
        });
    }

    fn start_retry_worker(&self) {
        let manager = self.clone();
        
        tokio::spawn(async move {
            let mut interval = tokio::time::interval(std::time::Duration::from_secs(30));
            
            loop {
                interval.tick().await;
                
                if let Err(e) = manager.process_retries().await {
                    error!("Error processing retries: {}", e);
                }
            }
        });
    }

    async fn process_delivery_queue(&self) -> Result<(), WebhookError> {
        let mut queue = self.delivery_queue.write().await;
        
        if queue.is_empty() {
            return Ok(());
        }

        let deliveries: Vec<_> = queue.drain(..queue.len().min(10)).collect();
        drop(queue);

        for mut delivery in deliveries {
            let webhooks = self.webhooks.read().await;
            
            if let Some(config) = webhooks.get(&delivery.webhook_id) {
                // Attempt delivery
                let payload = WebhookPayload::new(
                    serde_json::from_value(delivery.payload.clone())?,
                    "v1".to_string(),
                );

                let result = self.sender.send_webhook(
                    &config.url,
                    &config.secret,
                    payload,
                    &config.headers,
                ).await;

                match result {
                    DeliveryResult::Success { status_code, response_body } => {
                        delivery.status = DeliveryStatus::Success;
                        delivery.response_status = Some(status_code);
                        delivery.response_body = Some(response_body);
                        delivery.delivered_at = Some(Utc::now());
                        
                        // Update success count
                        self.update_webhook_stats(&delivery.webhook_id, true).await;
                    }
                    DeliveryResult::Failed { error, should_retry } => {
                        delivery.attempts += 1;
                        delivery.error_message = Some(error.clone());
                        
                        if should_retry && delivery.attempts < config.retry_policy.max_retries {
                            delivery.status = DeliveryStatus::Retrying;
                            delivery.next_retry_at = Some(
                                Utc::now() + chrono::Duration::milliseconds(
                                    self.calculate_retry_delay(&config.retry_policy, delivery.attempts)
                                )
                            );
                            
                            // Queue for retry
                            self.queue_retry(delivery.clone()).await?;
                        } else {
                            delivery.status = DeliveryStatus::Failed;
                            
                            // Update failure count
                            self.update_webhook_stats(&delivery.webhook_id, false).await;
                        }
                    }
                }

                // Update delivery in database
                self.update_delivery_status(&delivery).await?;
            }
        }

        Ok(())
    }

    async fn process_retries(&self) -> Result<(), WebhookError> {
        let now = Utc::now();
        
        // Get deliveries ready for retry
        let deliveries = sqlx::query_as!(
            WebhookDeliveryRow,
            r#"
            SELECT id, webhook_id, event_type, payload, status, attempts,
                   response_status, response_body, error_message,
                   created_at, delivered_at, next_retry_at
            FROM webhook_deliveries
            WHERE status = 'Retrying' AND next_retry_at <= $1
            LIMIT 20
            "#,
            now
        )
        .fetch_all(self.pool.as_ref())
        .await?;

        for row in deliveries {
            let delivery = row.into_webhook_delivery()?;
            self.delivery_queue.write().await.push(delivery);
        }

        Ok(())
    }

    async fn queue_retry(&self, delivery: WebhookDelivery) -> Result<(), WebhookError> {
        sqlx::query!(
            r#"
            UPDATE webhook_deliveries
            SET status = $2, next_retry_at = $3, attempts = $4
            WHERE id = $1
            "#,
            delivery.id,
            serde_json::to_value(&delivery.status)?,
            delivery.next_retry_at,
            delivery.attempts as i32
        )
        .execute(self.pool.as_ref())
        .await?;

        Ok(())
    }

    async fn update_delivery_status(&self, delivery: &WebhookDelivery) -> Result<(), WebhookError> {
        sqlx::query!(
            r#"
            UPDATE webhook_deliveries
            SET status = $2, attempts = $3, response_status = $4,
                response_body = $5, error_message = $6, delivered_at = $7
            WHERE id = $1
            "#,
            delivery.id,
            serde_json::to_value(&delivery.status)?,
            delivery.attempts as i32,
            delivery.response_status.map(|s| s as i32),
            delivery.response_body,
            delivery.error_message,
            delivery.delivered_at
        )
        .execute(self.pool.as_ref())
        .await?;

        Ok(())
    }

    async fn update_webhook_stats(&self, webhook_id: &str, success: bool) {
        let result = if success {
            sqlx::query!(
                r#"
                UPDATE webhooks
                SET success_count = success_count + 1,
                    last_triggered_at = $2
                WHERE id = $1
                "#,
                webhook_id,
                Utc::now()
            )
            .execute(self.pool.as_ref())
            .await
        } else {
            sqlx::query!(
                r#"
                UPDATE webhooks
                SET failure_count = failure_count + 1,
                    last_triggered_at = $2
                WHERE id = $1
                "#,
                webhook_id,
                Utc::now()
            )
            .execute(self.pool.as_ref())
            .await
        };

        if let Err(e) = result {
            error!("Failed to update webhook stats: {}", e);
        }
    }

    fn calculate_retry_delay(&self, policy: &RetryPolicy, attempt: u32) -> i64 {
        let delay = policy.initial_delay_ms as f64 * policy.exponential_base.powi(attempt as i32 - 1) as f64;
        delay.min(policy.max_delay_ms as f64) as i64
    }

    fn validate_url(url: &str) -> bool {
        // Basic URL validation
        url.starts_with("https://") || url.starts_with("http://")
    }

    fn get_event_type(event: &WebhookEvent) -> String {
        match event {
            WebhookEvent::StreamCreated(_) => "stream.created",
            WebhookEvent::StreamStarted(_) => "stream.started",
            WebhookEvent::StreamStopped(_) => "stream.stopped",
            WebhookEvent::StreamArchived(_) => "stream.archived",
            WebhookEvent::ViewerJoined(_) => "viewer.joined",
            WebhookEvent::ViewerLeft(_) => "viewer.left",
            WebhookEvent::RecordingStarted(_) => "recording.started",
            WebhookEvent::RecordingCompleted(_) => "recording.completed",
            WebhookEvent::TranscodingStarted(_) => "transcoding.started",
            WebhookEvent::TranscodingCompleted(_) => "transcoding.completed",
            WebhookEvent::TranscodingFailed(_) => "transcoding.failed",
            WebhookEvent::QualityChanged(_) => "quality.changed",
            WebhookEvent::ErrorOccurred(_) => "error.occurred",
            WebhookEvent::AlertTriggered(_) => "alert.triggered",
        }.to_string()
    }
}

impl Clone for WebhookManager {
    fn clone(&self) -> Self {
        Self {
            pool: self.pool.clone(),
            sender: self.sender.clone(),
            webhooks: self.webhooks.clone(),
            delivery_queue: self.delivery_queue.clone(),
            event_filters: self.event_filters.clone(),
            rate_limiter: self.rate_limiter.clone(),
        }
    }
}

// Database row structs for type safety
struct WebhookConfigRow {
    id: String,
    user_id: String,
    url: String,
    secret: String,
    events: Vec<String>,
    enabled: bool,
    retry_policy: serde_json::Value,
    headers: serde_json::Value,
    created_at: DateTime<Utc>,
    updated_at: DateTime<Utc>,
    last_triggered_at: Option<DateTime<Utc>>,
    failure_count: i32,
    success_count: i32,
}

impl WebhookConfigRow {
    fn into_webhook_config(self) -> Result<WebhookConfig, WebhookError> {
        Ok(WebhookConfig {
            id: self.id,
            user_id: self.user_id,
            url: self.url,
            secret: self.secret,
            events: self.events,
            enabled: self.enabled,
            retry_policy: serde_json::from_value(self.retry_policy)?,
            headers: serde_json::from_value(self.headers)?,
            created_at: self.created_at,
            updated_at: self.updated_at,
            last_triggered_at: self.last_triggered_at,
            failure_count: self.failure_count as u32,
            success_count: self.success_count as u32,
        })
    }
}

struct WebhookDeliveryRow {
    id: String,
    webhook_id: String,
    event_type: String,
    payload: serde_json::Value,
    status: serde_json::Value,
    attempts: i32,
    response_status: Option<i32>,
    response_body: Option<String>,
    error_message: Option<String>,
    created_at: DateTime<Utc>,
    delivered_at: Option<DateTime<Utc>>,
    next_retry_at: Option<DateTime<Utc>>,
}

impl WebhookDeliveryRow {
    fn into_webhook_delivery(self) -> Result<WebhookDelivery, WebhookError> {
        Ok(WebhookDelivery {
            id: self.id,
            webhook_id: self.webhook_id,
            event_type: self.event_type,
            payload: self.payload,
            status: serde_json::from_value(self.status)?,
            attempts: self.attempts as u32,
            response_status: self.response_status.map(|s| s as u16),
            response_body: self.response_body,
            error_message: self.error_message,
            created_at: self.created_at,
            delivered_at: self.delivered_at,
            next_retry_at: self.next_retry_at,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_retry_delay_calculation() {
        let policy = RetryPolicy {
            max_retries: 5,
            initial_delay_ms: 1000,
            max_delay_ms: 60000,
            exponential_base: 2.0,
        };

        let manager = WebhookManager {
            pool: Arc::new(unsafe { std::mem::zeroed() }),
            sender: Arc::new(WebhookSender::new()),
            webhooks: Arc::new(RwLock::new(HashMap::new())),
            delivery_queue: Arc::new(RwLock::new(Vec::new())),
            event_filters: Arc::new(RwLock::new(HashMap::new())),
            rate_limiter: Arc::new(RwLock::new(HashMap::new())),
        };

        assert_eq!(manager.calculate_retry_delay(&policy, 1), 1000);
        assert_eq!(manager.calculate_retry_delay(&policy, 2), 2000);
        assert_eq!(manager.calculate_retry_delay(&policy, 3), 4000);
        assert_eq!(manager.calculate_retry_delay(&policy, 10), 60000); // Max delay
    }

    #[test]
    fn test_url_validation() {
        assert!(WebhookManager::validate_url("https://example.com/webhook"));
        assert!(WebhookManager::validate_url("http://localhost:8080/webhook"));
        assert!(!WebhookManager::validate_url("ftp://example.com"));
        assert!(!WebhookManager::validate_url("not-a-url"));
    }
}