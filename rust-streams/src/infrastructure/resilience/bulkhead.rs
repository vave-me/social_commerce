use std::sync::Arc;
use tokio::sync::{Semaphore, SemaphorePermit};
use thiserror::Error;
use tracing::{info, warn};
use std::time::Duration;

#[derive(Error, Debug)]
pub enum BulkheadError {
    #[error("Bulkhead at capacity for: {0}")]
    AtCapacity(String),
    #[error("Failed to acquire bulkhead permit: {0}")]
    AcquireError(String),
    #[error("Bulkhead timeout for: {0}")]
    Timeout(String),
}

#[derive(Debug, Clone)]
pub struct BulkheadConfig {
    pub max_concurrent_calls: usize,
    pub max_wait_duration: Duration,
}

impl Default for BulkheadConfig {
    fn default() -> Self {
        Self {
            max_concurrent_calls: 10,
            max_wait_duration: Duration::from_secs(1),
        }
    }
}

pub struct Bulkhead {
    name: String,
    semaphore: Arc<Semaphore>,
    config: BulkheadConfig,
}

impl Bulkhead {
    pub fn new(name: String, config: BulkheadConfig) -> Self {
        Self {
            name,
            semaphore: Arc::new(Semaphore::new(config.max_concurrent_calls)),
            config,
        }
    }

    pub async fn execute<F, T>(&self, f: F) -> Result<T, BulkheadError>
    where
        F: std::future::Future<Output = T>,
    {
        // Try to acquire permit with timeout
        let permit = match tokio::time::timeout(
            self.config.max_wait_duration,
            self.semaphore.clone().acquire_owned(),
        )
        .await
        {
            Ok(Ok(permit)) => permit,
            Ok(Err(e)) => {
                warn!("Failed to acquire bulkhead permit for '{}': {}", self.name, e);
                return Err(BulkheadError::AcquireError(self.name.clone()));
            }
            Err(_) => {
                warn!("Bulkhead timeout for '{}'", self.name);
                return Err(BulkheadError::Timeout(self.name.clone()));
            }
        };

        // Execute the function while holding the permit
        let result = f.await;
        
        // Permit is automatically released when dropped
        drop(permit);
        
        Ok(result)
    }

    pub async fn try_execute<F, T>(&self, f: F) -> Result<T, BulkheadError>
    where
        F: std::future::Future<Output = T>,
    {
        // Try to acquire permit without waiting
        let permit = match self.semaphore.clone().try_acquire_owned() {
            Ok(permit) => permit,
            Err(_) => {
                warn!("Bulkhead at capacity for '{}'", self.name);
                return Err(BulkheadError::AtCapacity(self.name.clone()));
            }
        };

        // Execute the function
        let result = f.await;
        
        // Permit is automatically released when dropped
        drop(permit);
        
        Ok(result)
    }

    pub fn available_capacity(&self) -> usize {
        self.semaphore.available_permits()
    }

    pub fn is_at_capacity(&self) -> bool {
        self.semaphore.available_permits() == 0
    }
}

// Thread pool bulkhead for CPU-intensive operations
pub struct ThreadPoolBulkhead {
    name: String,
    pool: Arc<tokio::runtime::Runtime>,
    semaphore: Arc<Semaphore>,
    config: BulkheadConfig,
}

impl ThreadPoolBulkhead {
    pub fn new(name: String, config: BulkheadConfig) -> Self {
        let pool = Arc::new(
            tokio::runtime::Builder::new_multi_thread()
                .worker_threads(config.max_concurrent_calls)
                .thread_name(format!("{}-worker", name))
                .enable_all()
                .build()
                .expect("Failed to create thread pool"),
        );

        Self {
            name,
            pool,
            semaphore: Arc::new(Semaphore::new(config.max_concurrent_calls)),
            config,
        }
    }

