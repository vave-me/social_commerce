use async_trait::async_trait;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use uuid::Uuid;

use super::{
    aggregate::{Aggregate, AggregateMetadata},
    errors::DomainError,
    events::{LiveStreamEvent, LiveEventType, StreamingConfig, QualityMetric, LiveStreamStatistics, ViewerSession},
    value_objects::*,
};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LiveStream {
    pub metadata: AggregateMetadata,
    pub title: String,
    pub description: Option<String>,
    pub event_type: LiveEventType,
    pub status: LiveStreamStatus,
    pub scheduled_start: DateTime<Utc>,
    pub scheduled_end: Option<DateTime<Utc>>,
    pub actual_start: Option<DateTime<Utc>>,
    pub actual_end: Option<DateTime<Utc>>,
    
    // Sports-specific fields
    pub sport_info: Option<SportInfo>,
    
    // Streaming configuration
    pub stream_key: Option<String>,
    pub streaming_config: Option<StreamingConfig>,
    pub cdn_config: Option<CDNConfig>,
    pub drm_config: Option<DRMConfig>,
    pub geo_restrictions: Vec<GeoRestriction>,
    
    // Streaming endpoints
    pub ingest_url: Option<String>,
    pub playback_urls: HashMap<StreamProtocol, String>,
    
    // Viewer management
    pub viewer_sessions: Vec<ViewerSession>,
    pub max_concurrent_viewers: Option<u32>,
    
    // Analytics
    pub statistics: LiveStreamStatistics,
    pub quality_metrics: Vec<QualityMetric>,
    
    // Recording
    pub recording_enabled: bool,
    pub recording_id: Option<Uuid>,
    pub recording_path: Option<String>,
    
    // Pricing
    pub pricing: StreamPricing,
    pub user_access: Vec<UserAccess>,
    
    // Multi-camera support
    pub camera_angles: Vec<CameraAngle>,
    pub default_camera: Option<Uuid>,
    
    // Chat and interaction
    pub chat_enabled: bool,
    pub chat_moderation: ChatModeration,
    pub reactions_enabled: bool,
    
    // Thumbnail and preview
    pub thumbnail_url: Option<String>,
    pub preview_enabled: bool,
    pub preview_duration_seconds: u32,
    
    // Event sourcing
    pending_events: Vec<LiveStreamEvent>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum LiveStreamStatus {
    Scheduled,
    Preparing,
    Live,
    Paused,
    Ended,
    Cancelled,
    Error,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SportInfo {
    pub sport_type: String,
    pub home_team: String,
    pub away_team: String,
    pub competition: String,
    pub round: Option<String>,
    pub stadium: Option<String>,
    pub referee: Option<String>,
    pub home_score: u32,
    pub away_score: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CameraAngle {
    pub id: Uuid,
    pub name: String,
    pub stream_url: String,
    pub is_active: bool,
    pub position: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChatModeration {
    pub enabled: bool,
    pub auto_moderation: bool,
    pub blocked_words: Vec<String>,
    pub slow_mode_seconds: Option<u32>,
    pub subscribers_only: bool,
}

impl LiveStream {
    pub fn new(
        title: String,
        event_type: LiveEventType,
        scheduled_start: DateTime<Utc>,
    ) -> Self {
        let mut stream = Self {
            metadata: AggregateMetadata::default(),
            title,
            description: None,
            event_type,
            status: LiveStreamStatus::Scheduled,
            scheduled_start,
            scheduled_end: None,
            actual_start: None,
            actual_end: None,
            sport_info: None,
            stream_key: None,
            streaming_config: None,
            cdn_config: None,
            drm_config: None,
            geo_restrictions: Vec::new(),
            ingest_url: None,
            playback_urls: HashMap::new(),
            viewer_sessions: Vec::new(),
            max_concurrent_viewers: None,
            statistics: LiveStreamStatistics {
                current_viewers: 0,
                peak_viewers: 0,
                total_viewers: 0,
                average_watch_time: 0,
                chat_messages: 0,
                reactions: 0,
                shares: 0,
            },
            quality_metrics: Vec::new(),
            recording_enabled: false,
            recording_id: None,
            recording_path: None,
            pricing: StreamPricing {
                rental_price: None,
                purchase_price: None,
                subscription_tier: None,
                pay_per_view_price: None,
                early_access_price: None,
                is_free: true,
            },
            user_access: Vec::new(),
            camera_angles: Vec::new(),
            default_camera: None,
            chat_enabled: true,
            chat_moderation: ChatModeration {
                enabled: true,
                auto_moderation: true,
                blocked_words: Vec::new(),
                slow_mode_seconds: None,
                subscribers_only: false,
            },
            reactions_enabled: true,
            thumbnail_url: None,
            preview_enabled: false,
            preview_duration_seconds: 30,
            pending_events: Vec::new(),
        };

        stream.add_event(LiveStreamEvent::LiveStreamCreated {
            stream_id: stream.metadata.id,
            title: stream.title.clone(),
            event_type: stream.event_type.clone(),
            scheduled_start: stream.scheduled_start,
            created_at: stream.metadata.created_at,
        });

        stream
    }

    pub fn configure_streaming(
        &mut self,
        streaming_config: StreamingConfig,
        cdn_config: CDNConfig,
    ) -> Result<(), DomainError> {
        if self.status != LiveStreamStatus::Scheduled && self.status != LiveStreamStatus::Preparing {
            return Err(DomainError::InvalidStateTransition {
                from: format!("{:?}", self.status),
                to: "Configured".to_string(),
            });
        }

        // Generate stream key
        self.stream_key = Some(Uuid::new_v4().to_string());
        
        // Set ingest URL based on protocol
        self.ingest_url = Some(match &streaming_config.ingest_protocol {
            StreamProtocol::RTMP => format!("rtmp://ingest.stream.io/live/{}", self.stream_key.as_ref().unwrap()),
            StreamProtocol::SRT => format!("srt://ingest.stream.io:9998?streamid={}", self.stream_key.as_ref().unwrap()),
            _ => return Err(DomainError::ValidationError {
                field: "ingest_protocol".to_string(),
                message: "Invalid ingest protocol".to_string(),
            }),
        });

        // Generate playback URLs
        for protocol in &streaming_config.output_protocols {
            let url = match protocol {
                StreamProtocol::HLS => format!("https://cdn.stream.io/{}/index.m3u8", self.metadata.id),
                StreamProtocol::DASH => format!("https://cdn.stream.io/{}/manifest.mpd", self.metadata.id),
                StreamProtocol::WebRTC => format!("wss://edge.stream.io/{}/webrtc", self.metadata.id),
                _ => continue,
            };
            self.playback_urls.insert(protocol.clone(), url);
        }

        self.streaming_config = Some(streaming_config.clone());
        self.cdn_config = Some(cdn_config.clone());
        self.status = LiveStreamStatus::Preparing;

        self.add_event(LiveStreamEvent::LiveStreamConfigured {
            stream_id: self.metadata.id,
            streaming_config,
            cdn_config,
        });

        Ok(())
    }

    pub fn start_stream(&mut self) -> Result<(), DomainError> {
        if self.status != LiveStreamStatus::Preparing {
            return Err(DomainError::InvalidStateTransition {
                from: format!("{:?}", self.status),
                to: "Live".to_string(),
            });
        }

        if self.stream_key.is_none() {
            return Err(DomainError::ValidationError {
                field: "stream_key".to_string(),
                message: "Stream key not configured".to_string(),
            });
        }

        self.status = LiveStreamStatus::Live;
        self.actual_start = Some(Utc::now());

        if self.recording_enabled {
            self.recording_id = Some(Uuid::new_v4());
            self.add_event(LiveStreamEvent::RecordingStarted {
                stream_id: self.metadata.id,
                recording_id: self.recording_id.unwrap(),
                started_at: self.actual_start.unwrap(),
            });
        }

        self.add_event(LiveStreamEvent::LiveStreamStarted {
            stream_id: self.metadata.id,
            started_at: self.actual_start.unwrap(),
            stream_key: self.stream_key.clone().unwrap(),
        });

        Ok(())
    }

    pub fn end_stream(&mut self) -> Result<(), DomainError> {
        if self.status != LiveStreamStatus::Live && self.status != LiveStreamStatus::Paused {
            return Err(DomainError::InvalidStateTransition {
                from: format!("{:?}", self.status),
                to: "Ended".to_string(),
            });
        }

        self.status = LiveStreamStatus::Ended;
        self.actual_end = Some(Utc::now());

        let duration_seconds = if let Some(start) = self.actual_start {
            (self.actual_end.unwrap() - start).num_seconds() as u64
        } else {
            0
        };

        // End all active viewer sessions
        for session in &mut self.viewer_sessions {
            if session.left_at.is_none() {
                session.left_at = Some(Utc::now());
                session.watch_duration = (Utc::now() - session.joined_at).num_seconds() as u64;
            }
        }

        self.add_event(LiveStreamEvent::LiveStreamEnded {
            stream_id: self.metadata.id,
            ended_at: self.actual_end.unwrap(),
            duration_seconds,
        });

        Ok(())
    }

    pub fn add_viewer_session(&mut self, user_id: Option<String>, ip_address: String, user_agent: String) -> Result<Uuid, DomainError> {
        if self.status != LiveStreamStatus::Live {
            return Err(DomainError::ValidationError {
                field: "status".to_string(),
                message: "Stream is not live".to_string(),
            });
        }

        // Check max concurrent viewers
        if let Some(max) = self.max_concurrent_viewers {
            let current = self.viewer_sessions.iter().filter(|s| s.left_at.is_none()).count() as u32;
            if current >= max {
                return Err(DomainError::BusinessRuleViolation {
                    rule: "Maximum concurrent viewers reached".to_string(),
                });
            }
        }

        // Check user access if not free
        if !self.pricing.is_free {
            if let Some(ref uid) = user_id {
                let has_access = self.user_access.iter().any(|a| {
                    a.user_id == *uid && 
                    a.is_active && 
                    a.expires_at.map_or(true, |exp| exp > Utc::now())
                });
                
                if !has_access {
                    return Err(DomainError::Unauthorized {
                        message: "User does not have access to this stream".to_string(),
                    });
                }
            } else {
                return Err(DomainError::Unauthorized {
                    message: "Authentication required for premium content".to_string(),
                });
            }
        }

        let session_id = Uuid::new_v4();
        let session = ViewerSession {
            session_id,
            user_id: user_id.clone(),
            ip_address,
            user_agent,
            country: None, // Would be determined by GeoIP lookup
            joined_at: Utc::now(),
            left_at: None,
            watch_duration: 0,
            quality_switches: 0,
            buffer_events: 0,
        };

        self.viewer_sessions.push(session);
        self.statistics.current_viewers += 1;
        self.statistics.total_viewers += 1;
        
        if self.statistics.current_viewers > self.statistics.peak_viewers {
            self.statistics.peak_viewers = self.statistics.current_viewers;
        }

        self.add_event(LiveStreamEvent::ViewerJoined {
            stream_id: self.metadata.id,
            session_id,
            user_id,
            joined_at: Utc::now(),
        });

        Ok(session_id)
    }

    pub fn remove_viewer_session(&mut self, session_id: Uuid) -> Result<(), DomainError> {
        let session = self.viewer_sessions
            .iter_mut()
            .find(|s| s.session_id == session_id)
            .ok_or_else(|| DomainError::NotFound {
                resource: "ViewerSession".to_string(),
                id: session_id.to_string(),
            })?;

        if session.left_at.is_some() {
            return Err(DomainError::ValidationError {
                field: "session".to_string(),
                message: "Session already ended".to_string(),
            });
        }

        session.left_at = Some(Utc::now());
        session.watch_duration = (Utc::now() - session.joined_at).num_seconds() as u64;
        
        self.statistics.current_viewers = self.statistics.current_viewers.saturating_sub(1);
        
        // Update average watch time
        let total_watch_time: u64 = self.viewer_sessions
            .iter()
            .map(|s| s.watch_duration)
            .sum();
        self.statistics.average_watch_time = if self.statistics.total_viewers > 0 {
            total_watch_time / self.statistics.total_viewers
        } else {
            0
        };

        self.add_event(LiveStreamEvent::ViewerLeft {
            stream_id: self.metadata.id,
            session_id,
            left_at: session.left_at.unwrap(),
            watch_duration_seconds: session.watch_duration,
        });

        Ok(())
    }

    pub fn record_quality_metric(&mut self, metric: QualityMetric) -> Result<(), DomainError> {
        if self.status != LiveStreamStatus::Live {
            return Err(DomainError::ValidationError {
                field: "status".to_string(),
                message: "Can only record metrics for live streams".to_string(),
            });
        }

        self.quality_metrics.push(metric.clone());

        // Keep only last 100 metrics to avoid unbounded growth
        if self.quality_metrics.len() > 100 {
            self.quality_metrics.remove(0);
        }

        self.add_event(LiveStreamEvent::QualityMetricRecorded {
            stream_id: self.metadata.id,
            metric,
            recorded_at: Utc::now(),
        });

        Ok(())
    }

    pub fn update_statistics(&mut self, statistics: LiveStreamStatistics) -> Result<(), DomainError> {
        self.statistics = statistics.clone();

        self.add_event(LiveStreamEvent::StatisticsUpdated {
            stream_id: self.metadata.id,
            statistics,
        });

        Ok(())
    }

    pub fn configure_drm(&mut self, drm_config: DRMConfig) -> Result<(), DomainError> {
        if self.status == LiveStreamStatus::Live {
            return Err(DomainError::InvalidStateTransition {
                from: format!("{:?}", self.status),
                to: "DRM Configuration".to_string(),
            });
        }

        self.drm_config = Some(drm_config.clone());

        self.add_event(LiveStreamEvent::DRMConfigured {
            stream_id: self.metadata.id,
            drm_config,
        });

        Ok(())
    }

    pub fn set_geo_restrictions(&mut self, restrictions: Vec<GeoRestriction>) -> Result<(), DomainError> {
        self.geo_restrictions = restrictions.clone();

        self.add_event(LiveStreamEvent::GeoRestrictionsSet {
            stream_id: self.metadata.id,
            restrictions,
        });

        Ok(())
    }

    pub fn complete_recording(&mut self, file_path: String, file_size_bytes: u64) -> Result<(), DomainError> {
        if !self.recording_enabled || self.recording_id.is_none() {
            return Err(DomainError::ValidationError {
                field: "recording".to_string(),
                message: "Recording was not enabled".to_string(),
            });
        }

        if self.status != LiveStreamStatus::Ended {
            return Err(DomainError::ValidationError {
                field: "status".to_string(),
                message: "Stream must be ended to complete recording".to_string(),
            });
        }

        let duration_seconds = if let (Some(start), Some(end)) = (self.actual_start, self.actual_end) {
            (end - start).num_seconds() as u64
        } else {
            0
        };

        self.recording_path = Some(file_path.clone());

        self.add_event(LiveStreamEvent::RecordingCompleted {
            stream_id: self.metadata.id,
            recording_id: self.recording_id.unwrap(),
            file_path,
            duration_seconds,
            file_size_bytes,
        });

        Ok(())
    }

    fn add_event(&mut self, event: LiveStreamEvent) {
        self.pending_events.push(event);
        self.metadata.version += 1;
        self.metadata.updated_at = Utc::now();
    }
}

#[async_trait]
impl Aggregate for LiveStream {
    type Command = LiveStreamCommand;
    type Event = LiveStreamEvent;
    type Error = DomainError;

    fn aggregate_id(&self) -> Uuid {
        self.metadata.id
    }

    fn aggregate_type() -> &'static str {
        "LiveStream"
    }

    fn version(&self) -> i64 {
        self.metadata.version
    }

    fn increment_version(&mut self) {
        self.metadata.version += 1;
    }

    async fn handle_command(&mut self, command: Self::Command) -> Result<Vec<Self::Event>, Self::Error> {
        match command {
            LiveStreamCommand::ConfigureStreaming { streaming_config, cdn_config } => {
                self.configure_streaming(streaming_config, cdn_config)?;
            }
            LiveStreamCommand::StartStream => {
                self.start_stream()?;
            }
            LiveStreamCommand::EndStream => {
                self.end_stream()?;
            }
            LiveStreamCommand::AddViewerSession { user_id, ip_address, user_agent } => {
                self.add_viewer_session(user_id, ip_address, user_agent)?;
            }
            LiveStreamCommand::RemoveViewerSession { session_id } => {
                self.remove_viewer_session(session_id)?;
            }
            LiveStreamCommand::RecordQualityMetric { metric } => {
                self.record_quality_metric(metric)?;
            }
            LiveStreamCommand::UpdateStatistics { statistics } => {
                self.update_statistics(statistics)?;
            }
            LiveStreamCommand::ConfigureDRM { drm_config } => {
                self.configure_drm(drm_config)?;
            }
            LiveStreamCommand::SetGeoRestrictions { restrictions } => {
                self.set_geo_restrictions(restrictions)?;
            }
            LiveStreamCommand::CompleteRecording { file_path, file_size_bytes } => {
                self.complete_recording(file_path, file_size_bytes)?;
            }
        }

        let events = self.pending_events.clone();
        Ok(events)
    }

    fn apply_event(&mut self, event: &Self::Event) {
        match event {
            LiveStreamEvent::LiveStreamCreated { .. } => {
                // Already handled in constructor
            }
            LiveStreamEvent::LiveStreamConfigured { streaming_config, cdn_config, .. } => {
                self.streaming_config = Some(streaming_config.clone());
                self.cdn_config = Some(cdn_config.clone());
                self.status = LiveStreamStatus::Preparing;
            }
            LiveStreamEvent::LiveStreamStarted { started_at, stream_key, .. } => {
                self.status = LiveStreamStatus::Live;
                self.actual_start = Some(*started_at);
                self.stream_key = Some(stream_key.clone());
            }
            LiveStreamEvent::LiveStreamEnded { ended_at, .. } => {
                self.status = LiveStreamStatus::Ended;
                self.actual_end = Some(*ended_at);
            }
            LiveStreamEvent::ViewerJoined { session_id, user_id, joined_at, .. } => {
                // Session would be reconstructed from events
                self.statistics.current_viewers += 1;
                self.statistics.total_viewers += 1;
            }
            LiveStreamEvent::ViewerLeft { session_id, .. } => {
                self.statistics.current_viewers = self.statistics.current_viewers.saturating_sub(1);
            }
            LiveStreamEvent::QualityMetricRecorded { metric, .. } => {
                self.quality_metrics.push(metric.clone());
            }
            LiveStreamEvent::StatisticsUpdated { statistics, .. } => {
                self.statistics = statistics.clone();
            }
            LiveStreamEvent::DRMConfigured { drm_config, .. } => {
                self.drm_config = Some(drm_config.clone());
            }
            LiveStreamEvent::GeoRestrictionsSet { restrictions, .. } => {
                self.geo_restrictions = restrictions.clone();
            }
            LiveStreamEvent::RecordingStarted { recording_id, .. } => {
                self.recording_enabled = true;
                self.recording_id = Some(*recording_id);
            }
            LiveStreamEvent::RecordingCompleted { file_path, .. } => {
                self.recording_path = Some(file_path.clone());
            }
        }

        self.metadata.version += 1;
        self.metadata.updated_at = Utc::now();
    }

    fn replay_events(&mut self, events: Vec<Self::Event>) {
        for event in events {
            self.apply_event(&event);
        }
    }

    fn pending_events(&self) -> &[Self::Event] {
        &self.pending_events
    }

    fn mark_events_committed(&mut self) {
        self.pending_events.clear();
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum LiveStreamCommand {
    ConfigureStreaming {
        streaming_config: StreamingConfig,
        cdn_config: CDNConfig,
    },
    StartStream,
    EndStream,
    AddViewerSession {
        user_id: Option<String>,
        ip_address: String,
        user_agent: String,
    },
    RemoveViewerSession {
        session_id: Uuid,
    },
    RecordQualityMetric {
        metric: QualityMetric,
    },
    UpdateStatistics {
        statistics: LiveStreamStatistics,
    },
    ConfigureDRM {
        drm_config: DRMConfig,
    },
    SetGeoRestrictions {
        restrictions: Vec<GeoRestriction>,
    },
    CompleteRecording {
        file_path: String,
        file_size_bytes: u64,
    },
}