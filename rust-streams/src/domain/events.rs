use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use super::value_objects::*;

pub trait DomainEvent: Clone + Serialize + for<'de> Deserialize<'de> + Send + Sync {
    fn event_type(&self) -> &'static str;
    fn event_version(&self) -> &'static str;
    fn aggregate_id(&self) -> Uuid;
    fn occurred_at(&self) -> DateTime<Utc>;
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum StreamEvent {
    StreamCreated {
        stream_id: Uuid,
        title: String,
        stream_type: StreamType,
        created_at: DateTime<Utc>,
    },
    StreamInitialized {
        stream_id: Uuid,
        description: String,
        stream_url: StreamUrl,
        duration_seconds: u64,
        content_rating: ContentRating,
    },
    StreamPublished {
        stream_id: Uuid,
        published_at: DateTime<Utc>,
    },
    StreamArchived {
        stream_id: Uuid,
        archived_at: DateTime<Utc>,
    },
    PricingSet {
        stream_id: Uuid,
        pricing: StreamPricing,
    },
    UserAccessGranted {
        stream_id: Uuid,
        user_id: String,
        access_type: AccessType,
        expires_at: Option<DateTime<Utc>>,
    },
    UserAccessRevoked {
        stream_id: Uuid,
        user_id: String,
    },
    WatchProgressUpdated {
        stream_id: Uuid,
        user_id: String,
        watched_seconds: u64,
        percentage: f32,
        completed: bool,
    },
    SubtitleAdded {
        stream_id: Uuid,
        subtitle: Subtitle,
    },
    AudioTrackAdded {
        stream_id: Uuid,
        audio_track: AudioTrack,
    },
    QualitiesSet {
        stream_id: Uuid,
        qualities: Vec<StreamQuality>,
    },
    MetadataUpdated {
        stream_id: Uuid,
        metadata: StreamMetadata,
    },
    SeriesInfoSet {
        stream_id: Uuid,
        series_info: SeriesInfo,
    },
}

impl DomainEvent for StreamEvent {
    fn event_type(&self) -> &'static str {
        match self {
            StreamEvent::StreamCreated { .. } => "StreamCreated",
            StreamEvent::StreamInitialized { .. } => "StreamInitialized",
            StreamEvent::StreamPublished { .. } => "StreamPublished",
            StreamEvent::StreamArchived { .. } => "StreamArchived",
            StreamEvent::PricingSet { .. } => "PricingSet",
            StreamEvent::UserAccessGranted { .. } => "UserAccessGranted",
            StreamEvent::UserAccessRevoked { .. } => "UserAccessRevoked",
            StreamEvent::WatchProgressUpdated { .. } => "WatchProgressUpdated",
            StreamEvent::SubtitleAdded { .. } => "SubtitleAdded",
            StreamEvent::AudioTrackAdded { .. } => "AudioTrackAdded",
            StreamEvent::QualitiesSet { .. } => "QualitiesSet",
            StreamEvent::MetadataUpdated { .. } => "MetadataUpdated",
            StreamEvent::SeriesInfoSet { .. } => "SeriesInfoSet",
        }
    }

