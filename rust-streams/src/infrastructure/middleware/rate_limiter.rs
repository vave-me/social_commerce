use axum::{
    extract::{State, Request, ConnectInfo},
    middleware::Next,
    response::Response,
    http::StatusCode,
};
use std::net::SocketAddr;
use std::sync::Arc;
use std::time::{Duration, Instant};
use tokio::sync::RwLock;
use std::collections::HashMap;
use governor::{Quota, RateLimiter as Gov, Jitter};
use tower_governor::governor::clock::{QuantaInstant, QuantaClock};
use tracing::{warn, debug};

#[derive(Clone)]
pub struct RateLimiter {
    global_limiter: Arc<Gov<String, governor::state::InMemoryState, QuantaClock>>,
    ip_limiters: Arc<RwLock<HashMap<String, Arc<Gov<String, governor::state::InMemoryState, QuantaClock>>>>>,
    config: RateLimitConfig,
}

#[derive(Clone)]
pub struct RateLimitConfig {
    pub global_requests_per_second: u32,
    pub per_ip_requests_per_second: u32,
    pub burst_size: u32,
    pub cleanup_interval: Duration,
    pub block_duration: Duration,
    pub enable_ip_blocking: bool,
}

impl Default for RateLimitConfig {
    fn default() -> Self {
        Self {
            global_requests_per_second: 1000,
            per_ip_requests_per_second: 10,
            burst_size: 20,
            cleanup_interval: Duration::from_secs(60),
            block_duration: Duration::from_secs(300), // 5 minutes
            enable_ip_blocking: true,
        }
    }
}

impl RateLimiter {
    pub fn new(config: RateLimitConfig) -> Self {
        let global_quota = Quota::per_second(
            std::num::NonZeroU32::new(config.global_requests_per_second).unwrap()
        ).allow_burst(
            std::num::NonZeroU32::new(config.burst_size).unwrap()
        );

        let global_limiter = Arc::new(Gov::new(
            global_quota,
            governor::state::InMemoryState::default(),
            QuantaClock::default(),
        ));

        let limiter = Self {
            global_limiter,
            ip_limiters: Arc::new(RwLock::new(HashMap::new())),
            config,
        };

        // Start cleanup task
        limiter.start_cleanup_task();
        
        limiter
    }

    fn start_cleanup_task(&self) {
        let ip_limiters = self.ip_limiters.clone();
        let cleanup_interval = self.config.cleanup_interval;
        
        tokio::spawn(async move {
            let mut interval = tokio::time::interval(cleanup_interval);
            
            loop {
                interval.tick().await;
                
                let mut limiters = ip_limiters.write().await;
                let before = limiters.len();
                
                // Remove limiters that haven't been used recently
                limiters.retain(|_ip, limiter| {
                    Arc::strong_count(limiter) > 1
                });
                
                let after = limiters.len();
                if before != after {
                    debug!("Cleaned up {} inactive IP rate limiters", before - after);
                }
            }
        });
    }

    async fn get_or_create_ip_limiter(&self, ip: &str) -> Arc<Gov<String, governor::state::InMemoryState, QuantaClock>> {
        let mut limiters = self.ip_limiters.write().await;
        
        if let Some(limiter) = limiters.get(ip) {
            return limiter.clone();
        }
        
        let quota = Quota::per_second(
            std::num::NonZeroU32::new(self.config.per_ip_requests_per_second).unwrap()
        ).allow_burst(
            std::num::NonZeroU32::new(self.config.burst_size).unwrap()
        );

        let limiter = Arc::new(Gov::new(
            quota,
            governor::state::InMemoryState::default(),
            QuantaClock::default(),
        ));
        
        limiters.insert(ip.to_string(), limiter.clone());
        limiter
    }

    pub async fn check_rate_limit(&self, ip: &str) -> Result<(), RateLimitError> {
        // Check global rate limit
        let global_key = "global".to_string();
        if self.global_limiter.check_key(&global_key).is_err() {
            warn!("Global rate limit exceeded");
            return Err(RateLimitError::GlobalLimitExceeded);
        }

        // Check per-IP rate limit
        let ip_limiter = self.get_or_create_ip_limiter(ip).await;
        let ip_key = ip.to_string();
        
        if ip_limiter.check_key(&ip_key).is_err() {
            warn!("Rate limit exceeded for IP: {}", ip);
            return Err(RateLimitError::IpLimitExceeded(ip.to_string()));
        }

        Ok(())
    }
}

#[derive(Debug)]
pub enum RateLimitError {
    GlobalLimitExceeded,
    IpLimitExceeded(String),
    Blocked(String),
}