    pub async fn execute<F, T>(&self, f: F) -> Result<T, BulkheadError>
    where
        F: FnOnce() -> T + Send + 'static,
        T: Send + 'static,
    {
        // Acquire permit
        let permit = match tokio::time::timeout(
            self.config.max_wait_duration,
            self.semaphore.clone().acquire_owned(),
        )
        .await
        {
            Ok(Ok(permit)) => permit,
            Ok(Err(e)) => {
                warn!("Failed to acquire thread pool permit for '{}': {}", self.name, e);
                return Err(BulkheadError::AcquireError(self.name.clone()));
            }
            Err(_) => {
                warn!("Thread pool timeout for '{}'", self.name);
                return Err(BulkheadError::Timeout(self.name.clone()));
            }
        };

        // Execute on dedicated thread pool
        let pool = self.pool.clone();
        let handle = pool.spawn_blocking(f);
        
        let result = handle.await.map_err(|e| {
            warn!("Thread pool execution failed for '{}': {}", self.name, e);
            BulkheadError::AcquireError(format!("Execution failed: {}", e))
        })?;
        
        drop(permit);
        Ok(result)
    }
}

// Bulkhead manager for managing multiple bulkheads
pub struct BulkheadManager {
    bulkheads: Arc<tokio::sync::RwLock<std::collections::HashMap<String, Arc<Bulkhead>>>>,
}

impl BulkheadManager {
    pub fn new() -> Self {
        Self {
            bulkheads: Arc::new(tokio::sync::RwLock::new(std::collections::HashMap::new())),
        }
    }

    pub async fn get_or_create(
        &self,
        name: String,
        config: BulkheadConfig,
    ) -> Arc<Bulkhead> {
        let mut bulkheads = self.bulkheads.write().await;
        
        if let Some(bulkhead) = bulkheads.get(&name) {
            bulkhead.clone()
        } else {
            let bulkhead = Arc::new(Bulkhead::new(name.clone(), config));
            bulkheads.insert(name, bulkhead.clone());
            bulkhead
        }
    }

    pub async fn get(&self, name: &str) -> Option<Arc<Bulkhead>> {
        self.bulkheads.read().await.get(name).cloned()
    }

    pub async fn get_stats(&self) -> Vec<(String, usize, usize)> {
        let bulkheads = self.bulkheads.read().await;
        let mut stats = Vec::new();
        
        for (name, bulkhead) in bulkheads.iter() {
            let available = bulkhead.available_capacity();
            let total = bulkhead.config.max_concurrent_calls;
            stats.push((name.clone(), available, total));
        }
        
        stats
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU32, Ordering};

    #[tokio::test]
    async fn test_bulkhead_limits_concurrent_calls() {
        let config = BulkheadConfig {
            max_concurrent_calls: 2,
            max_wait_duration: Duration::from_millis(100),
        };
        
        let bulkhead = Arc::new(Bulkhead::new("test".to_string(), config));
        let counter = Arc::new(AtomicU32::new(0));
        
        let mut handles = Vec::new();
        
        // Spawn 5 tasks
        for _ in 0..5 {
            let bulkhead = bulkhead.clone();
            let counter = counter.clone();
            
            let handle = tokio::spawn(async move {
                bulkhead.execute(async {
                    counter.fetch_add(1, Ordering::SeqCst);
                    tokio::time::sleep(Duration::from_millis(50)).await;
                    counter.fetch_sub(1, Ordering::SeqCst);
                }).await
            });
            
            handles.push(handle);
        }
        
        // Wait a bit to let tasks start
        tokio::time::sleep(Duration::from_millis(10)).await;
        
        // At most 2 should be running concurrently
        let concurrent = counter.load(Ordering::SeqCst);
        assert!(concurrent <= 2, "Too many concurrent executions: {}", concurrent);
        
        // Wait for all to complete
        for handle in handles {
            let _ = handle.await;
        }
    }

    #[tokio::test]
    async fn test_bulkhead_try_execute_fails_when_full() {
        let config = BulkheadConfig {
            max_concurrent_calls: 1,
            max_wait_duration: Duration::from_millis(100),
        };
        
        let bulkhead = Bulkhead::new("test".to_string(), config);
        
        // First call should succeed
        let handle = tokio::spawn({
            let bulkhead = bulkhead.clone();
            async move {
                bulkhead.execute(async {
                    tokio::time::sleep(Duration::from_millis(100)).await;
                }).await
            }
        });
        
        // Give first call time to acquire permit
        tokio::time::sleep(Duration::from_millis(10)).await;
        
        // Second call should fail immediately
        let result = bulkhead.try_execute(async {
            42
        }).await;
        
        assert!(matches!(result, Err(BulkheadError::AtCapacity(_))));
        
        let _ = handle.await;
    }
}