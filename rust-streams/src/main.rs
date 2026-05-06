use anyhow::Result;
use std::net::SocketAddr;
use std::sync::Arc;
use tokio::signal;
use tonic::transport::Server;
use tracing::{info, error};
use tracing_subscriber::{layer::SubscriberExt, util::SubscriberInitExt};

use streams_service::{
    application::{StreamApplicationService, LiveStreamApplicationService},
    infrastructure::{
        postgres::{
            PostgresConnection,
            PostgresStreamRepository,
            PostgresLiveStreamRepository,
            PostgresEventStore,
            AggregateRepository,
        },
        grpc::StreamsGrpcServer,
        config::Config,
    },
    domain::{Stream, LiveStream},
};

#[tokio::main]
async fn main() -> Result<()> {
    // Initialize tracing
    init_tracing();

    info!("Starting Streams Service");

    // Load configuration
    let config = Config::from_env()?;

    // Initialize database connection
    let db_connection = PostgresConnection::new(&config.database_url).await?;
    
    // Run migrations
    info!("Running database migrations");
    db_connection.migrate().await?;
    
    // Health check
    db_connection.health_check().await?;
    info!("Database connection established");

    // Initialize repositories
    let pool = db_connection.pool().clone();
    
    // Event store
    let event_store = Arc::new(PostgresEventStore::new(pool.clone()));
    
    // Read model repositories
    let stream_repo = Arc::new(PostgresStreamRepository::new(pool.clone()));
    let live_stream_repo = Arc::new(PostgresLiveStreamRepository::new(pool.clone()));
    
    // Aggregate repositories
    let stream_aggregate_repo = Arc::new(AggregateRepository::<Stream>::new(
        event_store.clone() as Arc<dyn EventStore<Event = _>>,
        config.snapshot_frequency,
    ));
    
    let live_stream_aggregate_repo = Arc::new(AggregateRepository::<LiveStream>::new(
        event_store.clone() as Arc<dyn EventStore<Event = _>>,
        config.snapshot_frequency,
    ));
    
    // Initialize application services
    let stream_app_service = Arc::new(StreamApplicationService::new(
        stream_aggregate_repo,
        stream_repo,
    ));
    
    let live_stream_app_service = Arc::new(LiveStreamApplicationService::new(
        live_stream_aggregate_repo,
        live_stream_repo,
    ));
    
    // Initialize gRPC server
    let grpc_server = StreamsGrpcServer::new(
        stream_app_service,
        live_stream_app_service,
    );
    
    let grpc_service = grpc_server.into_service();
    
    // Start servers
    let grpc_addr: SocketAddr = format!("{}:{}", config.grpc_host, config.grpc_port).parse()?;
    let http_addr: SocketAddr = format!("{}:{}", config.http_host, config.http_port).parse()?;
    
    info!("Starting gRPC server on {}", grpc_addr);
    info!("Starting HTTP server on {}", http_addr);
    
    // Spawn gRPC server
    let grpc_handle = tokio::spawn(async move {
        Server::builder()
            .add_service(grpc_service)
            .serve_with_shutdown(grpc_addr, shutdown_signal())
            .await
            .map_err(|e| error!("gRPC server error: {}", e))
    });
    
    // Spawn HTTP health check server
    let http_handle = tokio::spawn(async move {
        start_http_server(http_addr).await
    });
    
    // Spawn background tasks
    let _background_handle = tokio::spawn(async move {
        start_background_tasks(config.clone()).await
    });
    
    // Wait for servers
    let _ = tokio::try_join!(grpc_handle, http_handle)?;
    
    info!("Streams Service shutdown complete");
    Ok(())
}

fn init_tracing() {
    tracing_subscriber::registry()
        .with(
            tracing_subscriber::EnvFilter::try_from_default_env()
                .unwrap_or_else(|_| "streams_service=debug,tower_http=debug".into()),
        )
        .with(tracing_subscriber::fmt::layer())
        .init();
}

