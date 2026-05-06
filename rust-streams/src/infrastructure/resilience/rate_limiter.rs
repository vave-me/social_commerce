use std::sync::Arc;
use std::time::{Duration, Instant};
use tokio::sync::RwLock;
use std::collections::HashMap;
use thiserror::Error;
use tracing::{info, warn};

#[derive(Error, Debug)]
pub enum RateLimitError {
    #[error("Rate limit exceeded for key: {0}")]
    LimitExceeded(String),
    #[error("Invalid configuration: {0}")]
    InvalidConfig(String),
}

#[derive(Debug, Clone)]
pub struct RateLimitConfig {
    pub requests_per_second: f64,
    pub burst_size: u32,
    pub window_duration: Duration,
}

impl Default for RateLimitConfig {
    fn default() -> Self {
        Self {
            requests_per_second: 10.0,
            burst_size: 20,
            window_duration: Duration::from_secs(1),
        }
    }
}

// Token bucket implementation
struct TokenBucket {
    tokens: f64,
    max_tokens: f64,
    refill_rate: f64,
    last_refill: Instant,
}

impl TokenBucket {
    fn new(max_tokens: f64, refill_rate: f64) -> Self {
        Self {
            tokens: max_tokens,
            max_tokens,
            refill_rate,
            last_refill: Instant::now(),
        }
    }

    fn try_consume(&mut self, tokens: f64) -> bool {
        self.refill();
        
        if self.tokens >= tokens {
            self.tokens -= tokens;
            true
        } else {
            false
        }
    }

    fn refill(&mut self) {
        let now = Instant::now();
        let elapsed = now.duration_since(self.last_refill).as_secs_f64();
        
        let tokens_to_add = elapsed * self.refill_rate;
        self.tokens = (self.tokens + tokens_to_add).min(self.max_tokens);
        self.last_refill = now;
    }
}

pub struct RateLimiter {
    buckets: Arc<RwLock<HashMap<String, TokenBucket>>>,
    config: RateLimitConfig,
}

impl RateLimiter {
    pub fn new(config: RateLimitConfig) -> Self {
        Self {
            buckets: Arc::new(RwLock::new(HashMap::new())),
            config,
        }
    }

    pub async fn check_rate_limit(&self, key: &str) -> Result<(), RateLimitError> {
        self.check_rate_limit_with_cost(key, 1.0).await
    }

    pub async fn check_rate_limit_with_cost(
        &self,
        key: &str,
        cost: f64,
    ) -> Result<(), RateLimitError> {
        let mut buckets = self.buckets.write().await;
        
        let bucket = buckets
            .entry(key.to_string())
            .or_insert_with(|| {
                TokenBucket::new(
                    self.config.burst_size as f64,
                    self.config.requests_per_second,
                )
            });

        if bucket.try_consume(cost) {
            Ok(())
        } else {
            warn!("Rate limit exceeded for key: {}", key);
            Err(RateLimitError::LimitExceeded(key.to_string()))
        }
    }

    pub async fn get_remaining_tokens(&self, key: &str) -> f64 {
        let mut buckets = self.buckets.write().await;
        
        let bucket = buckets
            .entry(key.to_string())
            .or_insert_with(|| {
                TokenBucket::new(
                    self.config.burst_size as f64,
                    self.config.requests_per_second,
                )
            });

        bucket.refill();
        bucket.tokens
    }

    pub async fn reset(&self, key: &str) {
        let mut buckets = self.buckets.write().await;
        buckets.remove(key);
    }

    pub async fn reset_all(&self) {
        let mut buckets = self.buckets.write().await;
        buckets.clear();
    }

    // Clean up old entries to prevent memory leak
    pub async fn cleanup(&self, max_age: Duration) {
        let mut buckets = self.buckets.write().await;
        let now = Instant::now();
        
        buckets.retain(|_, bucket| {
            now.duration_since(bucket.last_refill) < max_age
        });
    }
}

// Sliding window rate limiter
pub struct SlidingWindowRateLimiter {
    windows: Arc<RwLock<HashMap<String, Vec<Instant>>>>,
    config: RateLimitConfig,
}

impl SlidingWindowRateLimiter {
    pub fn new(config: RateLimitConfig) -> Self {
        Self {
            windows: Arc::new(RwLock::new(HashMap::new())),
            config,
        }
    }

    pub async fn check_rate_limit(&self, key: &str) -> Result<(), RateLimitError> {
        let mut windows = self.windows.write().await;
        let now = Instant::now();
        let window_start = now - self.config.window_duration;
        
        let requests = windows
            .entry(key.to_string())
            .or_insert_with(Vec::new);
        
        // Remove old requests outside the window
        requests.retain(|&timestamp| timestamp > window_start);
        
        // Check if we're within the limit
        let max_requests = (self.config.requests_per_second * self.config.window_duration.as_secs_f64()) as usize;
        
        if requests.len() < max_requests {
            requests.push(now);
            Ok(())
        } else {
            warn!("Rate limit exceeded for key: {} (sliding window)", key);
            Err(RateLimitError::LimitExceeded(key.to_string()))
        }
    }

