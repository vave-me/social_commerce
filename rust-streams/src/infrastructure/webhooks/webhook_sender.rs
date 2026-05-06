use std::collections::HashMap;
use std::time::Duration;
use reqwest::{Client, StatusCode};
use async_trait::async_trait;
use thiserror::Error;
use tracing::{info, warn, error, debug};
use hmac::{Hmac, Mac};
use sha2::Sha256;
use base64::{Engine as _, engine::general_purpose};
use serde_json;

use super::webhook_events::WebhookPayload;

#[derive(Error, Debug)]
pub enum SendError {
    #[error("HTTP error: {0}")]
    HttpError(#[from] reqwest::Error),
    #[error("Serialization error: {0}")]
    SerializationError(#[from] serde_json::Error),
    #[error("Timeout after {0} seconds")]
    Timeout(u64),
    #[error("Invalid response: {0}")]
    InvalidResponse(String),
    #[error("Rate limited")]
    RateLimited,
    #[error("Server error: {0}")]
    ServerError(String),
}

#[derive(Debug, Clone)]
pub enum DeliveryResult {
    Success {
        status_code: u16,
        response_body: String,
    },
    Failed {
        error: String,
        should_retry: bool,
    },
}

type HmacSha256 = Hmac<Sha256>;

pub struct WebhookSender {
    client: Client,
    timeout_seconds: u64,
    max_response_size: usize,
}

impl WebhookSender {
    pub fn new() -> Self {
        Self::with_config(30, 10_000_000) // 30s timeout, 10MB max response
    }

    pub fn with_config(timeout_seconds: u64, max_response_size: usize) -> Self {
        let client = Client::builder()
            .timeout(Duration::from_secs(timeout_seconds))
            .user_agent("RustStreams/1.0 WebhookSender")
            .danger_accept_invalid_certs(false)
            .redirect(reqwest::redirect::Policy::limited(5))
            .pool_idle_timeout(Duration::from_secs(90))
            .pool_max_idle_per_host(10)
            .build()
            .expect("Failed to create HTTP client");

        Self {
            client,
            timeout_seconds,
            max_response_size,
        }
    }

    pub async fn send_webhook(
        &self,
        url: &str,
        secret: &str,
        mut payload: WebhookPayload,
        custom_headers: &HashMap<String, String>,
    ) -> DeliveryResult {
        // Generate signature
        let signature = self.generate_signature(secret, &payload);
        payload = payload.with_signature(signature.clone());

        // Serialize payload
        let payload_json = match serde_json::to_string(&payload) {
            Ok(json) => json,
            Err(e) => {
                return DeliveryResult::Failed {
                    error: format!("Failed to serialize payload: {}", e),
                    should_retry: false,
                };
            }
        };

        // Build request
        let mut request = self.client
            .post(url)
            .header("Content-Type", "application/json")
            .header("X-Webhook-Id", &payload.webhook_id)
            .header("X-Webhook-Timestamp", payload.timestamp.to_rfc3339())
            .header("X-Webhook-Signature", &signature)
            .header("X-Webhook-Signature-256", &signature) // Alternative header name
            .header("X-Idempotency-Key", &payload.metadata.idempotency_key)
            .header("X-API-Version", &payload.metadata.api_version)
            .body(payload_json.clone());

        // Add custom headers
        for (key, value) in custom_headers {
            request = request.header(key, value);
        }

        // Send request
        debug!("Sending webhook to {}", url);
        
        match request.send().await {
            Ok(response) => {
                let status = response.status();
                let status_code = status.as_u16();
                
                debug!("Webhook response: {} from {}", status_code, url);

                // Get response body (limited size)
                let response_body = match response.bytes().await {
                    Ok(bytes) => {
                        let truncated = if bytes.len() > self.max_response_size {
                            &bytes[..self.max_response_size]
                        } else {
                            &bytes[..]
                        };
                        String::from_utf8_lossy(truncated).to_string()
                    }
                    Err(e) => {
                        warn!("Failed to read response body: {}", e);
                        String::new()
                    }
                };

                // Determine result based on status code
                match status {
                    StatusCode::OK | StatusCode::CREATED | StatusCode::ACCEPTED | StatusCode::NO_CONTENT => {
                        info!("Webhook delivered successfully to {}", url);
                        DeliveryResult::Success {
                            status_code,
                            response_body,
                        }
                    }
                    StatusCode::TOO_MANY_REQUESTS => {
                        warn!("Rate limited by webhook endpoint: {}", url);
                        DeliveryResult::Failed {
                            error: "Rate limited".to_string(),
                            should_retry: true,
                        }
                    }
                    StatusCode::REQUEST_TIMEOUT | StatusCode::GATEWAY_TIMEOUT => {
                        warn!("Timeout from webhook endpoint: {}", url);
                        DeliveryResult::Failed {
                            error: format!("Timeout: {}", status),
                            should_retry: true,
                        }
                    }
                    StatusCode::BAD_GATEWAY | StatusCode::SERVICE_UNAVAILABLE | StatusCode::GATEWAY_TIMEOUT => {
                        warn!("Server error from webhook endpoint: {} - {}", url, status);
                        DeliveryResult::Failed {
                            error: format!("Server error: {}", status),
                            should_retry: true,
                        }
                    }
                    StatusCode::UNAUTHORIZED | StatusCode::FORBIDDEN => {
                        error!("Authentication failed for webhook: {} - {}", url, status);
                        DeliveryResult::Failed {
                            error: format!("Authentication failed: {}", status),
                            should_retry: false,
                        }
                    }
                    StatusCode::NOT_FOUND | StatusCode::GONE => {
                        error!("Webhook endpoint not found: {} - {}", url, status);
                        DeliveryResult::Failed {
                            error: format!("Endpoint not found: {}", status),
                            should_retry: false,
                        }
                    }
                    _ if status.is_client_error() => {
                        error!("Client error from webhook: {} - {}", url, status);
                        DeliveryResult::Failed {
                            error: format!("Client error: {} - {}", status, response_body),
                            should_retry: false,
                        }
                    }
                    _ if status.is_server_error() => {
                        warn!("Server error from webhook: {} - {}", url, status);
                        DeliveryResult::Failed {
                            error: format!("Server error: {} - {}", status, response_body),
                            should_retry: true,
                        }
                    }
                    _ => {
                        warn!("Unexpected response from webhook: {} - {}", url, status);
                        DeliveryResult::Failed {
                            error: format!("Unexpected response: {}", status),
                            should_retry: false,
                        }
                    }
                }
            }
            Err(e) => {
                error!("Failed to send webhook to {}: {}", url, e);
                
                // Determine if we should retry based on error type
                let should_retry = if e.is_timeout() {
                    true
                } else if e.is_connect() {
                    true
                } else if e.is_request() {
                    false
                } else {
                    true
                };

                DeliveryResult::Failed {
                    error: e.to_string(),
                    should_retry,
                }
            }
        }
    }

    fn generate_signature(&self, secret: &str, payload: &WebhookPayload) -> String {
        // Create HMAC-SHA256 signature
        let mut mac = HmacSha256::new_from_slice(secret.as_bytes())
            .expect("HMAC can take key of any size");
        
        // Sign the payload
        let payload_str = serde_json::to_string(payload)
            .expect("Failed to serialize payload for signing");
        mac.update(payload_str.as_bytes());
        
        // Get signature and encode as base64
        let result = mac.finalize();
        let signature_bytes = result.into_bytes();
        
        format!("sha256={}", general_purpose::STANDARD.encode(signature_bytes))
    }

    pub async fn verify_signature(
        &self,
        secret: &str,
        payload: &str,
        provided_signature: &str,
    ) -> bool {
        // Remove prefix if present
        let signature = provided_signature
            .strip_prefix("sha256=")
            .unwrap_or(provided_signature);

        // Create HMAC
        let mut mac = HmacSha256::new_from_slice(secret.as_bytes())
            .expect("HMAC can take key of any size");
        mac.update(payload.as_bytes());
        
        // Verify
        let expected = general_purpose::STANDARD.encode(mac.finalize().into_bytes());
        
        // Constant-time comparison
        Self::constant_time_compare(&expected, signature)
    }

    fn constant_time_compare(a: &str, b: &str) -> bool {
        if a.len() != b.len() {
            return false;
        }
        
        let mut result = 0u8;
        for (byte_a, byte_b) in a.bytes().zip(b.bytes()) {
            result |= byte_a ^ byte_b;
        }
        
        result == 0
    }

    pub async fn test_webhook(
        &self,
        url: &str,
        secret: &str,
    ) -> Result<(), SendError> {
        // Send a test webhook
        let test_payload = WebhookPayload::new(
            super::webhook_events::WebhookEvent::error_occurred(
                "test".to_string(),
                "TEST_001".to_string(),
                "This is a test webhook".to_string(),
                super::webhook_events::ErrorSeverity::Info,
                "webhook_tester".to_string(),
            ),
            "v1".to_string(),
        );

        match self.send_webhook(url, secret, test_payload, &HashMap::new()).await {
            DeliveryResult::Success { .. } => Ok(()),
            DeliveryResult::Failed { error, .. } => Err(SendError::InvalidResponse(error)),
        }
    }
}

// Batch webhook sender for high-throughput scenarios
pub struct BatchWebhookSender {
    sender: WebhookSender,
    batch_size: usize,
    flush_interval: Duration,
}

impl BatchWebhookSender {
    pub fn new(batch_size: usize, flush_interval_seconds: u64) -> Self {
        Self {
            sender: WebhookSender::new(),
            batch_size,
            flush_interval: Duration::from_secs(flush_interval_seconds),
        }
    }

    pub async fn send_batch(
        &self,
        webhooks: Vec<(String, String, WebhookPayload, HashMap<String, String>)>,
    ) -> Vec<(String, DeliveryResult)> {
        let mut results = Vec::new();
        
        // Process in parallel with limited concurrency
        let semaphore = Arc::new(tokio::sync::Semaphore::new(10));
        let mut handles = Vec::new();
        
        for (url, secret, payload, headers) in webhooks {
            let sender = self.sender.clone();
            let permit = semaphore.clone().acquire_owned().await.unwrap();
            
            let handle = tokio::spawn(async move {
                let result = sender.send_webhook(&url, &secret, payload, &headers).await;
                drop(permit);
                (url, result)
            });
            
            handles.push(handle);
        }
        
        for handle in handles {
            if let Ok(result) = handle.await {
                results.push(result);
            }
        }
        
        results
    }
}

impl Clone for WebhookSender {
    fn clone(&self) -> Self {
        Self::with_config(self.timeout_seconds, self.max_response_size)
    }
}

use std::sync::Arc;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_signature_generation() {
        let sender = WebhookSender::new();
        let secret = "test_secret";
        
        let payload = WebhookPayload::new(
            super::super::webhook_events::WebhookEvent::error_occurred(
                "test".to_string(),
                "TEST".to_string(),
                "Test message".to_string(),
                super::super::webhook_events::ErrorSeverity::Info,
                "test".to_string(),
            ),
            "v1".to_string(),
        );
        
        let signature = sender.generate_signature(secret, &payload);
        assert!(signature.starts_with("sha256="));
        assert!(!signature[7..].is_empty());
    }

    #[tokio::test]
    async fn test_signature_verification() {
        let sender = WebhookSender::new();
        let secret = "test_secret";
        let payload = r#"{"test":"data"}"#;
        
        // Generate signature
        let mut mac = HmacSha256::new_from_slice(secret.as_bytes()).unwrap();
        mac.update(payload.as_bytes());
        let signature = format!("sha256={}", general_purpose::STANDARD.encode(mac.finalize().into_bytes()));
        
        // Verify
        assert!(sender.verify_signature(secret, payload, &signature).await);
        assert!(!sender.verify_signature(secret, payload, "invalid_signature").await);
    }

    #[test]
    fn test_constant_time_compare() {
        assert!(WebhookSender::constant_time_compare("test", "test"));
        assert!(!WebhookSender::constant_time_compare("test", "test2"));
        assert!(!WebhookSender::constant_time_compare("test", "tes"));
    }
}