    fn event_version(&self) -> &'static str {
        "1.0.0"
    }

    fn aggregate_id(&self) -> Uuid {
        match self {
            StreamEvent::StreamCreated { stream_id, .. }
            | StreamEvent::StreamInitialized { stream_id, .. }
            | StreamEvent::StreamPublished { stream_id, .. }
            | StreamEvent::StreamArchived { stream_id, .. }
            | StreamEvent::PricingSet { stream_id, .. }
            | StreamEvent::UserAccessGranted { stream_id, .. }
            | StreamEvent::UserAccessRevoked { stream_id, .. }
            | StreamEvent::WatchProgressUpdated { stream_id, .. }
            | StreamEvent::SubtitleAdded { stream_id, .. }
            | StreamEvent::AudioTrackAdded { stream_id, .. }
            | StreamEvent::QualitiesSet { stream_id, .. }
            | StreamEvent::MetadataUpdated { stream_id, .. }
            | StreamEvent::SeriesInfoSet { stream_id, .. } => *stream_id,
        }
    }

    fn occurred_at(&self) -> DateTime<Utc> {
        match self {
            StreamEvent::StreamCreated { created_at, .. } => *created_at,
            StreamEvent::StreamPublished { published_at, .. } => *published_at,
            StreamEvent::StreamArchived { archived_at, .. } => *archived_at,
            _ => Utc::now(),
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum LiveStreamEvent {
    LiveStreamCreated {
        stream_id: Uuid,
        title: String,
        event_type: LiveEventType,
        scheduled_start: DateTime<Utc>,
        created_at: DateTime<Utc>,
    },
    LiveStreamConfigured {
        stream_id: Uuid,
        streaming_config: StreamingConfig,
        cdn_config: CDNConfig,
    },
    LiveStreamStarted {
        stream_id: Uuid,
        started_at: DateTime<Utc>,
        stream_key: String,
    },
    LiveStreamEnded {
        stream_id: Uuid,
        ended_at: DateTime<Utc>,
        duration_seconds: u64,
    },
    ViewerJoined {
        stream_id: Uuid,
        session_id: Uuid,
        user_id: Option<String>,
        joined_at: DateTime<Utc>,
    },
    ViewerLeft {
        stream_id: Uuid,
        session_id: Uuid,
        left_at: DateTime<Utc>,
        watch_duration_seconds: u64,
    },
    QualityMetricRecorded {
        stream_id: Uuid,
        metric: QualityMetric,
        recorded_at: DateTime<Utc>,
    },
    StatisticsUpdated {
        stream_id: Uuid,
        statistics: LiveStreamStatistics,
    },
    DRMConfigured {
        stream_id: Uuid,
        drm_config: DRMConfig,
    },
    GeoRestrictionsSet {
        stream_id: Uuid,
        restrictions: Vec<GeoRestriction>,
    },
    RecordingStarted {
        stream_id: Uuid,
        recording_id: Uuid,
        started_at: DateTime<Utc>,
    },
    RecordingCompleted {
        stream_id: Uuid,
        recording_id: Uuid,
        file_path: String,
        duration_seconds: u64,
        file_size_bytes: u64,
    },
}

impl DomainEvent for LiveStreamEvent {
    fn event_type(&self) -> &'static str {
        match self {
            LiveStreamEvent::LiveStreamCreated { .. } => "LiveStreamCreated",
            LiveStreamEvent::LiveStreamConfigured { .. } => "LiveStreamConfigured",
            LiveStreamEvent::LiveStreamStarted { .. } => "LiveStreamStarted",
            LiveStreamEvent::LiveStreamEnded { .. } => "LiveStreamEnded",
            LiveStreamEvent::ViewerJoined { .. } => "ViewerJoined",
            LiveStreamEvent::ViewerLeft { .. } => "ViewerLeft",
            LiveStreamEvent::QualityMetricRecorded { .. } => "QualityMetricRecorded",
            LiveStreamEvent::StatisticsUpdated { .. } => "StatisticsUpdated",
            LiveStreamEvent::DRMConfigured { .. } => "DRMConfigured",
            LiveStreamEvent::GeoRestrictionsSet { .. } => "GeoRestrictionsSet",
            LiveStreamEvent::RecordingStarted { .. } => "RecordingStarted",
            LiveStreamEvent::RecordingCompleted { .. } => "RecordingCompleted",
        }
    }

    fn event_version(&self) -> &'static str {
        "1.0.0"
    }

    fn aggregate_id(&self) -> Uuid {
        match self {
            LiveStreamEvent::LiveStreamCreated { stream_id, .. }
            | LiveStreamEvent::LiveStreamConfigured { stream_id, .. }
            | LiveStreamEvent::LiveStreamStarted { stream_id, .. }
            | LiveStreamEvent::LiveStreamEnded { stream_id, .. }
            | LiveStreamEvent::ViewerJoined { stream_id, .. }
            | LiveStreamEvent::ViewerLeft { stream_id, .. }
            | LiveStreamEvent::QualityMetricRecorded { stream_id, .. }
            | LiveStreamEvent::StatisticsUpdated { stream_id, .. }
            | LiveStreamEvent::DRMConfigured { stream_id, .. }
            | LiveStreamEvent::GeoRestrictionsSet { stream_id, .. }
            | LiveStreamEvent::RecordingStarted { stream_id, .. }
            | LiveStreamEvent::RecordingCompleted { stream_id, .. } => *stream_id,
        }
    }

    fn occurred_at(&self) -> DateTime<Utc> {
        match self {
            LiveStreamEvent::LiveStreamCreated { created_at, .. } => *created_at,
            LiveStreamEvent::LiveStreamStarted { started_at, .. } => *started_at,
            LiveStreamEvent::LiveStreamEnded { ended_at, .. } => *ended_at,
            LiveStreamEvent::ViewerJoined { joined_at, .. } => *joined_at,
            LiveStreamEvent::ViewerLeft { left_at, .. } => *left_at,
            LiveStreamEvent::QualityMetricRecorded { recorded_at, .. } => *recorded_at,
            LiveStreamEvent::RecordingStarted { started_at, .. } => *started_at,
            _ => Utc::now(),
        }
    }
}

// Additional value objects for live streaming
#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum LiveEventType {
    Sports,
    Concert,
    Conference,
    Gaming,
    News,
    Educational,
    Other,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamingConfig {
    pub ingest_protocol: StreamProtocol,
    pub output_protocols: Vec<StreamProtocol>,
    pub bitrates: Vec<u32>,
    pub resolutions: Vec<Resolution>,
    pub keyframe_interval: u32,
    pub segment_duration: u32,
    pub buffer_size: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QualityMetric {
    pub bitrate: u32,
    pub fps: f32,
    pub dropped_frames: u32,
    pub buffer_health: f32,
    pub latency_ms: u32,
    pub packet_loss: f32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LiveStreamStatistics {
    pub current_viewers: u32,
    pub peak_viewers: u32,
    pub total_viewers: u64,
    pub average_watch_time: u64,
    pub chat_messages: u64,
    pub reactions: u64,
    pub shares: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerSession {
    pub session_id: Uuid,
    pub user_id: Option<String>,
    pub ip_address: String,
    pub user_agent: String,
    pub country: Option<String>,
    pub joined_at: DateTime<Utc>,
    pub left_at: Option<DateTime<Utc>>,
    pub watch_duration: u64,
    pub quality_switches: u32,
    pub buffer_events: u32,
}