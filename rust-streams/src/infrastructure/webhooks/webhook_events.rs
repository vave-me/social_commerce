use serde::{Serialize, Deserialize};
use chrono::{DateTime, Utc};
use uuid::Uuid;
use crate::domain::value_objects::{StreamType, StreamStatus, VideoQuality, Resolution};

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(tag = "event_type")]
pub enum WebhookEvent {
    #[serde(rename = "stream.created")]
    StreamCreated(StreamCreatedEvent),
    
    #[serde(rename = "stream.started")]
    StreamStarted(StreamStartedEvent),
    
    #[serde(rename = "stream.stopped")]
    StreamStopped(StreamStoppedEvent),
    
    #[serde(rename = "stream.archived")]
    StreamArchived(StreamArchivedEvent),
    
    #[serde(rename = "viewer.joined")]
    ViewerJoined(ViewerJoinedEvent),
    
    #[serde(rename = "viewer.left")]
    ViewerLeft(ViewerLeftEvent),
    
    #[serde(rename = "recording.started")]
    RecordingStarted(RecordingStartedEvent),
    
    #[serde(rename = "recording.completed")]
    RecordingCompleted(RecordingCompletedEvent),
    
    #[serde(rename = "transcoding.started")]
    TranscodingStarted(TranscodingStartedEvent),
    
    #[serde(rename = "transcoding.completed")]
    TranscodingCompleted(TranscodingCompletedEvent),
    
    #[serde(rename = "transcoding.failed")]
    TranscodingFailed(TranscodingFailedEvent),
    
    #[serde(rename = "quality.changed")]
    QualityChanged(QualityChangedEvent),
    
    #[serde(rename = "error.occurred")]
    ErrorOccurred(ErrorOccurredEvent),
    
