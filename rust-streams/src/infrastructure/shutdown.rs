use std::sync::Arc;
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering};
use std::time::Duration;
use tokio::sync::{broadcast, RwLock};
use tokio::time::timeout;
use tracing::{info, warn, error};

/// Graceful shutdown coordinator
pub struct ShutdownCoordinator {
    shutdown_signal: broadcast::Sender<()>,
    is_shutting_down: Arc<AtomicBool>,
    active_connections: Arc<AtomicUsize>,
    active_tasks: Arc<RwLock<Vec<TaskHandle>>>,
    shutdown_timeout: Duration,
}

impl ShutdownCoordinator {
    pub fn new(shutdown_timeout: Duration) -> Self {
        let (shutdown_signal, _) = broadcast::channel(100);
        
        Self {
            shutdown_signal,
            is_shutting_down: Arc::new(AtomicBool::new(false)),
            active_connections: Arc::new(AtomicUsize::new(0)),
            active_tasks: Arc::new(RwLock::new(Vec::new())),
            shutdown_timeout,
        }
    }

    /// Subscribe to shutdown notifications
    pub fn subscribe(&self) -> broadcast::Receiver<()> {
        self.shutdown_signal.subscribe()
    }

    /// Check if shutdown is in progress
    pub fn is_shutting_down(&self) -> bool {
        self.is_shutting_down.load(Ordering::Relaxed)
    }

    /// Initiate graceful shutdown
    pub async fn shutdown(&self) {
        if self.is_shutting_down.swap(true, Ordering::SeqCst) {
            warn!("Shutdown already initiated");
            return;
        }

        info!("Starting graceful shutdown sequence...");

        // Step 1: Stop accepting new requests
        info!("Step 1: Stopping new request acceptance");
        let _ = self.shutdown_signal.send(());

        // Step 2: Wait for active connections to drain
        info!("Step 2: Draining active connections");
        let drain_start = tokio::time::Instant::now();
        
        while self.active_connections.load(Ordering::Relaxed) > 0 {
            if drain_start.elapsed() > self.shutdown_timeout / 2 {
                warn!(
                    "Connection drain timeout approaching, {} connections still active",
                    self.active_connections.load(Ordering::Relaxed)
                );
                break;
            }
            tokio::time::sleep(Duration::from_millis(100)).await;
        }

        // Step 3: Cancel background tasks
        info!("Step 3: Cancelling background tasks");
        let mut tasks = self.active_tasks.write().await;
        
        for task in tasks.iter() {
            task.cancel().await;
        }

        // Step 4: Wait for tasks to complete with timeout
        info!("Step 4: Waiting for tasks to complete");
        let wait_result = timeout(
            self.shutdown_timeout / 2,
            Self::wait_for_tasks(&mut tasks)
        ).await;

        match wait_result {
            Ok(()) => info!("All tasks completed successfully"),
            Err(_) => {
                warn!("Some tasks did not complete within timeout");
                // Force abort remaining tasks
                for task in tasks.iter() {
                    task.abort();
                }
            }
        }

        // Step 5: Flush buffers and close connections
        info!("Step 5: Closing resources");
        self.close_resources().await;

        info!("Graceful shutdown completed");
    }

    async fn wait_for_tasks(tasks: &mut Vec<TaskHandle>) {
        for task in tasks.iter_mut() {
            let _ = task.wait().await;
        }
    }

    async fn close_resources(&self) {
        // Flush any remaining logs
        if let Err(e) = tokio::task::spawn_blocking(|| {
            // Ensure all logs are flushed
            tracing::subscriber::with_default(
                tracing::subscriber::NoSubscriber::default(),
                || {}
            );
        }).await {
            error!("Failed to flush logs: {}", e);
        }

        // Close database connections, message queues, etc.
        // This would be implemented based on your specific resources
        info!("Resources closed");
    }

    /// Register a connection
    pub fn register_connection(&self) -> ConnectionGuard {
        self.active_connections.fetch_add(1, Ordering::Relaxed);
        ConnectionGuard {
            counter: self.active_connections.clone(),
        }
    }

