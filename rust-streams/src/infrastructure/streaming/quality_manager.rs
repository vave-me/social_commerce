use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;
use async_trait::async_trait;
use thiserror::Error;
use tracing::{info, warn, error, debug};
use chrono::{DateTime, Utc, Duration};
use serde::{Serialize, Deserialize};

use crate::domain::value_objects::{VideoQuality, Resolution, AudioQuality};
use super::manifest::QualityProfile;

#[derive(Error, Debug)]
pub enum QualityError {
    #[error("Stream not found: {0}")]
    StreamNotFound(String),
    #[error("Quality not available: {0:?}")]
    QualityNotAvailable(VideoQuality),
    #[error("Invalid configuration: {0}")]
    InvalidConfiguration(String),
    #[error("Transcoding failed: {0}")]
    TranscodingFailed(String),
    #[error("Bandwidth calculation error: {0}")]
    BandwidthError(String),
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QualityConfig {
    pub auto_generate_qualities: bool,
    pub default_qualities: Vec<VideoQuality>,
    pub max_bitrate_mbps: f32,
    pub min_bitrate_mbps: f32,
    pub adaptive_bitrate_enabled: bool,
    pub quality_ladder: Vec<QualityLadderStep>,
    pub enable_4k: bool,
    pub enable_8k: bool,
    pub enable_hdr: bool,
    pub enable_dolby_vision: bool,
}

impl Default for QualityConfig {
    fn default() -> Self {
        Self {
            auto_generate_qualities: true,
            default_qualities: vec![
                VideoQuality::Q360p,
                VideoQuality::Q480p,
                VideoQuality::Q720p,
                VideoQuality::Q1080p,
            ],
            max_bitrate_mbps: 20.0,
            min_bitrate_mbps: 0.5,
            adaptive_bitrate_enabled: true,
            quality_ladder: Self::default_quality_ladder(),
            enable_4k: false,
            enable_8k: false,
            enable_hdr: false,
            enable_dolby_vision: false,
        }
    }
}

impl QualityConfig {
    fn default_quality_ladder() -> Vec<QualityLadderStep> {
        vec![
            QualityLadderStep {
                quality: VideoQuality::Q144p,
                resolution: Resolution { width: 256, height: 144 },
                bitrate_kbps: 95,
                framerate: 15.0,
                codec: "avc1.42001e".to_string(),
                profile: "baseline".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q240p,
                resolution: Resolution { width: 426, height: 240 },
                bitrate_kbps: 150,
                framerate: 30.0,
                codec: "avc1.42001e".to_string(),
                profile: "baseline".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q360p,
                resolution: Resolution { width: 640, height: 360 },
                bitrate_kbps: 365,
                framerate: 30.0,
                codec: "avc1.42001f".to_string(),
                profile: "main".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q480p,
                resolution: Resolution { width: 854, height: 480 },
                bitrate_kbps: 730,
                framerate: 30.0,
                codec: "avc1.42001f".to_string(),
                profile: "main".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q720p,
                resolution: Resolution { width: 1280, height: 720 },
                bitrate_kbps: 1850,
                framerate: 30.0,
                codec: "avc1.640028".to_string(),
                profile: "high".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q1080p,
                resolution: Resolution { width: 1920, height: 1080 },
                bitrate_kbps: 4300,
                framerate: 30.0,
                codec: "avc1.640028".to_string(),
                profile: "high".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q1440p,
                resolution: Resolution { width: 2560, height: 1440 },
                bitrate_kbps: 8100,
                framerate: 30.0,
                codec: "avc1.640032".to_string(),
                profile: "high".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q2160p,
                resolution: Resolution { width: 3840, height: 2160 },
                bitrate_kbps: 14000,
                framerate: 30.0,
                codec: "hev1.1.6.L150.90".to_string(),
                profile: "main10".to_string(),
            },
            QualityLadderStep {
                quality: VideoQuality::Q4320p,
                resolution: Resolution { width: 7680, height: 4320 },
                bitrate_kbps: 50000,
                framerate: 30.0,
                codec: "hev1.1.6.L180.90".to_string(),
                profile: "main10".to_string(),
            },
        ]
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QualityLadderStep {
    pub quality: VideoQuality,
    pub resolution: Resolution,
    pub bitrate_kbps: u32,
    pub framerate: f32,
    pub codec: String,
    pub profile: String,
}

#[derive(Debug, Clone)]
pub struct StreamQualityInfo {
    pub stream_id: String,
    pub source_quality: VideoQuality,
    pub source_resolution: Resolution,
    pub available_qualities: Vec<QualityProfile>,
    pub recommended_quality: VideoQuality,
    pub bandwidth_requirements: HashMap<VideoQuality, u32>,
    pub last_updated: DateTime<Utc>,
}

#[derive(Debug, Clone)]
pub struct ViewerQualityStats {
    pub viewer_id: String,
    pub current_quality: VideoQuality,
    pub bandwidth_estimate: u32,
    pub buffer_health: f32,
    pub quality_switches: u32,
    pub stall_count: u32,
    pub average_bitrate: u32,
}

pub struct QualityManager {
    config: QualityConfig,
    stream_qualities: Arc<RwLock<HashMap<String, StreamQualityInfo>>>,
    viewer_stats: Arc<RwLock<HashMap<String, ViewerQualityStats>>>,
    bandwidth_estimator: Arc<BandwidthEstimator>,
    quality_selector: Arc<QualitySelector>,
}

impl QualityManager {
    pub fn new(config: QualityConfig) -> Self {
        Self {
            config: config.clone(),
            stream_qualities: Arc::new(RwLock::new(HashMap::new())),
            viewer_stats: Arc::new(RwLock::new(HashMap::new())),
            bandwidth_estimator: Arc::new(BandwidthEstimator::new()),
            quality_selector: Arc::new(QualitySelector::new(config)),
        }
    }

    pub async fn initialize_stream(
        &self,
        stream_id: &str,
        source_resolution: Resolution,
        source_bitrate_kbps: u32,
    ) -> Result<Vec<QualityProfile>, QualityError> {
        let source_quality = self.resolution_to_quality(&source_resolution);
        
        // Generate available qualities based on source
        let available_qualities = self.generate_quality_ladder(
            source_quality,
            source_resolution,
            source_bitrate_kbps,
        )?;

        // Calculate bandwidth requirements
        let mut bandwidth_requirements = HashMap::new();
        for profile in &available_qualities {
            bandwidth_requirements.insert(profile.quality, profile.bandwidth);
        }

        let stream_info = StreamQualityInfo {
            stream_id: stream_id.to_string(),
            source_quality,
            source_resolution,
            available_qualities: available_qualities.clone(),
            recommended_quality: source_quality,
            bandwidth_requirements,
            last_updated: Utc::now(),
        };

        let mut qualities = self.stream_qualities.write().await;
        qualities.insert(stream_id.to_string(), stream_info);

        info!("Initialized stream {} with {} quality levels", stream_id, available_qualities.len());
        Ok(available_qualities)
    }

    fn generate_quality_ladder(
        &self,
        source_quality: VideoQuality,
        source_resolution: Resolution,
        source_bitrate_kbps: u32,
    ) -> Result<Vec<QualityProfile>, QualityError> {
        let mut profiles = Vec::new();

        for step in &self.config.quality_ladder {
            // Skip qualities higher than source
            if step.quality as u32 > source_quality as u32 {
                continue;
            }

            // Skip 4K/8K if not enabled
            if !self.config.enable_4k && (step.quality == VideoQuality::Q2160p || step.quality == VideoQuality::Q1440p) {
                continue;
            }
            if !self.config.enable_8k && step.quality == VideoQuality::Q4320p {
                continue;
            }

            // Calculate actual bitrate based on source
            let bitrate_ratio = step.bitrate_kbps as f32 / self.config.quality_ladder
                .iter()
                .find(|s| s.quality == source_quality)
                .map(|s| s.bitrate_kbps as f32)
                .unwrap_or(4300.0);

            let adjusted_bitrate = (source_bitrate_kbps as f32 * bitrate_ratio) as u32;

            profiles.push(QualityProfile {
                quality: step.quality,
                bandwidth: adjusted_bitrate * 1000, // Convert to bps
                resolution: step.resolution.clone(),
                framerate: step.framerate,
                codecs: self.get_codec_string(&step.codec, &step.profile),
            });
        }

        // Always add auto quality
        profiles.push(QualityProfile {
            quality: VideoQuality::Auto,
            bandwidth: 0, // Auto adapts
            resolution: source_resolution,
            framerate: 30.0,
            codecs: "avc1.640028,mp4a.40.2".to_string(),
        });

        if profiles.is_empty() {
            return Err(QualityError::InvalidConfiguration(
                "No valid quality profiles generated".to_string()
            ));
        }

        Ok(profiles)
    }

    fn get_codec_string(&self, video_codec: &str, profile: &str) -> String {
        let audio_codec = "mp4a.40.2"; // AAC-LC
        
        // Add HDR/DolbyVision info if enabled
        let video_codec_full = if self.config.enable_hdr && profile == "main10" {
            format!("{},hdr10", video_codec)
        } else if self.config.enable_dolby_vision {
            format!("{},dvh1", video_codec)
        } else {
            video_codec.to_string()
        };

        format!("{},{}", video_codec_full, audio_codec)
    }

    pub async fn get_available_qualities(
        &self,
        stream_id: &str,
    ) -> Result<Vec<QualityProfile>, QualityError> {
        let qualities = self.stream_qualities.read().await;
        
        qualities
            .get(stream_id)
            .map(|info| info.available_qualities.clone())
            .ok_or_else(|| QualityError::StreamNotFound(stream_id.to_string()))
    }

    pub async fn select_quality_for_viewer(
        &self,
        stream_id: &str,
        viewer_id: &str,
        bandwidth_bps: Option<u32>,
        buffer_level: Option<f32>,
    ) -> Result<VideoQuality, QualityError> {
        let qualities = self.stream_qualities.read().await;
        let stream_info = qualities
            .get(stream_id)
            .ok_or_else(|| QualityError::StreamNotFound(stream_id.to_string()))?;

        // Get or create viewer stats
        let mut viewer_stats_map = self.viewer_stats.write().await;
        let viewer_stats = viewer_stats_map
            .entry(viewer_id.to_string())
            .or_insert_with(|| ViewerQualityStats {
                viewer_id: viewer_id.to_string(),
                current_quality: VideoQuality::Auto,
                bandwidth_estimate: bandwidth_bps.unwrap_or(1_000_000),
                buffer_health: buffer_level.unwrap_or(1.0),
                quality_switches: 0,
                stall_count: 0,
                average_bitrate: 0,
            });

        // Update bandwidth estimate
        if let Some(bw) = bandwidth_bps {
            viewer_stats.bandwidth_estimate = self.bandwidth_estimator.update_estimate(
                &viewer_stats.bandwidth_estimate,
                bw,
            );
        }

        // Update buffer health
        if let Some(buffer) = buffer_level {
            viewer_stats.buffer_health = buffer;
        }

        // Select quality based on ABR algorithm
        let selected_quality = self.quality_selector.select_quality(
            &stream_info.available_qualities,
            viewer_stats.bandwidth_estimate,
            viewer_stats.buffer_health,
            viewer_stats.current_quality,
        )?;

        // Update stats if quality changed
        if selected_quality != viewer_stats.current_quality {
            viewer_stats.quality_switches += 1;
            viewer_stats.current_quality = selected_quality;
            
            debug!(
                "Quality switch for viewer {}: {:?} (bandwidth: {} bps, buffer: {:.2})",
                viewer_id, selected_quality, viewer_stats.bandwidth_estimate, viewer_stats.buffer_health
            );
        }

        Ok(selected_quality)
    }

    pub async fn report_viewer_stall(
        &self,
        viewer_id: &str,
        duration_ms: u32,
    ) -> Result<(), QualityError> {
        let mut viewer_stats = self.viewer_stats.write().await;
        
        if let Some(stats) = viewer_stats.get_mut(viewer_id) {
            stats.stall_count += 1;
            
            // Reduce quality preference after stalls
            if stats.stall_count > 2 {
                warn!("Multiple stalls detected for viewer {}, recommending lower quality", viewer_id);
            }
        }

        Ok(())
    }

    pub async fn get_stream_analytics(&self, stream_id: &str) -> Result<StreamAnalytics, QualityError> {
        let qualities = self.stream_qualities.read().await;
        let stream_info = qualities
            .get(stream_id)
            .ok_or_else(|| QualityError::StreamNotFound(stream_id.to_string()))?;

        let viewer_stats = self.viewer_stats.read().await;
        
        // Calculate quality distribution
        let mut quality_distribution = HashMap::new();
        let mut total_bandwidth = 0u64;
        let mut total_stalls = 0u32;
        
        for stats in viewer_stats.values() {
            *quality_distribution.entry(stats.current_quality).or_insert(0) += 1;
            total_bandwidth += stats.bandwidth_estimate as u64;
            total_stalls += stats.stall_count;
        }

        let viewer_count = viewer_stats.len();
        let average_bandwidth = if viewer_count > 0 {
            total_bandwidth / viewer_count as u64
        } else {
            0
        };

        Ok(StreamAnalytics {
            stream_id: stream_id.to_string(),
            viewer_count,
            quality_distribution,
            average_bandwidth: average_bandwidth as u32,
            total_stalls,
            available_qualities: stream_info.available_qualities.len(),
        })
    }

    fn resolution_to_quality(&self, resolution: &Resolution) -> VideoQuality {
        match (resolution.width, resolution.height) {
            (w, h) if w <= 256 && h <= 144 => VideoQuality::Q144p,
            (w, h) if w <= 426 && h <= 240 => VideoQuality::Q240p,
            (w, h) if w <= 640 && h <= 360 => VideoQuality::Q360p,
            (w, h) if w <= 854 && h <= 480 => VideoQuality::Q480p,
            (w, h) if w <= 1280 && h <= 720 => VideoQuality::Q720p,
            (w, h) if w <= 1920 && h <= 1080 => VideoQuality::Q1080p,
            (w, h) if w <= 2560 && h <= 1440 => VideoQuality::Q1440p,
            (w, h) if w <= 3840 && h <= 2160 => VideoQuality::Q2160p,
            (w, h) if w <= 7680 && h <= 4320 => VideoQuality::Q4320p,
            _ => VideoQuality::Q1080p,
        }
    }

    pub async fn cleanup_stream(&self, stream_id: &str) -> Result<(), QualityError> {
        let mut qualities = self.stream_qualities.write().await;
        qualities.remove(stream_id);
        
        // Also clean up any viewer stats for this stream
        // (In production, you'd want to track which viewers are watching which stream)
        
        info!("Cleaned up quality info for stream {}", stream_id);
        Ok(())
    }
}

impl Clone for QualityManager {
    fn clone(&self) -> Self {
        Self {
            config: self.config.clone(),
            stream_qualities: self.stream_qualities.clone(),
            viewer_stats: self.viewer_stats.clone(),
            bandwidth_estimator: self.bandwidth_estimator.clone(),
            quality_selector: self.quality_selector.clone(),
        }
    }
}

// Bandwidth estimation using exponential moving average
struct BandwidthEstimator;

impl BandwidthEstimator {
    fn new() -> Self {
        Self
    }

    fn update_estimate(&self, current_estimate: &u32, new_sample: u32) -> u32 {
        const ALPHA: f32 = 0.2; // Smoothing factor
        
        let weighted = (ALPHA * new_sample as f32) + ((1.0 - ALPHA) * *current_estimate as f32);
        weighted as u32
    }
}

// ABR (Adaptive Bitrate) quality selection algorithm
struct QualitySelector {
    config: QualityConfig,
}

impl QualitySelector {
    fn new(config: QualityConfig) -> Self {
        Self { config }
    }

    fn select_quality(
        &self,
        available_qualities: &[QualityProfile],
        bandwidth_bps: u32,
        buffer_health: f32,
        current_quality: VideoQuality,
    ) -> Result<VideoQuality, QualityError> {
        if !self.config.adaptive_bitrate_enabled {
            return Ok(current_quality);
        }

        // Buffer-based ABR algorithm
        let buffer_threshold_low = 0.5;
        let buffer_threshold_high = 1.5;
        
        // Safety margin for bandwidth (use 80% of estimated bandwidth)
        let safe_bandwidth = (bandwidth_bps as f32 * 0.8) as u32;

        // Find best quality for current conditions
        let mut best_quality = None;
        let mut best_bitrate = 0u32;

        for profile in available_qualities {
            if profile.quality == VideoQuality::Auto {
                continue;
            }

            let required_bandwidth = profile.bandwidth;

            // Check if we have enough bandwidth
            if required_bandwidth <= safe_bandwidth {
                // Prefer higher quality if buffer is healthy
                if buffer_health > buffer_threshold_high {
                    if required_bandwidth > best_bitrate {
                        best_quality = Some(profile.quality);
                        best_bitrate = required_bandwidth;
                    }
                } else if buffer_health > buffer_threshold_low {
                    // Maintain current quality if possible
                    if profile.quality == current_quality {
                        return Ok(current_quality);
                    }
                    if required_bandwidth > best_bitrate {
                        best_quality = Some(profile.quality);
                        best_bitrate = required_bandwidth;
                    }
                } else {
                    // Low buffer, prefer lower quality for faster recovery
                    if best_quality.is_none() || required_bandwidth < best_bitrate {
                        best_quality = Some(profile.quality);
                        best_bitrate = required_bandwidth;
                    }
                }
            }
        }

        best_quality.ok_or_else(|| {
            QualityError::QualityNotAvailable(current_quality)
        })
    }
}

#[derive(Debug, Clone, Serialize)]
pub struct StreamAnalytics {
    pub stream_id: String,
    pub viewer_count: usize,
    pub quality_distribution: HashMap<VideoQuality, usize>,
    pub average_bandwidth: u32,
    pub total_stalls: u32,
    pub available_qualities: usize,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_quality_ladder_generation() {
        let config = QualityConfig::default();
        let manager = QualityManager::new(config);

        let source_resolution = Resolution { width: 1920, height: 1080 };
        let profiles = manager.initialize_stream(
            "test-stream",
            source_resolution,
            4000, // 4 Mbps
        ).await.unwrap();

        // Should generate qualities up to 1080p plus auto
        assert!(profiles.len() > 1);
        assert!(profiles.iter().any(|p| p.quality == VideoQuality::Q1080p));
        assert!(profiles.iter().any(|p| p.quality == VideoQuality::Q720p));
        assert!(profiles.iter().any(|p| p.quality == VideoQuality::Auto));
    }

    #[tokio::test]
    async fn test_quality_selection() {
        let config = QualityConfig::default();
        let manager = QualityManager::new(config);

        let source_resolution = Resolution { width: 1920, height: 1080 };
        manager.initialize_stream(
            "test-stream",
            source_resolution,
            4000,
        ).await.unwrap();

        // Test quality selection with good bandwidth
        let quality = manager.select_quality_for_viewer(
            "test-stream",
            "viewer-1",
            Some(5_000_000), // 5 Mbps
            Some(2.0), // Good buffer
        ).await.unwrap();

        // Should select high quality with good conditions
        assert!(matches!(
            quality,
            VideoQuality::Q720p | VideoQuality::Q1080p
        ));
    }

    #[tokio::test]
    async fn test_bandwidth_estimation() {
        let estimator = BandwidthEstimator::new();
        
        let initial = 1_000_000;
        let updated = estimator.update_estimate(&initial, 2_000_000);
        
        // Should be weighted average
        assert!(updated > initial);
        assert!(updated < 2_000_000);
    }
}