pub async fn rate_limit_middleware(
    State(limiter): State<Arc<RateLimiter>>,
    ConnectInfo(addr): ConnectInfo<SocketAddr>,
    request: Request,
    next: Next,
) -> Result<Response, StatusCode> {
    let ip = addr.ip().to_string();
    
    match limiter.check_rate_limit(&ip).await {
        Ok(()) => {
            debug!("Rate limit check passed for IP: {}", ip);
            Ok(next.run(request).await)
        }
        Err(RateLimitError::GlobalLimitExceeded) => {
            warn!("Global rate limit exceeded");
            Err(StatusCode::SERVICE_UNAVAILABLE)
        }
        Err(RateLimitError::IpLimitExceeded(_)) => {
            warn!("Rate limit exceeded for IP: {}", ip);
            Err(StatusCode::TOO_MANY_REQUESTS)
        }
        Err(RateLimitError::Blocked(_)) => {
            warn!("Blocked IP attempted access: {}", ip);
            Err(StatusCode::FORBIDDEN)
        }
    }
}

// DDoS protection with automatic blocking
pub struct DDoSProtection {
    blocked_ips: Arc<RwLock<HashMap<String, BlockedIpInfo>>>,
    suspicious_patterns: Arc<RwLock<Vec<SuspiciousPattern>>>,
    config: DDoSConfig,
}

#[derive(Clone)]
struct BlockedIpInfo {
    blocked_at: Instant,
    reason: String,
    attempts: u32,
}

#[derive(Clone)]
struct SuspiciousPattern {
    pattern: String,
    threshold: u32,
    window: Duration,
}

#[derive(Clone)]
pub struct DDoSConfig {
    pub auto_block_threshold: u32,
    pub block_duration: Duration,
    pub pattern_detection: bool,
    pub max_connections_per_ip: usize,
}

impl Default for DDoSConfig {
    fn default() -> Self {
        Self {
            auto_block_threshold: 100,
            block_duration: Duration::from_secs(3600), // 1 hour
            pattern_detection: true,
            max_connections_per_ip: 50,
        }
    }
}

impl DDoSProtection {
    pub fn new(config: DDoSConfig) -> Self {
        let protection = Self {
            blocked_ips: Arc::new(RwLock::new(HashMap::new())),
            suspicious_patterns: Arc::new(RwLock::new(Vec::new())),
            config,
        };
        
        // Start cleanup task for expired blocks
        protection.start_cleanup_task();
        
        protection
    }

    fn start_cleanup_task(&self) {
        let blocked_ips = self.blocked_ips.clone();
        let block_duration = self.config.block_duration;
        
        tokio::spawn(async move {
            let mut interval = tokio::time::interval(Duration::from_secs(60));
            
            loop {
                interval.tick().await;
                
                let mut ips = blocked_ips.write().await;
                let now = Instant::now();
                
                ips.retain(|ip, info| {
                    let expired = now.duration_since(info.blocked_at) < block_duration;
                    if !expired {
                        debug!("Unblocking IP {} after timeout", ip);
                    }
                    expired
                });
            }
        });
    }

    pub async fn check_ip(&self, ip: &str) -> Result<(), DDoSError> {
        let blocked = self.blocked_ips.read().await;
        
        if let Some(info) = blocked.get(ip) {
            return Err(DDoSError::IpBlocked {
                ip: ip.to_string(),
                reason: info.reason.clone(),
            });
        }
        
        Ok(())
    }

    pub async fn report_suspicious_activity(&self, ip: &str, reason: &str) {
        let mut blocked = self.blocked_ips.write().await;
        
        let info = blocked.entry(ip.to_string()).or_insert_with(|| {
            BlockedIpInfo {
                blocked_at: Instant::now(),
                reason: reason.to_string(),
                attempts: 0,
            }
        });
        
        info.attempts += 1;
        
        if info.attempts >= self.config.auto_block_threshold {
            warn!("Auto-blocking IP {} due to suspicious activity: {}", ip, reason);
            info.blocked_at = Instant::now();
        }
    }
}

#[derive(Debug)]
pub enum DDoSError {
    IpBlocked { ip: String, reason: String },
    PatternDetected { pattern: String },
    ConnectionLimitExceeded,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_rate_limiter() {
        let config = RateLimitConfig {
            global_requests_per_second: 10,
            per_ip_requests_per_second: 2,
            burst_size: 3,
            ..Default::default()
        };
        
        let limiter = RateLimiter::new(config);
        
        // Should allow initial requests
        assert!(limiter.check_rate_limit("127.0.0.1").await.is_ok());
        assert!(limiter.check_rate_limit("127.0.0.1").await.is_ok());
        
        // Should eventually rate limit
        for _ in 0..10 {
            let _ = limiter.check_rate_limit("127.0.0.1").await;
        }
        
        // This should be rate limited
        assert!(limiter.check_rate_limit("127.0.0.1").await.is_err());
        
        // Different IP should work
        assert!(limiter.check_rate_limit("192.168.1.1").await.is_ok());
    }

    #[tokio::test]
    async fn test_ddos_protection() {
        let config = DDoSConfig {
            auto_block_threshold: 3,
            ..Default::default()
        };
        
        let protection = DDoSProtection::new(config);
        
        // IP should not be blocked initially
        assert!(protection.check_ip("127.0.0.1").await.is_ok());
        
        // Report suspicious activity
        for _ in 0..3 {
            protection.report_suspicious_activity("127.0.0.1", "test").await;
        }
        
        // Should now be blocked
        assert!(protection.check_ip("127.0.0.1").await.is_err());
    }
}