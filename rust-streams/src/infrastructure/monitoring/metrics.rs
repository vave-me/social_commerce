use prometheus::{
    register_counter_vec, register_gauge_vec, register_histogram_vec,
    register_int_counter_vec, register_int_gauge_vec,
    CounterVec, GaugeVec, HistogramVec, IntCounterVec, IntGaugeVec,
    Encoder, TextEncoder, Registry,
};
use lazy_static::lazy_static;
use std::sync::Arc;
use std::time::Instant;
use axum::{
    extract::State,
    http::StatusCode,
    response::IntoResponse,
};

lazy_static! {
    // Stream metrics
    pub static ref STREAM_CREATED_TOTAL: IntCounterVec = register_int_counter_vec!(
        "stream_created_total",
        "Total number of streams created",
        &["stream_type", "user_id"]
    ).unwrap();

    pub static ref STREAM_ACTIVE_GAUGE: IntGaugeVec = register_int_gauge_vec!(
        "stream_active_count",
        "Number of active streams",
        &["stream_type", "status"]
    ).unwrap();

    pub static ref STREAM_DURATION_SECONDS: HistogramVec = register_histogram_vec!(
        "stream_duration_seconds",
        "Stream duration in seconds",
        &["stream_type"],
        vec![30.0, 60.0, 300.0, 600.0, 1800.0, 3600.0, 7200.0]
    ).unwrap();

    // Viewer metrics
    pub static ref VIEWER_COUNT_GAUGE: IntGaugeVec = register_int_gauge_vec!(
        "viewer_count",
        "Current number of viewers",
        &["stream_id"]
    ).unwrap();

    pub static ref VIEWER_TOTAL: IntCounterVec = register_int_counter_vec!(
        "viewer_total",
        "Total number of viewers",
        &["stream_id", "country", "device_type"]
    ).unwrap();

    pub static ref VIEWER_WATCH_TIME_SECONDS: HistogramVec = register_histogram_vec!(
        "viewer_watch_time_seconds",
        "Viewer watch time in seconds",
        &["stream_id"],
        vec![10.0, 30.0, 60.0, 300.0, 600.0, 1800.0, 3600.0]
    ).unwrap();

    // Quality metrics
    pub static ref QUALITY_SWITCHES_TOTAL: IntCounterVec = register_int_counter_vec!(
        "quality_switches_total",
        "Total number of quality switches",
        &["stream_id", "from_quality", "to_quality", "reason"]
    ).unwrap();

    pub static ref QUALITY_DISTRIBUTION_GAUGE: GaugeVec = register_gauge_vec!(
        "quality_distribution",
        "Distribution of viewers by quality",
        &["stream_id", "quality"]
    ).unwrap();

    pub static ref BITRATE_BYTES_PER_SECOND: GaugeVec = register_gauge_vec!(
        "bitrate_bytes_per_second",
        "Current bitrate in bytes per second",
        &["stream_id", "quality"]
    ).unwrap();

    // Transcoding metrics
    pub static ref TRANSCODING_JOBS_TOTAL: IntCounterVec = register_int_counter_vec!(
        "transcoding_jobs_total",
        "Total number of transcoding jobs",
        &["profile", "status"]
    ).unwrap();

    pub static ref TRANSCODING_DURATION_SECONDS: HistogramVec = register_histogram_vec!(
        "transcoding_duration_seconds",
        "Transcoding duration in seconds",
        &["profile", "codec"],
        vec![1.0, 5.0, 10.0, 30.0, 60.0, 300.0, 600.0]
    ).unwrap();

    pub static ref TRANSCODING_FPS_GAUGE: GaugeVec = register_gauge_vec!(
        "transcoding_fps",
        "Transcoding frames per second",
        &["job_id", "quality"]
    ).unwrap();

    // Segment metrics
    pub static ref SEGMENT_COUNT_GAUGE: IntGaugeVec = register_int_gauge_vec!(
        "segment_count",
        "Number of segments in storage",
        &["stream_id", "quality"]
    ).unwrap();

    pub static ref SEGMENT_SIZE_BYTES: HistogramVec = register_histogram_vec!(
        "segment_size_bytes",
        "Segment size in bytes",
        &["stream_id", "quality"],
        vec![100_000.0, 500_000.0, 1_000_000.0, 2_000_000.0, 5_000_000.0]
    ).unwrap();

    pub static ref SEGMENT_DURATION_SECONDS: HistogramVec = register_histogram_vec!(
        "segment_duration_seconds",
        "Segment duration in seconds",
        &["stream_id", "quality"],
        vec![1.0, 2.0, 4.0, 6.0, 8.0, 10.0]
    ).unwrap();

    // Buffer metrics
    pub static ref BUFFER_UNDERRUNS_TOTAL: IntCounterVec = register_int_counter_vec!(
        "buffer_underruns_total",
        "Total number of buffer underruns",
        &["stream_id", "viewer_id"]
    ).unwrap();

    pub static ref BUFFER_HEALTH_GAUGE: GaugeVec = register_gauge_vec!(
        "buffer_health",
        "Buffer health (0-1)",
        &["stream_id", "viewer_id"]
    ).unwrap();

    pub static ref STALL_DURATION_SECONDS: HistogramVec = register_histogram_vec!(
        "stall_duration_seconds",
        "Stall duration in seconds",
        &["stream_id"],
        vec![0.1, 0.5, 1.0, 2.0, 5.0, 10.0]
    ).unwrap();

    // API metrics
    pub static ref API_REQUEST_DURATION_SECONDS: HistogramVec = register_histogram_vec!(
        "api_request_duration_seconds",
        "API request duration in seconds",
        &["method", "endpoint", "status"],
        vec![0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0, 5.0]
    ).unwrap();

    pub static ref API_REQUEST_TOTAL: IntCounterVec = register_int_counter_vec!(
        "api_request_total",
        "Total number of API requests",
        &["method", "endpoint", "status"]
    ).unwrap();

    // System metrics
    pub static ref STORAGE_BYTES_USED: IntGaugeVec = register_int_gauge_vec!(
        "storage_bytes_used",
        "Storage space used in bytes",
        &["type"]
    ).unwrap();

    pub static ref CPU_USAGE_PERCENT: GaugeVec = register_gauge_vec!(
        "cpu_usage_percent",
        "CPU usage percentage",
        &["core"]
    ).unwrap();

    pub static ref MEMORY_USAGE_BYTES: IntGaugeVec = register_int_gauge_vec!(
        "memory_usage_bytes",
        "Memory usage in bytes",
        &["type"]
    ).unwrap();

    pub static ref NETWORK_BYTES_TOTAL: IntCounterVec = register_int_counter_vec!(
        "network_bytes_total",
        "Total network bytes transferred",
        &["direction", "interface"]
    ).unwrap();

    // Error metrics
    pub static ref ERROR_TOTAL: IntCounterVec = register_int_counter_vec!(
        "error_total",
        "Total number of errors",
        &["type", "severity", "component"]
    ).unwrap();

    // CDN metrics
    pub static ref CDN_REQUESTS_TOTAL: IntCounterVec = register_int_counter_vec!(
        "cdn_requests_total",
        "Total CDN requests",
        &["cdn_provider", "cache_status"]
    ).unwrap();

    pub static ref CDN_BANDWIDTH_BYTES: IntCounterVec = register_int_counter_vec!(
        "cdn_bandwidth_bytes",
        "CDN bandwidth usage in bytes",
        &["cdn_provider", "region"]
    ).unwrap();

    pub static ref CDN_CACHE_HIT_RATIO: GaugeVec = register_gauge_vec!(
        "cdn_cache_hit_ratio",
        "CDN cache hit ratio",
        &["cdn_provider"]
    ).unwrap();
}

