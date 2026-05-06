use streams_service::{
    domain::{stream::Stream, value_objects::*},
    application::{commands::*, queries::*},
    infrastructure::{
        postgres::{StreamRepository, LiveStreamRepository, CatalogRepository},
        nats::NatsPublisher,
        event_store::EventStoreClient,
        cache::{CacheManager, MemoryCache, CacheConfig},
        monitoring::{MetricsCollector, HealthChecker},
        streaming::{
            SegmentManager, QualityManager, ViewerTracker,
            TranscodingProfile, Transcoder,
        },
        webhooks::{WebhookManager, WebhookEvent},
    },
};

use sqlx::PgPool;
use std::sync::Arc;
use tokio;
use uuid::Uuid;
use chrono::Utc;

#[tokio::test]
async fn test_stream_lifecycle() {
    // Setup
    let pool = setup_test_db().await;
    let event_store = setup_event_store().await;
    let nats = setup_nats().await;
    
    let stream_repo = Arc::new(StreamRepository::new(pool.clone()));
    let event_publisher = Arc::new(NatsPublisher::new(nats.clone()).await.unwrap());
    
    // Create stream
    let stream_id = Uuid::new_v4();
    let user_id = Uuid::new_v4();
    
    let create_cmd = CreateStreamCommand {
        stream_id,
        user_id,
        title: "Test Stream".to_string(),
        description: Some("Test Description".to_string()),
        stream_type: StreamType::Live,
        category: Some("Gaming".to_string()),
        tags: vec!["test".to_string()],
        thumbnail_url: None,
        is_private: false,
        chat_enabled: true,
        donation_enabled: false,
        max_viewers: Some(1000),
        scheduled_start: None,
        metadata: Default::default(),
    };
    
    let handler = CreateStreamHandler::new(stream_repo.clone(), event_publisher.clone());
    let result = handler.handle(create_cmd).await;
    
    assert!(result.is_ok());
    
    // Publish stream
    let publish_cmd = PublishStreamCommand {
        stream_id,
        stream_key: "test-key-123".to_string(),
        rtmp_url: "rtmp://localhost/live".to_string(),
        resolution: Resolution { width: 1920, height: 1080 },
        bitrate_kbps: 4000,
        framerate: 30.0,
        codec: "h264".to_string(),
    };
    
    let publish_handler = PublishStreamHandler::new(stream_repo.clone(), event_publisher.clone());
    let publish_result = publish_handler.handle(publish_cmd).await;
    
    assert!(publish_result.is_ok());
    
    // Query stream
    let query_handler = GetStreamHandler::new(stream_repo.clone());
    let stream = query_handler.handle(GetStreamQuery { stream_id }).await.unwrap();
    
    assert_eq!(stream.title, "Test Stream");
    assert_eq!(stream.status, StreamStatus::Live);
    
    // Archive stream
    let archive_cmd = ArchiveStreamCommand { stream_id };
    let archive_handler = ArchiveStreamHandler::new(stream_repo.clone(), event_publisher.clone());
    let archive_result = archive_handler.handle(archive_cmd).await;
    
    assert!(archive_result.is_ok());
    
    // Verify archived
    let archived_stream = query_handler.handle(GetStreamQuery { stream_id }).await.unwrap();
    assert_eq!(archived_stream.status, StreamStatus::Archived);
    
    // Cleanup
    cleanup_test_db(pool).await;
}

#[tokio::test]
async fn test_viewer_tracking() {
    let viewer_tracker = Arc::new(ViewerTracker::new());
    
    let stream_id = "test-stream-1";
    let viewer_id = "viewer-1";
    let session_id = "session-1";
    
    // Add viewer
    viewer_tracker.add_viewer(
        stream_id,
        session_id,
        Some(viewer_id),
        "192.168.1.1",
        "Mozilla/5.0",
    ).await.unwrap();
    
    // Get stats
    let stats = viewer_tracker.get_stream_stats(stream_id).await;
    assert_eq!(stats.current_viewers, 1);
    
    // Track quality change
    viewer_tracker.track_quality_change(
        session_id,
        VideoQuality::Q480p,
        VideoQuality::Q720p,
        QualityChangeReason::BandwidthIncrease,
    ).await.unwrap();
    
    // Track buffer event
    viewer_tracker.track_buffer_event(
        session_id,
        BufferEventType::Stall,
        100,
        500,
    ).await.unwrap();
    
    // Remove viewer
    viewer_tracker.remove_viewer(stream_id, session_id).await.unwrap();
    
    let final_stats = viewer_tracker.get_stream_stats(stream_id).await;
    assert_eq!(final_stats.current_viewers, 0);
    assert_eq!(final_stats.total_viewers, 1);
}