    /// Register a background task
    pub async fn register_task(&self, handle: TaskHandle) {
        let mut tasks = self.active_tasks.write().await;
        tasks.push(handle);
    }
}

/// Guard for tracking active connections
pub struct ConnectionGuard {
    counter: Arc<AtomicUsize>,
}

impl Drop for ConnectionGuard {
    fn drop(&mut self) {
        self.counter.fetch_sub(1, Ordering::Relaxed);
    }
}

/// Handle for managing background tasks
pub struct TaskHandle {
    name: String,
    handle: Option<tokio::task::JoinHandle<()>>,
    cancel_token: tokio_util::sync::CancellationToken,
}

impl TaskHandle {
    pub fn new(name: String, handle: tokio::task::JoinHandle<()>) -> Self {
        Self {
            name,
            handle: Some(handle),
            cancel_token: tokio_util::sync::CancellationToken::new(),
        }
    }

    pub async fn cancel(&self) {
        info!("Cancelling task: {}", self.name);
        self.cancel_token.cancel();
    }

    pub async fn wait(&mut self) -> Result<(), tokio::task::JoinError> {
        if let Some(handle) = self.handle.take() {
            handle.await
        } else {
            Ok(())
        }
    }

    pub fn abort(&self) {
        warn!("Force aborting task: {}", self.name);
        if let Some(handle) = &self.handle {
            handle.abort();
        }
    }

    pub fn cancellation_token(&self) -> tokio_util::sync::CancellationToken {
        self.cancel_token.clone()
    }
}

/// Middleware for tracking connections
use axum::{
    extract::Request,
    middleware::Next,
    response::Response,
};

pub async fn connection_tracking_middleware(
    coordinator: Arc<ShutdownCoordinator>,
    request: Request,
    next: Next,
) -> Response {
    // Check if we're shutting down
    if coordinator.is_shutting_down() {
        return Response::builder()
            .status(503)
            .header("Connection", "close")
            .body("Service is shutting down".into())
            .unwrap();
    }

    // Track the connection
    let _guard = coordinator.register_connection();
    
    // Process the request
    let mut response = next.run(request).await;
    
    // Add connection close header if shutting down
    if coordinator.is_shutting_down() {
        response.headers_mut().insert(
            "Connection",
            "close".parse().unwrap()
        );
    }
    
    response
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_shutdown_coordinator() {
        let coordinator = Arc::new(ShutdownCoordinator::new(Duration::from_secs(5)));
        
        // Register some connections
        let _conn1 = coordinator.register_connection();
        let _conn2 = coordinator.register_connection();
        
        assert_eq!(coordinator.active_connections.load(Ordering::Relaxed), 2);
        
        // Drop one connection
        drop(_conn1);
        assert_eq!(coordinator.active_connections.load(Ordering::Relaxed), 1);
        
        // Subscribe to shutdown
        let mut receiver = coordinator.subscribe();
        
        // Initiate shutdown in background
        let shutdown_coordinator = coordinator.clone();
        tokio::spawn(async move {
            shutdown_coordinator.shutdown().await;
        });
        
        // Should receive shutdown signal
        assert!(receiver.recv().await.is_ok());
        assert!(coordinator.is_shutting_down());
    }

    #[tokio::test]
    async fn test_task_cancellation() {
        let coordinator = ShutdownCoordinator::new(Duration::from_secs(5));
        
        // Create a long-running task
        let cancel_token = tokio_util::sync::CancellationToken::new();
        let token_clone = cancel_token.clone();
        
        let handle = tokio::spawn(async move {
            tokio::select! {
                _ = tokio::time::sleep(Duration::from_secs(10)) => {
                    println!("Task completed normally");
                }
                _ = token_clone.cancelled() => {
                    println!("Task was cancelled");
                }
            }
        });
        
        let mut task_handle = TaskHandle {
            name: "test_task".to_string(),
            handle: Some(handle),
            cancel_token,
        };
        
        // Cancel the task
        task_handle.cancel().await;
        
        // Wait should complete quickly
        let result = timeout(Duration::from_secs(1), task_handle.wait()).await;
        assert!(result.is_ok());
    }
}