    #[serde(rename = "alert.triggered")]
    AlertTriggered(AlertTriggeredEvent),
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WebhookPayload {
    pub webhook_id: String,
    pub timestamp: DateTime<Utc>,
    pub event: WebhookEvent,
    pub metadata: WebhookMetadata,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WebhookMetadata {
    pub delivery_attempt: u32,
    pub signature: String,
    pub idempotency_key: String,
    pub api_version: String,
}

// Event definitions
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamCreatedEvent {
    pub stream_id: String,
    pub user_id: String,
    pub title: String,
    pub stream_type: StreamType,
    pub status: StreamStatus,
    pub created_at: DateTime<Utc>,
    pub stream_key: String,
    pub ingest_url: String,
    pub playback_urls: PlaybackUrls,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamStartedEvent {
    pub stream_id: String,
    pub user_id: String,
    pub started_at: DateTime<Utc>,
    pub source_resolution: Resolution,
    pub source_bitrate_kbps: u32,
    pub available_qualities: Vec<VideoQuality>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamStoppedEvent {
    pub stream_id: String,
    pub user_id: String,
    pub stopped_at: DateTime<Utc>,
    pub duration_seconds: u64,
    pub peak_viewers: usize,
    pub total_viewers: usize,
    pub total_bandwidth_gb: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamArchivedEvent {
    pub stream_id: String,
    pub user_id: String,
    pub archived_at: DateTime<Utc>,
    pub archive_url: Option<String>,
    pub archive_size_bytes: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerJoinedEvent {
    pub stream_id: String,
    pub viewer_id: String,
    pub session_id: String,
    pub joined_at: DateTime<Utc>,
    pub ip_address: String,
    pub country: Option<String>,
    pub device_type: String,
    pub current_viewer_count: usize,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerLeftEvent {
    pub stream_id: String,
    pub viewer_id: String,
    pub session_id: String,
    pub left_at: DateTime<Utc>,
    pub watch_duration_seconds: u64,
    pub average_quality: VideoQuality,
    pub quality_switches: u32,
    pub buffer_events: u32,
    pub bytes_consumed: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RecordingStartedEvent {
    pub stream_id: String,
    pub recording_id: String,
    pub started_at: DateTime<Utc>,
    pub format: String,
    pub quality: VideoQuality,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct RecordingCompletedEvent {
    pub stream_id: String,
    pub recording_id: String,
    pub completed_at: DateTime<Utc>,
    pub duration_seconds: u64,
    pub file_size_bytes: u64,
    pub file_url: String,
    pub format: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TranscodingStartedEvent {
    pub job_id: String,
    pub stream_id: String,
    pub started_at: DateTime<Utc>,
    pub profile: String,
    pub source_resolution: Resolution,
    pub target_qualities: Vec<VideoQuality>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TranscodingCompletedEvent {
    pub job_id: String,
    pub stream_id: String,
    pub completed_at: DateTime<Utc>,
    pub duration_seconds: u64,
    pub output_files: Vec<OutputFile>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TranscodingFailedEvent {
    pub job_id: String,
    pub stream_id: String,
    pub failed_at: DateTime<Utc>,
    pub error_code: String,
    pub error_message: String,
    pub retry_count: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QualityChangedEvent {
    pub stream_id: String,
    pub viewer_id: String,
    pub session_id: String,
    pub changed_at: DateTime<Utc>,
    pub from_quality: VideoQuality,
    pub to_quality: VideoQuality,
    pub reason: String,
    pub bandwidth_bps: u32,
    pub buffer_health: f32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ErrorOccurredEvent {
    pub stream_id: Option<String>,
    pub error_id: String,
    pub occurred_at: DateTime<Utc>,
    pub error_type: String,
    pub error_code: String,
    pub error_message: String,
    pub severity: ErrorSeverity,
    pub component: String,
    pub stack_trace: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AlertTriggeredEvent {
    pub alert_id: String,
    pub triggered_at: DateTime<Utc>,
    pub alert_type: AlertType,
    pub severity: AlertSeverity,
    pub message: String,
    pub affected_streams: Vec<String>,
    pub metrics: Vec<MetricSnapshot>,
}

// Supporting types
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PlaybackUrls {
    pub hls: String,
    pub dash: String,
    pub webrtc: Option<String>,
    pub low_latency_hls: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OutputFile {
    pub quality: VideoQuality,
    pub file_url: String,
    pub file_size_bytes: u64,
    pub duration_seconds: u64,
    pub bitrate_kbps: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum ErrorSeverity {
    Critical,
    High,
    Medium,
    Low,
    Info,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum AlertType {
    HighCpuUsage,
    HighMemoryUsage,
    DiskSpaceLow,
    StreamFailure,
    TranscodingBacklog,
    NetworkCongestion,
    DatabaseConnectionLost,
    ServiceUnavailable,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum AlertSeverity {
    Critical,
    Warning,
    Info,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MetricSnapshot {
    pub metric_name: String,
    pub value: f64,
    pub threshold: f64,
    pub unit: String,
}

// Event builders
impl WebhookEvent {
    pub fn stream_created(
        stream_id: String,
        user_id: String,
        title: String,
        stream_type: StreamType,
        stream_key: String,
        ingest_url: String,
        playback_urls: PlaybackUrls,
    ) -> Self {
        WebhookEvent::StreamCreated(StreamCreatedEvent {
            stream_id,
            user_id,
            title,
            stream_type,
            status: StreamStatus::Created,
            created_at: Utc::now(),
            stream_key,
            ingest_url,
            playback_urls,
        })
    }

    pub fn stream_started(
        stream_id: String,
        user_id: String,
        source_resolution: Resolution,
        source_bitrate_kbps: u32,
        available_qualities: Vec<VideoQuality>,
    ) -> Self {
        WebhookEvent::StreamStarted(StreamStartedEvent {
            stream_id,
            user_id,
            started_at: Utc::now(),
            source_resolution,
            source_bitrate_kbps,
            available_qualities,
        })
    }

    pub fn viewer_joined(
        stream_id: String,
        viewer_id: String,
        session_id: String,
        ip_address: String,
        country: Option<String>,
        device_type: String,
        current_viewer_count: usize,
    ) -> Self {
        WebhookEvent::ViewerJoined(ViewerJoinedEvent {
            stream_id,
            viewer_id,
            session_id,
            joined_at: Utc::now(),
            ip_address,
            country,
            device_type,
            current_viewer_count,
        })
    }

    pub fn error_occurred(
        error_type: String,
        error_code: String,
        error_message: String,
        severity: ErrorSeverity,
        component: String,
    ) -> Self {
        WebhookEvent::ErrorOccurred(ErrorOccurredEvent {
            stream_id: None,
            error_id: Uuid::new_v4().to_string(),
            occurred_at: Utc::now(),
            error_type,
            error_code,
            error_message,
            severity,
            component,
            stack_trace: None,
        })
    }
}

impl WebhookPayload {
    pub fn new(event: WebhookEvent, api_version: String) -> Self {
        Self {
            webhook_id: Uuid::new_v4().to_string(),
            timestamp: Utc::now(),
            event,
            metadata: WebhookMetadata {
                delivery_attempt: 1,
                signature: String::new(), // Will be set by sender
                idempotency_key: Uuid::new_v4().to_string(),
                api_version,
            },
        }
    }

    pub fn with_signature(mut self, signature: String) -> Self {
        self.metadata.signature = signature;
        self
    }

    pub fn increment_attempt(mut self) -> Self {
        self.metadata.delivery_attempt += 1;
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_webhook_event_serialization() {
        let event = WebhookEvent::stream_created(
            "stream123".to_string(),
            "user456".to_string(),
            "Test Stream".to_string(),
            StreamType::Live,
            "stream-key-789".to_string(),
            "rtmp://ingest.example.com/live".to_string(),
            PlaybackUrls {
                hls: "https://cdn.example.com/hls/stream123.m3u8".to_string(),
                dash: "https://cdn.example.com/dash/stream123.mpd".to_string(),
                webrtc: Some("wss://webrtc.example.com/stream123".to_string()),
                low_latency_hls: Some("https://cdn.example.com/ll-hls/stream123.m3u8".to_string()),
            },
        );

        let json = serde_json::to_string_pretty(&event).unwrap();
        assert!(json.contains("stream.created"));
        assert!(json.contains("stream123"));
    }

    #[test]
    fn test_webhook_payload_creation() {
        let event = WebhookEvent::viewer_joined(
            "stream123".to_string(),
            "viewer789".to_string(),
            "session456".to_string(),
            "192.168.1.1".to_string(),
            Some("US".to_string()),
            "Desktop".to_string(),
            42,
        );

        let payload = WebhookPayload::new(event, "v1".to_string());
        assert_eq!(payload.metadata.delivery_attempt, 1);
        assert_eq!(payload.metadata.api_version, "v1");
        assert!(!payload.webhook_id.is_empty());
    }
}