#[tokio::test]
async fn test_segment_management() {
    let temp_dir = tempfile::tempdir().unwrap();
    let config = SegmentConfig {
        storage_path: temp_dir.path().to_path_buf(),
        max_segments_per_stream: 10,
        ..Default::default()
    };
    
    let segment_manager = Arc::new(SegmentManager::new(config));
    
    let stream_id = "test-stream";
    let quality = VideoQuality::Q720p;
    
    // Add segments
    for i in 0..5 {
        let data = bytes::Bytes::from(vec![0u8; 1000]);
        let segment_id = segment_manager.add_segment(
            stream_id,
            quality,
            i,
            data,
            6.0,
            false,
        ).await.unwrap();
        
        assert!(!segment_id.is_empty());
    }
    
    // Get segments
    let segments = segment_manager.get_segments(stream_id, quality).await.unwrap();
    assert_eq!(segments.len(), 5);
    
    // Get specific segment
    let segment_data = segment_manager.get_segment(
        stream_id,
        quality,
        "segment-2.ts",
    ).await.unwrap();
    
    assert_eq!(segment_data.len(), 1000);
    
    // Test storage stats
    let (total_bytes, segment_count, _) = segment_manager.get_storage_stats().await;
    assert!(total_bytes > 0);
    assert_eq!(segment_count, 5);
    
    // Cleanup
    segment_manager.delete_stream_segments(stream_id).await.unwrap();
}

#[tokio::test]
async fn test_quality_management() {
    let config = QualityConfig::default();
    let quality_manager = Arc::new(QualityManager::new(config));
    
    let stream_id = "test-stream";
    let source_resolution = Resolution { width: 1920, height: 1080 };
    
    // Initialize stream
    let profiles = quality_manager.initialize_stream(
        stream_id,
        source_resolution,
        4000,
    ).await.unwrap();
    
    assert!(!profiles.is_empty());
    assert!(profiles.iter().any(|p| p.quality == VideoQuality::Q1080p));
    assert!(profiles.iter().any(|p| p.quality == VideoQuality::Q720p));
    
    // Select quality for viewer
    let quality = quality_manager.select_quality_for_viewer(
        stream_id,
        "viewer-1",
        Some(5_000_000), // 5 Mbps
        Some(2.0), // Good buffer
    ).await.unwrap();
    
    assert!(matches!(quality, VideoQuality::Q720p | VideoQuality::Q1080p));
    
    // Get analytics
    let analytics = quality_manager.get_stream_analytics(stream_id).await.unwrap();
    assert_eq!(analytics.viewer_count, 1);
}

#[tokio::test]
async fn test_caching() {
    let memory_cache = Arc::new(MemoryCache::new(10)); // 10MB
    let cache_manager = Arc::new(CacheManager::new(
        memory_cache,
        CacheConfig::default(),
    ));
    
    // Test get_or_set
    let value = cache_manager.get_or_set(
        "test_key",
        Some(std::time::Duration::from_secs(60)),
        || async { Ok("test_value".to_string()) },
    ).await.unwrap();
    
    assert_eq!(value, "test_value");
    
    // Should get from cache
    let cached_value: String = cache_manager.get("test_key").await.unwrap();
    assert_eq!(cached_value, "test_value");
    
    // Test stats
    let stats = cache_manager.get_stats().await;
    assert_eq!(stats.hits, 1);
    assert_eq!(stats.sets, 1);
    
    // Test delete
    cache_manager.delete("test_key").await.unwrap();
    assert!(cache_manager.get::<String>("test_key").await.is_err());
}

#[tokio::test]
async fn test_webhook_delivery() {
    use wiremock::{MockServer, Mock, ResponseTemplate};
    use wiremock::matchers::{method, path, header};
    
    // Setup mock server
    let mock_server = MockServer::start().await;
    
    Mock::given(method("POST"))
        .and(path("/webhook"))
        .and(header("Content-Type", "application/json"))
        .respond_with(ResponseTemplate::new(200))
        .mount(&mock_server)
        .await;
    
    // Create webhook sender
    let sender = WebhookSender::new();
    
    // Create test event
    let event = WebhookEvent::stream_created(
        "stream-123".to_string(),
        "user-456".to_string(),
        "Test Stream".to_string(),
        StreamType::Live,
        "stream-key".to_string(),
        "rtmp://ingest.example.com".to_string(),
        PlaybackUrls {
            hls: "https://cdn.example.com/hls".to_string(),
            dash: "https://cdn.example.com/dash".to_string(),
            webrtc: None,
            low_latency_hls: None,
        },
    );
    
    let payload = WebhookPayload::new(event, "v1".to_string());
    
    // Send webhook
    let result = sender.send_webhook(
        &format!("{}/webhook", mock_server.uri()),
        "test-secret",
        payload,
        &Default::default(),
    ).await;
    
    assert!(matches!(result, DeliveryResult::Success { .. }));
}

