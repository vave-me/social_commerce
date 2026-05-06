use std::time::Duration;
use async_trait::async_trait;
use rand::Rng;
use tracing::{info, warn};
use futures::future::BoxFuture;

#[derive(Debug, Clone)]
pub struct RetryConfig {
    pub max_attempts: u32,
    pub initial_delay: Duration,
    pub max_delay: Duration,
    pub exponential_base: u32,
    pub jitter: bool,
}

impl Default for RetryConfig {
    fn default() -> Self {
        Self {
            max_attempts: 3,
            initial_delay: Duration::from_millis(100),
            max_delay: Duration::from_secs(10),
            exponential_base: 2,
            jitter: true,
        }
    }
}

pub struct RetryPolicy {
    config: RetryConfig,
}

impl RetryPolicy {
    pub fn new(config: RetryConfig) -> Self {
        Self { config }
    }

    pub async fn execute<F, T, E>(&self, operation_name: &str, f: F) -> Result<T, E>
    where
        F: Fn() -> BoxFuture<'static, Result<T, E>>,
        E: std::error::Error,
    {
        let mut attempt = 0;
        let mut delay = self.config.initial_delay;

        loop {
            attempt += 1;
            
            match f().await {
                Ok(result) => {
                    if attempt > 1 {
                        info!("Operation '{}' succeeded after {} attempts", operation_name, attempt);
                    }
                    return Ok(result);
                }
                Err(e) => {
                    if attempt >= self.config.max_attempts {
                        warn!("Operation '{}' failed after {} attempts: {}", 
                              operation_name, attempt, e);
                        return Err(e);
                    }

                    warn!("Operation '{}' failed (attempt {}/{}): {}", 
                          operation_name, attempt, self.config.max_attempts, e);

                    // Calculate next delay
                    let next_delay = self.calculate_delay(attempt, delay);
                    
                    info!("Retrying '{}' after {:?}", operation_name, next_delay);
                    tokio::time::sleep(next_delay).await;
                    
                    delay = next_delay;
                }
            }
        }
    }

    pub async fn execute_with_condition<F, P, T, E>(
        &self,
        operation_name: &str,
        f: F,
        should_retry: P,
    ) -> Result<T, E>
    where
        F: Fn() -> BoxFuture<'static, Result<T, E>>,
        P: Fn(&E) -> bool,
        E: std::error::Error,
    {
        let mut attempt = 0;
        let mut delay = self.config.initial_delay;

        loop {
            attempt += 1;
            
            match f().await {
                Ok(result) => {
                    if attempt > 1 {
                        info!("Operation '{}' succeeded after {} attempts", operation_name, attempt);
                    }
                    return Ok(result);
                }
                Err(e) => {
                    if !should_retry(&e) {
                        warn!("Operation '{}' failed with non-retryable error: {}", 
                              operation_name, e);
                        return Err(e);
                    }

                    if attempt >= self.config.max_attempts {
                        warn!("Operation '{}' failed after {} attempts: {}", 
                              operation_name, attempt, e);
                        return Err(e);
                    }

                    warn!("Operation '{}' failed (attempt {}/{}): {}", 
                          operation_name, attempt, self.config.max_attempts, e);

                    let next_delay = self.calculate_delay(attempt, delay);
                    
                    info!("Retrying '{}' after {:?}", operation_name, next_delay);
                    tokio::time::sleep(next_delay).await;
                    
                    delay = next_delay;
                }
            }
        }
    }

    fn calculate_delay(&self, attempt: u32, current_delay: Duration) -> Duration {
        // Exponential backoff
        let mut delay = current_delay
            .checked_mul(self.config.exponential_base)
            .unwrap_or(self.config.max_delay);

        // Cap at max delay
        if delay > self.config.max_delay {
            delay = self.config.max_delay;
        }

        // Add jitter
        if self.config.jitter {
            let mut rng = rand::thread_rng();
            let jitter_ms = rng.gen_range(0..delay.as_millis() / 4) as u64;
            delay = delay + Duration::from_millis(jitter_ms);
        }

        delay
    }
}

// Retry decorator for functions
pub struct RetryDecorator<F> {
    inner: F,
    retry_policy: RetryPolicy,
    operation_name: String,
}

impl<F> RetryDecorator<F> {
    pub fn new(inner: F, retry_policy: RetryPolicy, operation_name: String) -> Self {
        Self {
            inner,
            retry_policy,
            operation_name,
        }
    }
}