async fn shutdown_signal() {
    use std::sync::atomic::{AtomicBool, Ordering};
    use std::sync::Arc;
    
    static SHUTDOWN_INITIATED: AtomicBool = AtomicBool::new(false);
    
    let ctrl_c = async {
        signal::ctrl_c()
            .await
            .expect("failed to install Ctrl+C handler");
    };

    #[cfg(unix)]
    let terminate = async {
        signal::unix::signal(signal::unix::SignalKind::terminate())
            .expect("failed to install signal handler")
            .recv()
            .await;
    };

    #[cfg(not(unix))]
    let terminate = std::future::pending::<()>();

    tokio::select! {
        _ = ctrl_c => {
            info!("Received CTRL+C signal, initiating graceful shutdown...");
        },
        _ = terminate => {
            info!("Received terminate signal, initiating graceful shutdown...");
        },
    }

    info!("Shutdown signal received");
}

async fn start_http_server(addr: SocketAddr) -> Result<()> {
    use axum::{
        routing::{get, post},
        Router,
        Json,
        response::IntoResponse,
        http::StatusCode,
    };
    use serde_json::json;
    
    let app = Router::new()
        .route("/health", get(health_check))
        .route("/ready", get(readiness_check))
        .route("/metrics", get(metrics_handler));
    
    let listener = tokio::net::TcpListener::bind(addr).await?;
    axum::serve(listener, app)
        .with_graceful_shutdown(shutdown_signal())
        .await?;
    
    Ok(())
}

async fn health_check() -> impl axum::response::IntoResponse {
    use serde_json::json;
    use chrono::Utc;
    
    let uptime = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap()
        .as_secs();
    
    (
        axum::http::StatusCode::OK,
        axum::Json(json!({
            "status": "healthy",
            "service": "streams-service",
            "version": env!("CARGO_PKG_VERSION"),
            "timestamp": Utc::now(),
            "uptime_seconds": uptime,
        }))
    )
}

async fn readiness_check() -> impl axum::response::IntoResponse {
    use serde_json::json;
    use sqlx::PgPool;
    
    let mut checks = serde_json::Map::new();
    let mut all_ready = true;
    
    // Check database connection
    if let Ok(database_url) = std::env::var("DATABASE_URL") {
        match PgPool::connect(&database_url).await {
            Ok(pool) => {
                match sqlx::query("SELECT 1").fetch_one(&pool).await {
                    Ok(_) => {
                        checks.insert("database".to_string(), json!("ok"));
                    }
                    Err(e) => {
                        checks.insert("database".to_string(), json!(format!("error: {}", e)));
                        all_ready = false;
                    }
                }
            }
            Err(e) => {
                checks.insert("database".to_string(), json!(format!("connection failed: {}", e)));
                all_ready = false;
            }
        }
    } else {
        checks.insert("database".to_string(), json!("DATABASE_URL not set"));
        all_ready = false;
    }
    
    // Check NATS connection
    if let Ok(nats_url) = std::env::var("NATS_URL") {
        match async_nats::connect(&nats_url).await {
            Ok(client) => {
                if client.connection_state() == async_nats::connection::State::Connected {
                    checks.insert("nats".to_string(), json!("ok"));
                } else {
                    checks.insert("nats".to_string(), json!("disconnected"));
                    all_ready = false;
                }
            }
            Err(e) => {
                checks.insert("nats".to_string(), json!(format!("error: {}", e)));
                all_ready = false;
            }
        }
    } else {
        checks.insert("nats".to_string(), json!("NATS_URL not set"));
    }
    
    // Check Redis connection
    if let Ok(redis_url) = std::env::var("REDIS_URL") {
        match redis::Client::open(redis_url) {
            Ok(client) => {
                match client.get_connection() {
                    Ok(mut conn) => {
                        let pong: Result<String, _> = redis::cmd("PING").query(&mut conn);
                        if pong.is_ok() {
                            checks.insert("redis".to_string(), json!("ok"));
                        } else {
                            checks.insert("redis".to_string(), json!("ping failed"));
                            all_ready = false;
                        }
                    }
                    Err(e) => {
                        checks.insert("redis".to_string(), json!(format!("connection failed: {}", e)));
                        all_ready = false;
                    }
                }
            }
            Err(e) => {
                checks.insert("redis".to_string(), json!(format!("client error: {}", e)));
                all_ready = false;
            }
        }
    } else {
        checks.insert("redis".to_string(), json!("REDIS_URL not set"));
    }
    
    // Check disk space
    let disk_usage = std::fs::metadata("/")
        .map(|_| {
            // Simple check - in production use sysinfo crate
            "ok"
        })
        .unwrap_or("error");
    checks.insert("disk".to_string(), json!(disk_usage));
    
    let status_code = if all_ready {
        axum::http::StatusCode::OK
    } else {
        axum::http::StatusCode::SERVICE_UNAVAILABLE
    };
    
    (
        status_code,
        axum::Json(json!({
            "status": if all_ready { "ready" } else { "not_ready" },
            "checks": checks,
        }))
    )
}