pub struct MetricsCollector {
    registry: Arc<Registry>,
}

impl MetricsCollector {
    pub fn new() -> Self {
        let registry = Registry::new();
        
        // Register all metrics with the registry
        // In production, you'd register each metric individually
        
        Self {
            registry: Arc::new(registry),
        }
    }

    pub fn record_stream_created(stream_type: &str, user_id: &str) {
        STREAM_CREATED_TOTAL
            .with_label_values(&[stream_type, user_id])
            .inc();
    }

    pub fn update_active_streams(stream_type: &str, status: &str, count: i64) {
        STREAM_ACTIVE_GAUGE
            .with_label_values(&[stream_type, status])
            .set(count);
    }

    pub fn record_stream_duration(stream_type: &str, duration_seconds: f64) {
        STREAM_DURATION_SECONDS
            .with_label_values(&[stream_type])
            .observe(duration_seconds);
    }

    pub fn update_viewer_count(stream_id: &str, count: i64) {
        VIEWER_COUNT_GAUGE
            .with_label_values(&[stream_id])
            .set(count);
    }

    pub fn record_viewer_joined(stream_id: &str, country: &str, device_type: &str) {
        VIEWER_TOTAL
            .with_label_values(&[stream_id, country, device_type])
            .inc();
    }

    pub fn record_quality_switch(
        stream_id: &str,
        from_quality: &str,
        to_quality: &str,
        reason: &str,
    ) {
        QUALITY_SWITCHES_TOTAL
            .with_label_values(&[stream_id, from_quality, to_quality, reason])
            .inc();
    }

