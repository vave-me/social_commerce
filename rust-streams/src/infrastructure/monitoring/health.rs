use axum::{
    extract::State,
    http::StatusCode,
    response::{IntoResponse, Json},
};
use serde::{Serialize, Deserialize};
use std::sync::Arc;
use tokio::sync::RwLock;
use chrono::{DateTime, Utc};
use sysinfo::{System, SystemExt, ProcessExt, CpuExt, DiskExt, NetworkExt};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct HealthStatus {
    pub status: ServiceStatus,
    pub version: String,
    pub uptime_seconds: u64,
    pub timestamp: DateTime<Utc>,
    pub checks: Vec<HealthCheck>,
    pub system_info: SystemInfo,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum ServiceStatus {
    Healthy,
    Degraded,
    Unhealthy,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct HealthCheck {
    pub name: String,
    pub status: CheckStatus,
    pub message: Option<String>,
    pub duration_ms: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum CheckStatus {
    Pass,
    Warn,
    Fail,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SystemInfo {
    pub cpu_usage_percent: f32,
    pub memory_used_mb: u64,
    pub memory_total_mb: u64,
    pub disk_used_gb: u64,
    pub disk_total_gb: u64,
    pub network_rx_mbps: f32,
    pub network_tx_mbps: f32,
    pub active_connections: usize,
    pub goroutines: usize, // In Rust, this would be active tasks
}

pub struct HealthChecker {
    start_time: DateTime<Utc>,
    checks: Arc<RwLock<Vec<Box<dyn HealthCheckFn>>>>,
    system: Arc<RwLock<System>>,
}

impl HealthChecker {
    pub fn new() -> Self {
        Self {
            start_time: Utc::now(),
            checks: Arc::new(RwLock::new(Vec::new())),
            system: Arc::new(RwLock::new(System::new_all())),
        }
    }

    pub async fn register_check<F>(&self, name: String, check_fn: F)
    where
        F: HealthCheckFn + 'static,
    {
        let mut checks = self.checks.write().await;
        checks.push(Box::new(NamedCheck { name, check_fn }));
    }

    pub async fn check_health(&self) -> HealthStatus {
        let mut system = self.system.write().await;
        system.refresh_all();

        let mut health_checks = Vec::new();
        let checks = self.checks.read().await;
        
        for check in checks.iter() {
            let start = std::time::Instant::now();
            let result = check.check().await;
            let duration_ms = start.elapsed().as_millis() as u64;
            
            health_checks.push(HealthCheck {
                name: check.name(),
                status: result.status,
                message: result.message,
                duration_ms,
            });
        }

        // Determine overall status
        let status = if health_checks.iter().any(|c| matches!(c.status, CheckStatus::Fail)) {
            ServiceStatus::Unhealthy
        } else if health_checks.iter().any(|c| matches!(c.status, CheckStatus::Warn)) {
            ServiceStatus::Degraded
        } else {
            ServiceStatus::Healthy
        };

        let uptime = Utc::now().signed_duration_since(self.start_time).num_seconds() as u64;

        HealthStatus {
            status,
            version: env!("CARGO_PKG_VERSION").to_string(),
            uptime_seconds: uptime,
            timestamp: Utc::now(),
            checks: health_checks,
            system_info: self.get_system_info(&system),
        }
    }

    fn get_system_info(&self, system: &System) -> SystemInfo {
        let cpu_usage = system.global_cpu_info().cpu_usage();
        let memory_used = system.used_memory() / 1024 / 1024;
        let memory_total = system.total_memory() / 1024 / 1024;
        
        let mut disk_used = 0;
        let mut disk_total = 0;
        for disk in system.disks() {
            disk_used += disk.total_space() - disk.available_space();
            disk_total += disk.total_space();
        }
        
        let mut network_rx = 0;
        let mut network_tx = 0;
        for (_name, network) in system.networks() {
            network_rx += network.received();
            network_tx += network.transmitted();
        }

        SystemInfo {
            cpu_usage_percent: cpu_usage,
            memory_used_mb: memory_used,
            memory_total_mb: memory_total,
            disk_used_gb: disk_used / 1024 / 1024 / 1024,
            disk_total_gb: disk_total / 1024 / 1024 / 1024,
            network_rx_mbps: (network_rx as f32) / 1024.0 / 1024.0 * 8.0,
            network_tx_mbps: (network_tx as f32) / 1024.0 / 1024.0 * 8.0,
            active_connections: 0, // Would need to track this separately
            goroutines: 0, // In Rust, we'd track tokio tasks
        }
    }

    pub async fn liveness_check(&self) -> LivenessStatus {
        LivenessStatus {
            alive: true,
            timestamp: Utc::now(),
        }
    }

    pub async fn readiness_check(&self) -> ReadinessStatus {
        let health = self.check_health().await;
        
        ReadinessStatus {
            ready: matches!(health.status, ServiceStatus::Healthy | ServiceStatus::Degraded),
            timestamp: Utc::now(),
            checks: health.checks.into_iter()
                .map(|c| ReadinessCheck {
                    name: c.name,
                    ready: matches!(c.status, CheckStatus::Pass | CheckStatus::Warn),
                })
                .collect(),
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LivenessStatus {
    pub alive: bool,
    pub timestamp: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReadinessStatus {
    pub ready: bool,
    pub timestamp: DateTime<Utc>,
    pub checks: Vec<ReadinessCheck>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReadinessCheck {
    pub name: String,
    pub ready: bool,
}

// Health check trait
#[async_trait::async_trait]
pub trait HealthCheckFn: Send + Sync {
    fn name(&self) -> String;
    async fn check(&self) -> CheckResult;
}

pub struct CheckResult {
    pub status: CheckStatus,
    pub message: Option<String>,
}

struct NamedCheck<F> {
    name: String,
    check_fn: F,
}

#[async_trait::async_trait]
impl<F> HealthCheckFn for NamedCheck<F>
where
    F: Fn() -> CheckResult + Send + Sync,
{
    fn name(&self) -> String {
        self.name.clone()
    }

    async fn check(&self) -> CheckResult {
        (self.check_fn)()
    }
}

// Default health checks
pub struct DatabaseHealthCheck {
    pool: Arc<sqlx::PgPool>,
}

impl DatabaseHealthCheck {
    pub fn new(pool: Arc<sqlx::PgPool>) -> Self {
        Self { pool }
    }
}

#[async_trait::async_trait]
impl HealthCheckFn for DatabaseHealthCheck {
    fn name(&self) -> String {
        "database".to_string()
    }

    async fn check(&self) -> CheckResult {
        match sqlx::query("SELECT 1").fetch_one(self.pool.as_ref()).await {
            Ok(_) => CheckResult {
                status: CheckStatus::Pass,
                message: None,
            },
            Err(e) => CheckResult {
                status: CheckStatus::Fail,
                message: Some(format!("Database connection failed: {}", e)),
            },
        }
    }
}

pub struct RedisHealthCheck {
    client: Arc<redis::Client>,
}

impl RedisHealthCheck {
    pub fn new(client: Arc<redis::Client>) -> Self {
        Self { client }
    }
}

#[async_trait::async_trait]
impl HealthCheckFn for RedisHealthCheck {
    fn name(&self) -> String {
        "redis".to_string()
    }

    async fn check(&self) -> CheckResult {
        match self.client.get_async_connection().await {
            Ok(mut conn) => {
                match redis::cmd("PING")
                    .query_async::<_, String>(&mut conn)
                    .await
                {
                    Ok(_) => CheckResult {
                        status: CheckStatus::Pass,
                        message: None,
                    },
                    Err(e) => CheckResult {
                        status: CheckStatus::Fail,
                        message: Some(format!("Redis ping failed: {}", e)),
                    },
                }
            }
            Err(e) => CheckResult {
                status: CheckStatus::Fail,
                message: Some(format!("Redis connection failed: {}", e)),
            },
        }
    }
}

pub struct NatsHealthCheck {
    client: Arc<async_nats::Client>,
}

impl NatsHealthCheck {
    pub fn new(client: Arc<async_nats::Client>) -> Self {
        Self { client }
    }
}

#[async_trait::async_trait]
impl HealthCheckFn for NatsHealthCheck {
    fn name(&self) -> String {
        "nats".to_string()
    }

    async fn check(&self) -> CheckResult {
        // Check if NATS connection is active
        if self.client.connection_state() == async_nats::connection::State::Connected {
            CheckResult {
                status: CheckStatus::Pass,
                message: None,
            }
        } else {
            CheckResult {
                status: CheckStatus::Fail,
                message: Some("NATS disconnected".to_string()),
            }
        }
    }
}

pub struct DiskSpaceHealthCheck {
    threshold_percent: f32,
}

impl DiskSpaceHealthCheck {
    pub fn new(threshold_percent: f32) -> Self {
        Self { threshold_percent }
    }
}

#[async_trait::async_trait]
impl HealthCheckFn for DiskSpaceHealthCheck {
    fn name(&self) -> String {
        "disk_space".to_string()
    }

    async fn check(&self) -> CheckResult {
        let mut system = System::new_all();
        system.refresh_disks_list();
        
        for disk in system.disks() {
            let used_percent = ((disk.total_space() - disk.available_space()) as f32 
                / disk.total_space() as f32) * 100.0;
            
            if used_percent > self.threshold_percent {
                return CheckResult {
                    status: CheckStatus::Warn,
                    message: Some(format!("Disk usage at {:.1}%", used_percent)),
                };
            }
        }
        
        CheckResult {
            status: CheckStatus::Pass,
            message: None,
        }
    }
}

// Axum handlers
pub async fn health_handler(
    State(checker): State<Arc<HealthChecker>>,
) -> impl IntoResponse {
    let health = checker.check_health().await;
    
    let status_code = match health.status {
        ServiceStatus::Healthy => StatusCode::OK,
        ServiceStatus::Degraded => StatusCode::OK,
        ServiceStatus::Unhealthy => StatusCode::SERVICE_UNAVAILABLE,
    };
    
    (status_code, Json(health))
}

pub async fn liveness_handler(
    State(checker): State<Arc<HealthChecker>>,
) -> impl IntoResponse {
    let liveness = checker.liveness_check().await;
    
    if liveness.alive {
        (StatusCode::OK, Json(liveness))
    } else {
        (StatusCode::SERVICE_UNAVAILABLE, Json(liveness))
    }
}

pub async fn readiness_handler(
    State(checker): State<Arc<HealthChecker>>,
) -> impl IntoResponse {
    let readiness = checker.readiness_check().await;
    
    if readiness.ready {
        (StatusCode::OK, Json(readiness))
    } else {
        (StatusCode::SERVICE_UNAVAILABLE, Json(readiness))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_health_checker() {
        let checker = HealthChecker::new();
        
        // Register a simple check
        checker.register_check(
            "test_check".to_string(),
            || CheckResult {
                status: CheckStatus::Pass,
                message: None,
            },
        ).await;
        
        let health = checker.check_health().await;
        assert!(matches!(health.status, ServiceStatus::Healthy));
        assert!(!health.checks.is_empty());
    }

    #[tokio::test]
    async fn test_liveness_check() {
        let checker = HealthChecker::new();
        let liveness = checker.liveness_check().await;
        assert!(liveness.alive);
    }

    #[tokio::test]
    async fn test_disk_space_check() {
        let check = DiskSpaceHealthCheck::new(90.0);
        let result = check.check().await;
        // Should pass unless disk is actually > 90% full
        assert!(matches!(result.status, CheckStatus::Pass | CheckStatus::Warn));
    }
}