async fn metrics_handler() -> impl axum::response::IntoResponse {
    use crate::infrastructure::monitoring::MetricsCollector;
    
    let collector = MetricsCollector::new();
    let metrics = collector.export_metrics().await;
    
    (
        axum::http::StatusCode::OK,
        [(axum::http::header::CONTENT_TYPE, "text/plain; version=0.0.4")],
        metrics,
    )
}

async fn start_background_tasks(config: Config) {
    use tokio::time::{interval, Duration};
    
    info!("Starting background tasks");
    
    // Outbox processor
    let mut outbox_interval = interval(Duration::from_secs(config.outbox_interval_seconds));
    let outbox_handle = tokio::spawn(async move {
        loop {
            outbox_interval.tick().await;
            if let Err(e) = process_outbox().await {
                error!("Outbox processing error: {}", e);
            }
        }
    });
    
    // Access expiration checker
    let mut expiry_interval = interval(Duration::from_secs(config.access_expiry_check_interval));
    let expiry_handle = tokio::spawn(async move {
        loop {
            expiry_interval.tick().await;
            if let Err(e) = expire_access().await {
                error!("Access expiration error: {}", e);
            }
        }
    });
    
    // Analytics updater
    let mut analytics_interval = interval(Duration::from_secs(config.analytics_update_interval));
    let analytics_handle = tokio::spawn(async move {
        loop {
            analytics_interval.tick().await;
            if let Err(e) = update_analytics().await {
                error!("Analytics update error: {}", e);
            }
        }
    });
    
    // Wait for all background tasks
    let _ = tokio::try_join!(outbox_handle, expiry_handle, analytics_handle);
}

async fn process_outbox() -> Result<()> {
    use sqlx::PgPool;
    use async_nats::Client;
    
    let database_url = std::env::var("DATABASE_URL")?;
    let pool = PgPool::connect(&database_url).await?;
    let nats_url = std::env::var("NATS_URL").unwrap_or_else(|_| "nats://localhost:4222".to_string());
    let nats = async_nats::connect(&nats_url).await?;
    
    // Process unprocessed outbox events
    let unprocessed = sqlx::query!(
        r#"
        SELECT id, aggregate_id, event_type, event_data, metadata
        FROM outbox
        WHERE processed = false
        ORDER BY created_at ASC
        LIMIT 100
        "#
    )
    .fetch_all(&pool)
    .await?;
    
    for event in unprocessed {
        // Publish to NATS
        let subject = format!("streams.events.{}", event.event_type);
        let payload = serde_json::json!({
            "aggregate_id": event.aggregate_id,
            "event_type": event.event_type,
            "event_data": event.event_data,
            "metadata": event.metadata,
        });
        
        if let Err(e) = nats.publish(subject, serde_json::to_vec(&payload)?).await {
            error!("Failed to publish event {}: {}", event.id, e);
            continue;
        }
        
        // Mark as processed
        sqlx::query!(
            "UPDATE outbox SET processed = true, processed_at = NOW() WHERE id = $1",
            event.id
        )
        .execute(&pool)
        .await?;
        
        debug!("Processed outbox event {}", event.id);
    }
    
    // Clean up old processed events (older than 7 days)
    sqlx::query!(
        r#"
        DELETE FROM outbox 
        WHERE processed = true 
        AND processed_at < NOW() - INTERVAL '7 days'
        "#
    )
    .execute(&pool)
    .await?;
    
    Ok(())
}