    pub async fn get_request_count(&self, key: &str) -> usize {
        let mut windows = self.windows.write().await;
        let now = Instant::now();
        let window_start = now - self.config.window_duration;
        
        let requests = windows
            .entry(key.to_string())
            .or_insert_with(Vec::new);
        
        requests.retain(|&timestamp| timestamp > window_start);
        requests.len()
    }

    pub async fn cleanup(&self) {
        let mut windows = self.windows.write().await;
        let now = Instant::now();
        let window_start = now - self.config.window_duration;
        
        for requests in windows.values_mut() {
            requests.retain(|&timestamp| timestamp > window_start);
        }
        
        // Remove empty entries
        windows.retain(|_, requests| !requests.is_empty());
    }
}

// Distributed rate limiter (uses Redis-like backend)
pub struct DistributedRateLimiter {
    local_limiter: RateLimiter,
    sync_interval: Duration,
}

impl DistributedRateLimiter {
    pub fn new(config: RateLimitConfig, sync_interval: Duration) -> Self {
        Self {
            local_limiter: RateLimiter::new(config),
            sync_interval,
        }
    }

    pub async fn check_rate_limit(&self, key: &str) -> Result<(), RateLimitError> {
        // In production, this would sync with Redis or another distributed store
        // For now, use local limiter
        self.local_limiter.check_rate_limit(key).await
    }

    pub async fn sync_with_backend(&self) {
        // In production, sync with distributed backend
        info!("Syncing rate limits with distributed backend");
    }
}

// Rate limit middleware builder
pub struct RateLimitBuilder {
    limiters: HashMap<String, Arc<RateLimiter>>,
}

impl RateLimitBuilder {
    pub fn new() -> Self {
        Self {
            limiters: HashMap::new(),
        }
    }

    pub fn add_limiter(mut self, name: String, config: RateLimitConfig) -> Self {
        self.limiters.insert(name, Arc::new(RateLimiter::new(config)));
        self
    }

    pub fn build(self) -> RateLimitMiddleware {
        RateLimitMiddleware {
            limiters: self.limiters,
        }
    }
}

pub struct RateLimitMiddleware {
    limiters: HashMap<String, Arc<RateLimiter>>,
}

impl RateLimitMiddleware {
    pub async fn check(&self, limiter_name: &str, key: &str) -> Result<(), RateLimitError> {
        if let Some(limiter) = self.limiters.get(limiter_name) {
            limiter.check_rate_limit(key).await
        } else {
            Err(RateLimitError::InvalidConfig(
                format!("Limiter '{}' not found", limiter_name)
            ))
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_token_bucket_rate_limiter() {
        let config = RateLimitConfig {
            requests_per_second: 10.0,
            burst_size: 5,
            window_duration: Duration::from_secs(1),
        };
        
        let limiter = RateLimiter::new(config);
        
        // Should allow burst
        for _ in 0..5 {
            assert!(limiter.check_rate_limit("test").await.is_ok());
        }
        
        // Should be rate limited
        assert!(limiter.check_rate_limit("test").await.is_err());
        
        // Wait for refill
        tokio::time::sleep(Duration::from_millis(200)).await;
        
        // Should allow more requests
        assert!(limiter.check_rate_limit("test").await.is_ok());
    }

    #[tokio::test]
    async fn test_sliding_window_rate_limiter() {
        let config = RateLimitConfig {
            requests_per_second: 2.0,
            burst_size: 10,
            window_duration: Duration::from_secs(1),
        };
        
        let limiter = SlidingWindowRateLimiter::new(config);
        
        // Should allow 2 requests
        assert!(limiter.check_rate_limit("test").await.is_ok());
        assert!(limiter.check_rate_limit("test").await.is_ok());
        
        // Should be rate limited
        assert!(limiter.check_rate_limit("test").await.is_err());
        
        // Wait for window to slide
        tokio::time::sleep(Duration::from_secs(1)).await;
        
        // Should allow more requests
        assert!(limiter.check_rate_limit("test").await.is_ok());
    }

    #[tokio::test]
    async fn test_different_keys() {
        let config = RateLimitConfig {
            requests_per_second: 1.0,
            burst_size: 1,
            window_duration: Duration::from_secs(1),
        };
        
        let limiter = RateLimiter::new(config);
        
        // Different keys should have separate limits
        assert!(limiter.check_rate_limit("user1").await.is_ok());
        assert!(limiter.check_rate_limit("user2").await.is_ok());
        
        // Same key should be limited
        assert!(limiter.check_rate_limit("user1").await.is_err());
        assert!(limiter.check_rate_limit("user2").await.is_err());
    }
}