    pub fn update_quality_distribution(stream_id: &str, quality: &str, count: f64) {
        QUALITY_DISTRIBUTION_GAUGE
            .with_label_values(&[stream_id, quality])
            .set(count);
    }

    pub fn record_api_request(
        method: &str,
        endpoint: &str,
        status: u16,
        duration_seconds: f64,
    ) {
        let status_str = status.to_string();
        
        API_REQUEST_TOTAL
            .with_label_values(&[method, endpoint, &status_str])
            .inc();
        
        API_REQUEST_DURATION_SECONDS
            .with_label_values(&[method, endpoint, &status_str])
            .observe(duration_seconds);
    }

    pub fn record_error(error_type: &str, severity: &str, component: &str) {
        ERROR_TOTAL
            .with_label_values(&[error_type, severity, component])
            .inc();
    }

    pub fn update_storage_usage(storage_type: &str, bytes: i64) {
        STORAGE_BYTES_USED
            .with_label_values(&[storage_type])
            .set(bytes);
    }

    pub fn record_buffer_underrun(stream_id: &str, viewer_id: &str) {
        BUFFER_UNDERRUNS_TOTAL
            .with_label_values(&[stream_id, viewer_id])
            .inc();
    }

    pub fn update_buffer_health(stream_id: &str, viewer_id: &str, health: f64) {
        BUFFER_HEALTH_GAUGE
            .with_label_values(&[stream_id, viewer_id])
            .set(health);
    }

    pub fn record_transcoding_job(profile: &str, status: &str) {
        TRANSCODING_JOBS_TOTAL
            .with_label_values(&[profile, status])
            .inc();
    }

    pub fn update_transcoding_fps(job_id: &str, quality: &str, fps: f64) {
        TRANSCODING_FPS_GAUGE
            .with_label_values(&[job_id, quality])
            .set(fps);
    }

    pub fn record_cdn_request(provider: &str, cache_status: &str) {
        CDN_REQUESTS_TOTAL
            .with_label_values(&[provider, cache_status])
            .inc();
    }

    pub fn update_cdn_cache_hit_ratio(provider: &str, ratio: f64) {
        CDN_CACHE_HIT_RATIO
            .with_label_values(&[provider])
            .set(ratio);
    }