async fn expire_access() -> Result<()> {
    use sqlx::PgPool;
    use chrono::Utc;
    
    let database_url = std::env::var("DATABASE_URL")?;
    let pool = PgPool::connect(&database_url).await?;
    
    // Find expired user access
    let expired = sqlx::query!(
        r#"
        SELECT stream_id, user_id
        FROM user_access
        WHERE expires_at < $1 AND revoked = false
        "#,
        Utc::now()
    )
    .fetch_all(&pool)
    .await?;
    
    for access in expired {
        // Revoke expired access
        sqlx::query!(
            r#"
            UPDATE user_access
            SET revoked = true, revoked_at = $1
            WHERE stream_id = $2 AND user_id = $3
            "#,
            Utc::now(),
            access.stream_id,
            access.user_id
        )
        .execute(&pool)
        .await?;
        
        info!("Revoked expired access for user {} to stream {}", 
              access.user_id, access.stream_id);
    }
    
    // Clean up archived streams older than 30 days
    let cleanup_date = Utc::now() - chrono::Duration::days(30);
    let archived_count = sqlx::query!(
        r#"
        UPDATE streams
        SET deleted = true, deleted_at = $1
        WHERE status = 'archived' 
        AND archived_at < $2
        AND deleted = false
        "#,
        Utc::now(),
        cleanup_date
    )
    .execute(&pool)
    .await?
    .rows_affected();
    
    if archived_count > 0 {
        info!("Marked {} archived streams for deletion", archived_count);
    }
    
    Ok(())
}

async fn update_analytics() -> Result<()> {
    use sqlx::PgPool;
    use chrono::{Utc, Duration};
    
    let database_url = std::env::var("DATABASE_URL")?;
    let pool = PgPool::connect(&database_url).await?;
    
    // Calculate stream analytics for the last hour
    let one_hour_ago = Utc::now() - Duration::hours(1);
    
    // Update viewer statistics
    let stats = sqlx::query!(
        r#"
        SELECT 
            stream_id,
            COUNT(DISTINCT viewer_id) as unique_viewers,
            COUNT(*) as total_views,
            AVG(watch_duration_seconds) as avg_watch_time,
            MAX(concurrent_viewers) as peak_viewers
        FROM viewer_sessions
        WHERE started_at >= $1
        GROUP BY stream_id
        "#,
        one_hour_ago
    )
    .fetch_all(&pool)
    .await?;
    
    for stat in stats {
        // Update or insert analytics
        sqlx::query!(
            r#"
            INSERT INTO stream_analytics (
                stream_id, period_start, unique_viewers, total_views,
                avg_watch_time_seconds, peak_viewers, created_at
            ) VALUES ($1, $2, $3, $4, $5, $6, $7)
            ON CONFLICT (stream_id, period_start) DO UPDATE
            SET unique_viewers = EXCLUDED.unique_viewers,
                total_views = EXCLUDED.total_views,
                avg_watch_time_seconds = EXCLUDED.avg_watch_time_seconds,
                peak_viewers = EXCLUDED.peak_viewers
            "#,
            stat.stream_id,
            one_hour_ago,
            stat.unique_viewers,
            stat.total_views,
            stat.avg_watch_time,
            stat.peak_viewers,
            Utc::now()
        )
        .execute(&pool)
        .await?;
    }
    
    // Calculate quality distribution
    let quality_stats = sqlx::query!(
        r#"
        SELECT 
            stream_id,
            quality,
            COUNT(*) as count
        FROM quality_changes
        WHERE changed_at >= $1
        GROUP BY stream_id, quality
        "#,
        one_hour_ago
    )
    .fetch_all(&pool)
    .await?;
    
    for stat in quality_stats {
        sqlx::query!(
            r#"
            INSERT INTO quality_analytics (
                stream_id, quality, count, period_start, created_at
            ) VALUES ($1, $2, $3, $4, $5)
            ON CONFLICT (stream_id, quality, period_start) DO UPDATE
            SET count = EXCLUDED.count
            "#,
            stat.stream_id,
            stat.quality,
            stat.count,
            one_hour_ago,
            Utc::now()
        )
        .execute(&pool)
        .await?;
    }
    
    // Clean up old analytics (older than 90 days)
    let cleanup_date = Utc::now() - Duration::days(90);
    sqlx::query!(
        "DELETE FROM stream_analytics WHERE period_start < $1",
        cleanup_date
    )
    .execute(&pool)
    .await?;
    
    sqlx::query!(
        "DELETE FROM quality_analytics WHERE period_start < $1",
        cleanup_date
    )
    .execute(&pool)
    .await?;
    
    debug!("Analytics updated successfully");
    Ok(())
}