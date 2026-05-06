use std::sync::Arc;
use std::time::{Duration, Instant};
use tokio::sync::RwLock;
use async_trait::async_trait;
use thiserror::Error;
use tracing::{info, warn, error};

#[derive(Error, Debug)]
pub enum CircuitBreakerError {
    #[error("Circuit breaker is open")]
    Open,
    #[error("Operation failed: {0}")]
    OperationFailed(String),
}

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum CircuitState {
    Closed,
    Open,
    HalfOpen,
}

#[derive(Debug, Clone)]
pub struct CircuitBreakerConfig {
    pub failure_threshold: u32,
    pub success_threshold: u32,
    pub timeout: Duration,
    pub half_open_max_calls: u32,
}

impl Default for CircuitBreakerConfig {
    fn default() -> Self {
        Self {
            failure_threshold: 5,
            success_threshold: 2,
            timeout: Duration::from_secs(60),
            half_open_max_calls: 3,
        }
    }
}

struct CircuitBreakerState {
    state: CircuitState,
    failure_count: u32,
    success_count: u32,
    last_failure_time: Option<Instant>,
    half_open_calls: u32,
}

pub struct CircuitBreaker {
    name: String,
    config: CircuitBreakerConfig,
    state: Arc<RwLock<CircuitBreakerState>>,
}

impl CircuitBreaker {
    pub fn new(name: String, config: CircuitBreakerConfig) -> Self {
        Self {
            name,
            config,
            state: Arc::new(RwLock::new(CircuitBreakerState {
                state: CircuitState::Closed,
                failure_count: 0,
                success_count: 0,
                last_failure_time: None,
                half_open_calls: 0,
            })),
        }
    }

    pub async fn call<F, T, E>(&self, f: F) -> Result<T, CircuitBreakerError>
    where
        F: FnOnce() -> futures::future::BoxFuture<'static, Result<T, E>>,
        E: std::error::Error,
    {
        // Check if we can proceed with the call
        let can_proceed = self.can_proceed().await?;
        
        if !can_proceed {
            return Err(CircuitBreakerError::Open);
        }

        // Execute the function
        match f().await {
            Ok(result) => {
                self.on_success().await;
                Ok(result)
            }
            Err(e) => {
                self.on_failure().await;
                Err(CircuitBreakerError::OperationFailed(e.to_string()))
            }
        }
    }

    async fn can_proceed(&self) -> Result<bool, CircuitBreakerError> {
        let mut state = self.state.write().await;
        
        match state.state {
            CircuitState::Closed => Ok(true),
            CircuitState::Open => {
                // Check if timeout has passed
                if let Some(last_failure) = state.last_failure_time {
                    if last_failure.elapsed() >= self.config.timeout {
                        info!("Circuit breaker '{}' transitioning to half-open", self.name);
                        state.state = CircuitState::HalfOpen;
                        state.half_open_calls = 0;
                        Ok(true)
                    } else {
                        Err(CircuitBreakerError::Open)
                    }
                } else {
                    Err(CircuitBreakerError::Open)
                }
            }
            CircuitState::HalfOpen => {
                if state.half_open_calls < self.config.half_open_max_calls {
                    state.half_open_calls += 1;
                    Ok(true)
                } else {
                    Err(CircuitBreakerError::Open)
                }
            }
        }
    }

    async fn on_success(&self) {
        let mut state = self.state.write().await;
        
        match state.state {
            CircuitState::Closed => {
                state.failure_count = 0;
            }
            CircuitState::HalfOpen => {
                state.success_count += 1;
                if state.success_count >= self.config.success_threshold {
                    info!("Circuit breaker '{}' closing after successful recovery", self.name);
                    state.state = CircuitState::Closed;
                    state.failure_count = 0;
                    state.success_count = 0;
                    state.half_open_calls = 0;
                }
            }
            CircuitState::Open => {
                // Shouldn't happen
            }
        }
    }

    async fn on_failure(&self) {
        let mut state = self.state.write().await;
        
        match state.state {
            CircuitState::Closed => {
                state.failure_count += 1;
                state.last_failure_time = Some(Instant::now());
                
                if state.failure_count >= self.config.failure_threshold {
                    warn!("Circuit breaker '{}' opening after {} failures", 
                          self.name, state.failure_count);
                    state.state = CircuitState::Open;
                }
            }
            CircuitState::HalfOpen => {
                warn!("Circuit breaker '{}' reopening after failure in half-open state", 
                      self.name);
                state.state = CircuitState::Open;
                state.failure_count = 0;
                state.success_count = 0;
                state.half_open_calls = 0;
                state.last_failure_time = Some(Instant::now());
            }
            CircuitState::Open => {
                // Already open
            }
        }
    }