    pub async fn export_metrics(&self) -> String {
        let encoder = TextEncoder::new();
        let metric_families = self.registry.gather();
        
        let mut buffer = Vec::new();
        encoder.encode(&metric_families, &mut buffer).unwrap();
        
        String::from_utf8(buffer).unwrap()
    }
}

// Axum handler for Prometheus metrics endpoint
pub async fn metrics_handler(
    State(collector): State<Arc<MetricsCollector>>,
) -> impl IntoResponse {
    let metrics = collector.export_metrics().await;
    
    (
        StatusCode::OK,
        [("content-type", "text/plain; version=0.0.4")],
        metrics,
    )
}

// Request timing middleware
pub struct RequestTimer {
    start: Instant,
    method: String,
    path: String,
}

impl RequestTimer {
    pub fn new(method: &str, path: &str) -> Self {
        Self {
            start: Instant::now(),
            method: method.to_string(),
            path: path.to_string(),
        }
    }

    pub fn record(self, status: u16) {
        let duration = self.start.elapsed().as_secs_f64();
        
        API_REQUEST_DURATION_SECONDS
            .with_label_values(&[&self.method, &self.path, &status.to_string()])
            .observe(duration);
        
        API_REQUEST_TOTAL
            .with_label_values(&[&self.method, &self.path, &status.to_string()])
            .inc();
    }
}

// Custom metrics for streaming-specific events
pub struct StreamingMetrics;

impl StreamingMetrics {
    pub fn record_segment_created(stream_id: &str, quality: &str, size_bytes: f64, duration_seconds: f64) {
        SEGMENT_SIZE_BYTES
            .with_label_values(&[stream_id, quality])
            .observe(size_bytes);
        
        SEGMENT_DURATION_SECONDS
            .with_label_values(&[stream_id, quality])
            .observe(duration_seconds);
    }

    pub fn update_segment_count(stream_id: &str, quality: &str, count: i64) {
        SEGMENT_COUNT_GAUGE
            .with_label_values(&[stream_id, quality])
            .set(count);
    }

    pub fn record_stall(stream_id: &str, duration_seconds: f64) {
        STALL_DURATION_SECONDS
            .with_label_values(&[stream_id])
            .observe(duration_seconds);
    }

    pub fn update_bitrate(stream_id: &str, quality: &str, bytes_per_second: f64) {
        BITRATE_BYTES_PER_SECOND
            .with_label_values(&[stream_id, quality])
            .set(bytes_per_second);
    }

    pub fn record_viewer_watch_time(stream_id: &str, seconds: f64) {
        VIEWER_WATCH_TIME_SECONDS
            .with_label_values(&[stream_id])
            .observe(seconds);
    }

    pub fn record_cdn_bandwidth(provider: &str, region: &str, bytes: i64) {
        CDN_BANDWIDTH_BYTES
            .with_label_values(&[provider, region])
            .inc_by(bytes as u64);
    }

    pub fn record_network_traffic(direction: &str, interface: &str, bytes: i64) {
        NETWORK_BYTES_TOTAL
            .with_label_values(&[direction, interface])
            .inc_by(bytes as u64);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_metrics_recording() {
        MetricsCollector::record_stream_created("live", "user123");
        MetricsCollector::update_viewer_count("stream456", 100);
        MetricsCollector::record_quality_switch("stream456", "720p", "1080p", "bandwidth_increase");
        
        StreamingMetrics::record_segment_created("stream456", "1080p", 1_000_000.0, 6.0);
        StreamingMetrics::update_bitrate("stream456", "1080p", 4_300_000.0);
    }

    #[tokio::test]
    async fn test_metrics_export() {
        let collector = MetricsCollector::new();
        
        MetricsCollector::record_stream_created("vod", "user789");
        
        let metrics_text = collector.export_metrics().await;
        assert!(!metrics_text.is_empty());
    }
}