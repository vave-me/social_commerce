use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;
use chrono::{DateTime, Duration, Utc};
use async_trait::async_trait;
use thiserror::Error;
use tracing::{info, warn, debug};
use serde::{Serialize, Deserialize};
use uuid::Uuid;

use crate::domain::value_objects::VideoQuality;

#[derive(Error, Debug)]
pub enum ViewerError {
    #[error("Viewer not found: {0}")]
    ViewerNotFound(String),
    #[error("Stream not found: {0}")]
    StreamNotFound(String),
    #[error("Invalid session: {0}")]
    InvalidSession(String),
    #[error("Tracking error: {0}")]
    TrackingError(String),
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerInfo {
    pub session_id: String,
    pub user_id: Option<String>,
    pub stream_id: String,
    pub ip_address: String,
    pub user_agent: String,
    pub country: Option<String>,
    pub city: Option<String>,
    pub device_type: DeviceType,
    pub join_time: DateTime<Utc>,
    pub last_heartbeat: DateTime<Utc>,
    pub watch_duration: Duration,
    pub current_quality: VideoQuality,
    pub quality_changes: Vec<QualityChange>,
    pub buffer_events: Vec<BufferEvent>,
    pub total_bytes_consumed: u64,
    pub average_bitrate: u32,
    pub connection_type: ConnectionType,
    pub player_state: PlayerState,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum DeviceType {
    Desktop,
    Mobile,
    Tablet,
    SmartTV,
    Console,
    Unknown,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum ConnectionType {
    Fiber,
    Cable,
    DSL,
    Cellular4G,
    Cellular5G,
    WiFi,
    Unknown,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum PlayerState {
    Idle,
    Loading,
    Playing,
    Paused,
    Buffering,
    Seeking,
    Error,
    Ended,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QualityChange {
    pub from_quality: VideoQuality,
    pub to_quality: VideoQuality,
    pub timestamp: DateTime<Utc>,
    pub reason: QualityChangeReason,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum QualityChangeReason {
    BandwidthIncrease,
    BandwidthDecrease,
    BufferUnderrun,
    UserSelection,
    NetworkError,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BufferEvent {
    pub event_type: BufferEventType,
    pub timestamp: DateTime<Utc>,
    pub duration_ms: u32,
    pub buffer_level_ms: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum BufferEventType {
    Stall,
    Recovery,
    Underrun,
    Healthy,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamStats {
    pub stream_id: String,
    pub current_viewers: usize,
    pub peak_viewers: usize,
    pub total_viewers: usize,
    pub average_watch_time: Duration,
    pub quality_distribution: HashMap<VideoQuality, usize>,
    pub device_distribution: HashMap<DeviceType, usize>,
    pub geographic_distribution: HashMap<String, usize>,
    pub total_bandwidth_gbps: f32,
    pub average_bitrate_mbps: f32,
    pub buffer_ratio: f32,
    pub error_rate: f32,
    pub last_updated: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerMetrics {
    pub qoe_score: f32, // Quality of Experience score (0-100)
    pub startup_time_ms: u32,
    pub rebuffer_ratio: f32,
    pub average_bitrate: u32,
    pub bitrate_switches: u32,
    pub error_count: u32,
    pub connection_drops: u32,
}

pub struct ViewerTracker {
    viewers: Arc<RwLock<HashMap<String, ViewerInfo>>>,
    stream_stats: Arc<RwLock<HashMap<String, StreamStats>>>,
    viewer_metrics: Arc<RwLock<HashMap<String, ViewerMetrics>>>,
    geo_lookup: Arc<GeoLookup>,
    analytics_buffer: Arc<RwLock<Vec<AnalyticsEvent>>>,
    cleanup_task: Option<tokio::task::JoinHandle<()>>,
}

impl ViewerTracker {
    pub fn new() -> Self {
        let tracker = Self {
            viewers: Arc::new(RwLock::new(HashMap::new())),
            stream_stats: Arc::new(RwLock::new(HashMap::new())),
            viewer_metrics: Arc::new(RwLock::new(HashMap::new())),
            geo_lookup: Arc::new(GeoLookup::new()),
            analytics_buffer: Arc::new(RwLock::new(Vec::new())),
            cleanup_task: None,
        };

        // Start cleanup task
        let cleanup_tracker = tracker.clone();
        let cleanup_task = tokio::spawn(async move {
            cleanup_tracker.cleanup_loop().await;
        });

        Self {
            cleanup_task: Some(cleanup_task),
            ..tracker
        }
    }

    async fn cleanup_loop(&self) {
        let mut interval = tokio::time::interval(std::time::Duration::from_secs(30));
        
        loop {
            interval.tick().await;
            if let Err(e) = self.cleanup_inactive_viewers().await {
                warn!("Failed to cleanup inactive viewers: {}", e);
            }
            
            if let Err(e) = self.flush_analytics().await {
                warn!("Failed to flush analytics: {}", e);
            }
        }
    }

    async fn cleanup_inactive_viewers(&self) -> Result<(), ViewerError> {
        let now = Utc::now();
        let timeout = Duration::seconds(60); // Consider inactive after 60s without heartbeat
        
        let mut viewers = self.viewers.write().await;
        let mut to_remove = Vec::new();
        
        for (session_id, viewer) in viewers.iter() {
            if now.signed_duration_since(viewer.last_heartbeat) > timeout {
                to_remove.push(session_id.clone());
                info!("Removing inactive viewer session: {}", session_id);
            }
        }
        
        for session_id in to_remove {
            if let Some(viewer) = viewers.remove(&session_id) {
                // Update stream stats
                self.update_stream_stats_on_leave(&viewer.stream_id).await;
            }
        }
        
        Ok(())
    }

    pub async fn add_viewer(
        &self,
        stream_id: &str,
        session_id: &str,
        user_id: Option<&str>,
        ip_address: &str,
        user_agent: &str,
    ) -> Result<(), ViewerError> {
        let device_type = self.detect_device_type(user_agent);
        let geo_info = self.geo_lookup.lookup(ip_address).await;
        
        let viewer = ViewerInfo {
            session_id: session_id.to_string(),
            user_id: user_id.map(String::from),
            stream_id: stream_id.to_string(),
            ip_address: ip_address.to_string(),
            user_agent: user_agent.to_string(),
            country: geo_info.country,
            city: geo_info.city,
            device_type,
            join_time: Utc::now(),
            last_heartbeat: Utc::now(),
            watch_duration: Duration::zero(),
            current_quality: VideoQuality::Auto,
            quality_changes: Vec::new(),
            buffer_events: Vec::new(),
            total_bytes_consumed: 0,
            average_bitrate: 0,
            connection_type: ConnectionType::Unknown,
            player_state: PlayerState::Loading,
        };

        let mut viewers = self.viewers.write().await;
        viewers.insert(session_id.to_string(), viewer);

        // Update stream stats
        self.update_stream_stats_on_join(stream_id).await;

        // Log analytics event
        self.log_analytics_event(AnalyticsEvent::ViewerJoined {
            stream_id: stream_id.to_string(),
            session_id: session_id.to_string(),
            timestamp: Utc::now(),
        }).await;

        info!("Viewer {} joined stream {}", session_id, stream_id);
        Ok(())
    }

    pub async fn remove_viewer(
        &self,
        stream_id: &str,
        session_id: &str,
    ) -> Result<(), ViewerError> {
        let mut viewers = self.viewers.write().await;
        
        if let Some(viewer) = viewers.remove(session_id) {
            // Calculate final metrics
            let watch_duration = Utc::now().signed_duration_since(viewer.join_time);
            
            // Update stream stats
            self.update_stream_stats_on_leave(stream_id).await;

            // Log analytics event
            self.log_analytics_event(AnalyticsEvent::ViewerLeft {
                stream_id: stream_id.to_string(),
                session_id: session_id.to_string(),
                watch_duration,
                timestamp: Utc::now(),
            }).await;

            info!("Viewer {} left stream {} after {:?}", session_id, stream_id, watch_duration);
            Ok(())
        } else {
            Err(ViewerError::ViewerNotFound(session_id.to_string()))
        }
    }

    pub async fn update_heartbeat(
        &self,
        session_id: &str,
        player_state: PlayerState,
        buffer_level_ms: u32,
    ) -> Result<(), ViewerError> {
        let mut viewers = self.viewers.write().await;
        
        if let Some(viewer) = viewers.get_mut(session_id) {
            viewer.last_heartbeat = Utc::now();
            viewer.player_state = player_state;
            viewer.watch_duration = Utc::now().signed_duration_since(viewer.join_time);
            
            // Track buffer health
            if buffer_level_ms < 1000 && matches!(player_state, PlayerState::Playing) {
                viewer.buffer_events.push(BufferEvent {
                    event_type: BufferEventType::Underrun,
                    timestamp: Utc::now(),
                    duration_ms: 0,
                    buffer_level_ms,
                });
            }
            
            Ok(())
        } else {
            Err(ViewerError::ViewerNotFound(session_id.to_string()))
        }
    }

    pub async fn track_quality_change(
        &self,
        session_id: &str,
        from_quality: VideoQuality,
        to_quality: VideoQuality,
        reason: QualityChangeReason,
    ) -> Result<(), ViewerError> {
        let mut viewers = self.viewers.write().await;
        
        if let Some(viewer) = viewers.get_mut(session_id) {
            viewer.current_quality = to_quality;
            viewer.quality_changes.push(QualityChange {
                from_quality,
                to_quality,
                timestamp: Utc::now(),
                reason,
            });
            
            debug!("Quality change for viewer {}: {:?} -> {:?}", session_id, from_quality, to_quality);
            Ok(())
        } else {
            Err(ViewerError::ViewerNotFound(session_id.to_string()))
        }
    }

    pub async fn track_buffer_event(
        &self,
        session_id: &str,
        event_type: BufferEventType,
        duration_ms: u32,
        buffer_level_ms: u32,
    ) -> Result<(), ViewerError> {
        let mut viewers = self.viewers.write().await;
        
        if let Some(viewer) = viewers.get_mut(session_id) {
            viewer.buffer_events.push(BufferEvent {
                event_type: event_type.clone(),
                timestamp: Utc::now(),
                duration_ms,
                buffer_level_ms,
            });
            
            // Update player state
            match event_type {
                BufferEventType::Stall => viewer.player_state = PlayerState::Buffering,
                BufferEventType::Recovery => viewer.player_state = PlayerState::Playing,
                _ => {}
            }
            
            Ok(())
        } else {
            Err(ViewerError::ViewerNotFound(session_id.to_string()))
        }
    }

    pub async fn track_segment_request(
        &self,
        stream_id: &str,
        quality: VideoQuality,
    ) {
        // This is called frequently, so we just update counters
        let mut stats = self.stream_stats.write().await;
        
        if let Some(stream_stats) = stats.get_mut(stream_id) {
            *stream_stats.quality_distribution.entry(quality).or_insert(0) += 1;
            stream_stats.last_updated = Utc::now();
        }
    }

    pub async fn get_stream_stats(&self, stream_id: &str) -> StreamStats {
        let stats = self.stream_stats.read().await;
        
        stats.get(stream_id).cloned().unwrap_or_else(|| StreamStats {
            stream_id: stream_id.to_string(),
            current_viewers: 0,
            peak_viewers: 0,
            total_viewers: 0,
            average_watch_time: Duration::zero(),
            quality_distribution: HashMap::new(),
            device_distribution: HashMap::new(),
            geographic_distribution: HashMap::new(),
            total_bandwidth_gbps: 0.0,
            average_bitrate_mbps: 0.0,
            buffer_ratio: 0.0,
            error_rate: 0.0,
            last_updated: Utc::now(),
        })
    }

    pub async fn get_viewer_metrics(&self, session_id: &str) -> Result<ViewerMetrics, ViewerError> {
        let viewers = self.viewers.read().await;
        let viewer = viewers.get(session_id)
            .ok_or_else(|| ViewerError::ViewerNotFound(session_id.to_string()))?;

        // Calculate QoE score
        let rebuffer_ratio = self.calculate_rebuffer_ratio(&viewer.buffer_events);
        let bitrate_switches = viewer.quality_changes.len() as u32;
        let qoe_score = self.calculate_qoe_score(
            viewer.average_bitrate,
            rebuffer_ratio,
            bitrate_switches,
        );

        Ok(ViewerMetrics {
            qoe_score,
            startup_time_ms: 0, // Would need to track this separately
            rebuffer_ratio,
            average_bitrate: viewer.average_bitrate,
            bitrate_switches,
            error_count: 0,
            connection_drops: 0,
        })
    }

    fn calculate_rebuffer_ratio(&self, buffer_events: &[BufferEvent]) -> f32 {
        let total_stall_time: u32 = buffer_events
            .iter()
            .filter(|e| matches!(e.event_type, BufferEventType::Stall))
            .map(|e| e.duration_ms)
            .sum();

        // Assume total watch time is available elsewhere
        // For now, return a simple ratio
        if buffer_events.is_empty() {
            0.0
        } else {
            (total_stall_time as f32) / 100000.0 // Normalized to percentage
        }
    }

    fn calculate_qoe_score(&self, bitrate: u32, rebuffer_ratio: f32, switches: u32) -> f32 {
        // Simple QoE model: higher bitrate is better, rebuffering and switches are bad
        let bitrate_score = (bitrate as f32 / 10_000_000.0).min(1.0) * 40.0;
        let rebuffer_penalty = rebuffer_ratio * 30.0;
        let switch_penalty = (switches as f32 * 2.0).min(30.0);
        
        (100.0 - rebuffer_penalty - switch_penalty + bitrate_score).max(0.0).min(100.0)
    }

    async fn update_stream_stats_on_join(&self, stream_id: &str) {
        let mut stats = self.stream_stats.write().await;
        let viewers = self.viewers.read().await;
        
        let current_viewers = viewers.values()
            .filter(|v| v.stream_id == stream_id)
            .count();
        
        let stream_stats = stats.entry(stream_id.to_string())
            .or_insert_with(|| StreamStats {
                stream_id: stream_id.to_string(),
                current_viewers: 0,
                peak_viewers: 0,
                total_viewers: 0,
                average_watch_time: Duration::zero(),
                quality_distribution: HashMap::new(),
                device_distribution: HashMap::new(),
                geographic_distribution: HashMap::new(),
                total_bandwidth_gbps: 0.0,
                average_bitrate_mbps: 0.0,
                buffer_ratio: 0.0,
                error_rate: 0.0,
                last_updated: Utc::now(),
            });
        
        stream_stats.current_viewers = current_viewers;
        stream_stats.total_viewers += 1;
        stream_stats.peak_viewers = stream_stats.peak_viewers.max(current_viewers);
        stream_stats.last_updated = Utc::now();
    }

    async fn update_stream_stats_on_leave(&self, stream_id: &str) {
        let mut stats = self.stream_stats.write().await;
        let viewers = self.viewers.read().await;
        
        let current_viewers = viewers.values()
            .filter(|v| v.stream_id == stream_id)
            .count();
        
        if let Some(stream_stats) = stats.get_mut(stream_id) {
            stream_stats.current_viewers = current_viewers;
            stream_stats.last_updated = Utc::now();
        }
    }

    fn detect_device_type(&self, user_agent: &str) -> DeviceType {
        let ua_lower = user_agent.to_lowercase();
        
        if ua_lower.contains("mobile") || ua_lower.contains("android") || ua_lower.contains("iphone") {
            DeviceType::Mobile
        } else if ua_lower.contains("ipad") || ua_lower.contains("tablet") {
            DeviceType::Tablet
        } else if ua_lower.contains("smart") || ua_lower.contains("tv") {
            DeviceType::SmartTV
        } else if ua_lower.contains("playstation") || ua_lower.contains("xbox") {
            DeviceType::Console
        } else if ua_lower.contains("windows") || ua_lower.contains("mac") || ua_lower.contains("linux") {
            DeviceType::Desktop
        } else {
            DeviceType::Unknown
        }
    }

    async fn log_analytics_event(&self, event: AnalyticsEvent) {
        let mut buffer = self.analytics_buffer.write().await;
        buffer.push(event);
        
        // Flush if buffer is getting large
        if buffer.len() > 1000 {
            drop(buffer);
            let _ = self.flush_analytics().await;
        }
    }

    async fn flush_analytics(&self) -> Result<(), ViewerError> {
        let mut buffer = self.analytics_buffer.write().await;
        
        if buffer.is_empty() {
            return Ok(());
        }
        
        // In production, send to analytics service
        let events = std::mem::take(&mut *buffer);
        debug!("Flushing {} analytics events", events.len());
        
        // TODO: Send to analytics service
        
        Ok(())
    }
}

impl Clone for ViewerTracker {
    fn clone(&self) -> Self {
        Self {
            viewers: self.viewers.clone(),
            stream_stats: self.stream_stats.clone(),
            viewer_metrics: self.viewer_metrics.clone(),
            geo_lookup: self.geo_lookup.clone(),
            analytics_buffer: self.analytics_buffer.clone(),
            cleanup_task: None,
        }
    }
}

impl Drop for ViewerTracker {
    fn drop(&mut self) {
        if let Some(task) = self.cleanup_task.take() {
            task.abort();
        }
    }
}

// Geo lookup service (simplified)
struct GeoLookup;

impl GeoLookup {
    fn new() -> Self {
        Self
    }

    async fn lookup(&self, ip_address: &str) -> GeoInfo {
        // In production, use a real geo IP service
        GeoInfo {
            country: Some("US".to_string()),
            city: Some("San Francisco".to_string()),
        }
    }
}

#[derive(Debug, Clone)]
struct GeoInfo {
    country: Option<String>,
    city: Option<String>,
}

#[derive(Debug, Clone, Serialize)]
enum AnalyticsEvent {
    ViewerJoined {
        stream_id: String,
        session_id: String,
        timestamp: DateTime<Utc>,
    },
    ViewerLeft {
        stream_id: String,
        session_id: String,
        watch_duration: Duration,
        timestamp: DateTime<Utc>,
    },
    QualityChanged {
        session_id: String,
        from: VideoQuality,
        to: VideoQuality,
        timestamp: DateTime<Utc>,
    },
    BufferEvent {
        session_id: String,
        event_type: BufferEventType,
        duration_ms: u32,
        timestamp: DateTime<Utc>,
    },
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_viewer_lifecycle() {
        let tracker = ViewerTracker::new();

        // Add viewer
        tracker.add_viewer(
            "test-stream",
            "session-1",
            Some("user-1"),
            "192.168.1.1",
            "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
        ).await.unwrap();

        // Get stream stats
        let stats = tracker.get_stream_stats("test-stream").await;
        assert_eq!(stats.current_viewers, 1);
        assert_eq!(stats.total_viewers, 1);

        // Update heartbeat
        tracker.update_heartbeat(
            "session-1",
            PlayerState::Playing,
            5000,
        ).await.unwrap();

        // Remove viewer
        tracker.remove_viewer("test-stream", "session-1").await.unwrap();

        // Check stats after removal
        let stats = tracker.get_stream_stats("test-stream").await;
        assert_eq!(stats.current_viewers, 0);
        assert_eq!(stats.total_viewers, 1);
    }

    #[tokio::test]
    async fn test_quality_tracking() {
        let tracker = ViewerTracker::new();

        tracker.add_viewer(
            "test-stream",
            "session-1",
            None,
            "192.168.1.1",
            "Mozilla/5.0",
        ).await.unwrap();

        // Track quality change
        tracker.track_quality_change(
            "session-1",
            VideoQuality::Q480p,
            VideoQuality::Q720p,
            QualityChangeReason::BandwidthIncrease,
        ).await.unwrap();

        // Get metrics
        let metrics = tracker.get_viewer_metrics("session-1").await.unwrap();
        assert_eq!(metrics.bitrate_switches, 1);
    }

    #[tokio::test]
    async fn test_device_detection() {
        let tracker = ViewerTracker::new();

        assert!(matches!(
            tracker.detect_device_type("Mozilla/5.0 (iPhone; CPU iPhone OS 14_0 like Mac OS X)"),
            DeviceType::Mobile
        ));

        assert!(matches!(
            tracker.detect_device_type("Mozilla/5.0 (Windows NT 10.0; Win64; x64)"),
            DeviceType::Desktop
        ));

        assert!(matches!(
            tracker.detect_device_type("Mozilla/5.0 (iPad; CPU OS 14_0 like Mac OS X)"),
            DeviceType::Tablet
        ));
    }
}