#[async_trait]
impl<F, T, E> AsyncFunction<T, E> for RetryDecorator<F>
where
    F: AsyncFunction<T, E> + Send + Sync,
    T: Send,
    E: std::error::Error + Send,
{
    async fn call(&self) -> Result<T, E> {
        self.retry_policy
            .execute(&self.operation_name, || self.inner.call())
            .await
    }
}

#[async_trait]
pub trait AsyncFunction<T, E>: Send + Sync {
    async fn call(&self) -> Result<T, E>;
}

// Exponential backoff iterator
pub struct ExponentialBackoff {
    current: Duration,
    max: Duration,
    multiplier: u32,
    attempt: u32,
    max_attempts: u32,
}

impl ExponentialBackoff {
    pub fn new(initial: Duration, max: Duration, max_attempts: u32) -> Self {
        Self {
            current: initial,
            max,
            multiplier: 2,
            attempt: 0,
            max_attempts,
        }
    }

    pub fn with_multiplier(mut self, multiplier: u32) -> Self {
        self.multiplier = multiplier;
        self
    }
}

impl Iterator for ExponentialBackoff {
    type Item = Duration;

    fn next(&mut self) -> Option<Self::Item> {
        if self.attempt >= self.max_attempts {
            return None;
        }

        self.attempt += 1;
        
        let delay = self.current;
        
        self.current = self.current
            .checked_mul(self.multiplier)
            .unwrap_or(self.max)
            .min(self.max);

        Some(delay)
    }
}

// Helper function for simple retry
pub async fn retry<F, T, E>(
    f: F,
    max_attempts: u32,
) -> Result<T, E>
where
    F: Fn() -> BoxFuture<'static, Result<T, E>>,
    E: std::error::Error,
{
    let policy = RetryPolicy::new(RetryConfig {
        max_attempts,
        ..Default::default()
    });
    
    policy.execute("operation", f).await
}

// Helper function for retry with custom config
pub async fn retry_with_config<F, T, E>(
    f: F,
    config: RetryConfig,
) -> Result<T, E>
where
    F: Fn() -> BoxFuture<'static, Result<T, E>>,
    E: std::error::Error,
{
    let policy = RetryPolicy::new(config);
    policy.execute("operation", f).await
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU32, Ordering};
    use std::sync::Arc;

    #[tokio::test]
    async fn test_retry_succeeds_on_second_attempt() {
        let attempts = Arc::new(AtomicU32::new(0));
        let attempts_clone = attempts.clone();
        
        let config = RetryConfig {
            max_attempts: 3,
            initial_delay: Duration::from_millis(10),
            ..Default::default()
        };
        
        let policy = RetryPolicy::new(config);
        
        let result = policy.execute("test", || {
            let attempts = attempts_clone.clone();
            Box::pin(async move {
                let attempt = attempts.fetch_add(1, Ordering::SeqCst);
                if attempt == 0 {
                    Err(std::io::Error::new(std::io::ErrorKind::Other, "first attempt fails"))
                } else {
                    Ok(42)
                }
            })
        }).await;
        
        assert!(result.is_ok());
        assert_eq!(result.unwrap(), 42);
        assert_eq!(attempts.load(Ordering::SeqCst), 2);
    }

    #[tokio::test]
    async fn test_retry_fails_after_max_attempts() {
        let attempts = Arc::new(AtomicU32::new(0));
        let attempts_clone = attempts.clone();
        
        let config = RetryConfig {
            max_attempts: 3,
            initial_delay: Duration::from_millis(10),
            ..Default::default()
        };
        
        let policy = RetryPolicy::new(config);
        
        let result = policy.execute("test", || {
            let attempts = attempts_clone.clone();
            Box::pin(async move {
                attempts.fetch_add(1, Ordering::SeqCst);
                Err::<i32, std::io::Error>(std::io::Error::new(
                    std::io::ErrorKind::Other,
                    "always fails"
                ))
            })
        }).await;
        
        assert!(result.is_err());
        assert_eq!(attempts.load(Ordering::SeqCst), 3);
    }

    #[test]
    fn test_exponential_backoff() {
        let backoff = ExponentialBackoff::new(
            Duration::from_millis(100),
            Duration::from_secs(10),
            5,
        );
        
        let delays: Vec<Duration> = backoff.collect();
        
        assert_eq!(delays.len(), 5);
        assert_eq!(delays[0], Duration::from_millis(100));
        assert_eq!(delays[1], Duration::from_millis(200));
        assert_eq!(delays[2], Duration::from_millis(400));
        assert_eq!(delays[3], Duration::from_millis(800));
        assert_eq!(delays[4], Duration::from_millis(1600));
    }
}