#[tokio::test]
async fn test_resilience_circuit_breaker() {
    use streams_service::infrastructure::resilience::{CircuitBreaker, CircuitBreakerConfig};
    
    let config = CircuitBreakerConfig {
        failure_threshold: 2,
        success_threshold: 2,
        timeout_duration: std::time::Duration::from_secs(1),
        half_open_max_calls: 1,
    };
    
    let circuit_breaker = CircuitBreaker::new("test".to_string(), config);
    
    // Successful calls
    for _ in 0..3 {
        let result = circuit_breaker.call(|| {
            Box::pin(async { Ok::<_, String>(42) })
        }).await;
        assert!(result.is_ok());
    }
    
    // Failing calls
    for _ in 0..2 {
        let result = circuit_breaker.call(|| {
            Box::pin(async { Err::<i32, _>("error".to_string()) })
        }).await;
        assert!(result.is_err());
    }
    
    // Circuit should be open
    let result = circuit_breaker.call(|| {
        Box::pin(async { Ok::<_, String>(42) })
    }).await;
    assert!(result.is_err()); // Should fail immediately
    
    // Wait for timeout
    tokio::time::sleep(std::time::Duration::from_secs(2)).await;
    
    // Circuit should be half-open, allowing one call
    let result = circuit_breaker.call(|| {
        Box::pin(async { Ok::<_, String>(42) })
    }).await;
    assert!(result.is_ok());
}

#[tokio::test]
async fn test_metrics_collection() {
    use streams_service::infrastructure::monitoring::StreamingMetrics;
    
    // Record various metrics
    MetricsCollector::record_stream_created("live", "user123");
    MetricsCollector::update_viewer_count("stream456", 100);
    MetricsCollector::record_quality_switch("stream456", "720p", "1080p", "bandwidth_increase");
    
    StreamingMetrics::record_segment_created("stream456", "1080p", 1_000_000.0, 6.0);
    StreamingMetrics::update_bitrate("stream456", "1080p", 4_300_000.0);
    StreamingMetrics::record_viewer_watch_time("stream456", 300.0);
    
    // Export metrics
    let collector = MetricsCollector::new();
    let metrics_text = collector.export_metrics().await;
    
    assert!(!metrics_text.is_empty());
    // In production, you'd parse and verify specific metrics
}

#[tokio::test]
async fn test_health_checks() {
    let health_checker = Arc::new(HealthChecker::new());
    
    // Register a simple health check
    health_checker.register_check(
        "database".to_string(),
        || CheckResult {
            status: CheckStatus::Pass,
            message: None,
        },
    ).await;
    
    // Check health
    let health = health_checker.check_health().await;
    assert!(matches!(health.status, ServiceStatus::Healthy));
    
    // Check liveness
    let liveness = health_checker.liveness_check().await;
    assert!(liveness.alive);
    
    // Check readiness
    let readiness = health_checker.readiness_check().await;
    assert!(readiness.ready);
}

// Helper functions
async fn setup_test_db() -> Arc<PgPool> {
    let database_url = std::env::var("TEST_DATABASE_URL")
        .unwrap_or_else(|_| "postgres://postgres:password@localhost:5432/streams_test".to_string());
    
    let pool = PgPool::connect(&database_url).await.unwrap();
    
    // Run migrations
    sqlx::migrate!("./migrations")
        .run(&pool)
        .await
        .unwrap();
    
    Arc::new(pool)
}

async fn cleanup_test_db(pool: Arc<PgPool>) {
    // Clean up test data
    sqlx::query("TRUNCATE TABLE streams CASCADE")
        .execute(pool.as_ref())
        .await
        .unwrap();
}

async fn setup_event_store() -> Arc<EventStoreClient> {
    let settings = "esdb://localhost:2113?tls=false"
        .parse()
        .unwrap();
    
    Arc::new(EventStoreClient::new(settings).unwrap())
}

async fn setup_nats() -> Arc<async_nats::Client> {
    let client = async_nats::connect("nats://localhost:4222")
        .await
        .unwrap();
    
    Arc::new(client)
}

use streams_service::infrastructure::{
    streaming::{SegmentConfig, QualityConfig, BufferEventType, QualityChangeReason},
    webhooks::{WebhookSender, WebhookPayload, PlaybackUrls, DeliveryResult},
    monitoring::{CheckResult, CheckStatus, ServiceStatus},
};