    pub async fn get_state(&self) -> CircuitState {
        self.state.read().await.state
    }

    pub async fn reset(&self) {
        let mut state = self.state.write().await;
        info!("Circuit breaker '{}' manually reset", self.name);
        state.state = CircuitState::Closed;
        state.failure_count = 0;
        state.success_count = 0;
        state.last_failure_time = None;
        state.half_open_calls = 0;
    }
}

// Circuit breaker manager for managing multiple circuit breakers
pub struct CircuitBreakerManager {
    breakers: Arc<RwLock<std::collections::HashMap<String, Arc<CircuitBreaker>>>>,
}

impl CircuitBreakerManager {
    pub fn new() -> Self {
        Self {
            breakers: Arc::new(RwLock::new(std::collections::HashMap::new())),
        }
    }

    pub async fn get_or_create(
        &self,
        name: String,
        config: CircuitBreakerConfig,
    ) -> Arc<CircuitBreaker> {
        let mut breakers = self.breakers.write().await;
        
        if let Some(breaker) = breakers.get(&name) {
            breaker.clone()
        } else {
            let breaker = Arc::new(CircuitBreaker::new(name.clone(), config));
            breakers.insert(name, breaker.clone());
            breaker
        }
    }

    pub async fn get(&self, name: &str) -> Option<Arc<CircuitBreaker>> {
        self.breakers.read().await.get(name).cloned()
    }

    pub async fn reset_all(&self) {
        let breakers = self.breakers.read().await;
        for breaker in breakers.values() {
            breaker.reset().await;
        }
    }

    pub async fn get_stats(&self) -> Vec<(String, CircuitState)> {
        let breakers = self.breakers.read().await;
        let mut stats = Vec::new();
        
        for (name, breaker) in breakers.iter() {
            stats.push((name.clone(), breaker.get_state().await));
        }
        
        stats
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU32, Ordering};

    #[tokio::test]
    async fn test_circuit_breaker_opens_after_threshold() {
        let config = CircuitBreakerConfig {
            failure_threshold: 3,
            success_threshold: 2,
            timeout: Duration::from_millis(100),
            half_open_max_calls: 1,
        };
        
        let cb = CircuitBreaker::new("test".to_string(), config);
        
        // Fail 3 times
        for _ in 0..3 {
            let _ = cb.call(|| {
                Box::pin(async {
                    Err::<(), std::io::Error>(std::io::Error::new(
                        std::io::ErrorKind::Other,
                        "test error"
                    ))
                })
            }).await;
        }
        
        // Circuit should be open
        assert_eq!(cb.get_state().await, CircuitState::Open);
        
        // Next call should fail immediately
        let result = cb.call(|| {
            Box::pin(async {
                Ok::<_, std::io::Error>(())
            })
        }).await;
        
        assert!(matches!(result, Err(CircuitBreakerError::Open)));
    }

    #[tokio::test]
    async fn test_circuit_breaker_half_open_recovery() {
        let config = CircuitBreakerConfig {
            failure_threshold: 2,
            success_threshold: 2,
            timeout: Duration::from_millis(50),
            half_open_max_calls: 3,
        };
        
        let cb = CircuitBreaker::new("test".to_string(), config);
        
        // Open the circuit
        for _ in 0..2 {
            let _ = cb.call(|| {
                Box::pin(async {
                    Err::<(), std::io::Error>(std::io::Error::new(
                        std::io::ErrorKind::Other,
                        "test error"
                    ))
                })
            }).await;
        }
        
        assert_eq!(cb.get_state().await, CircuitState::Open);
        
        // Wait for timeout
        tokio::time::sleep(Duration::from_millis(60)).await;
        
        // Succeed twice to close the circuit
        for _ in 0..2 {
            let _ = cb.call(|| {
                Box::pin(async {
                    Ok::<_, std::io::Error>(())
                })
            }).await;
        }
        
        assert_eq!(cb.get_state().await, CircuitState::Closed);
    }
}