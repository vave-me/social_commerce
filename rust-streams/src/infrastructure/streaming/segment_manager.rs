use std::collections::{HashMap, VecDeque};
use std::path::{Path, PathBuf};
use std::sync::Arc;
use tokio::sync::RwLock;
use chrono::{DateTime, Duration, Utc};
use bytes::Bytes;
use async_trait::async_trait;
use thiserror::Error;
use tracing::{info, warn, error, debug};
use tokio::fs;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use uuid::Uuid;

use crate::domain::value_objects::VideoQuality;
use super::manifest::{Segment, Part};

#[derive(Error, Debug)]
pub enum SegmentError {
    #[error("Segment not found: {0}")]
    NotFound(String),
    #[error("IO error: {0}")]
    IoError(#[from] std::io::Error),
    #[error("Invalid segment format: {0}")]
    InvalidFormat(String),
    #[error("Segment expired: {0}")]
    Expired(String),
    #[error("Storage limit exceeded")]
    StorageLimitExceeded,
    #[error("Invalid quality: {0}")]
    InvalidQuality(String),
}

#[derive(Debug, Clone)]
pub struct SegmentConfig {
    pub segment_duration: Duration,
    pub part_duration: Duration,
    pub retention_duration: Duration,
    pub max_segments_per_stream: usize,
    pub max_parts_per_segment: usize,
    pub storage_path: PathBuf,
    pub enable_compression: bool,
    pub enable_encryption: bool,
    pub max_storage_size_gb: u64,
}

impl Default for SegmentConfig {
    fn default() -> Self {
        Self {
            segment_duration: Duration::seconds(6),
            part_duration: Duration::milliseconds(200),
            retention_duration: Duration::hours(24),
            max_segments_per_stream: 100,
            max_parts_per_segment: 30,
            storage_path: PathBuf::from("/tmp/segments"),
            enable_compression: false,
            enable_encryption: false,
            max_storage_size_gb: 100,
        }
    }
}

#[derive(Debug, Clone)]
struct SegmentData {
    pub segment_id: String,
    pub stream_id: String,
    pub quality: VideoQuality,
    pub sequence: u64,
    pub duration: f64,
    pub size: usize,
    pub timestamp: DateTime<Utc>,
    pub file_path: PathBuf,
    pub parts: Vec<PartData>,
    pub discontinuity: bool,
    pub key_frame: bool,
}

#[derive(Debug, Clone)]
struct PartData {
    pub part_id: String,
    pub index: u64,
    pub duration: f64,
    pub size: usize,
    pub file_path: PathBuf,
    pub independent: bool,
}

pub struct SegmentManager {
    config: SegmentConfig,
    segments: Arc<RwLock<HashMap<String, VecDeque<SegmentData>>>>,
    parts_cache: Arc<RwLock<HashMap<String, PartData>>>,
    storage_stats: Arc<RwLock<StorageStats>>,
    cleanup_task: Option<tokio::task::JoinHandle<()>>,
}

#[derive(Debug, Default)]
struct StorageStats {
    total_size_bytes: u64,
    segment_count: usize,
    part_count: usize,
    last_cleanup: Option<DateTime<Utc>>,
}

impl SegmentManager {
    pub fn new(config: SegmentConfig) -> Self {
        let manager = Self {
            config: config.clone(),
            segments: Arc::new(RwLock::new(HashMap::new())),
            parts_cache: Arc::new(RwLock::new(HashMap::new())),
            storage_stats: Arc::new(RwLock::new(StorageStats::default())),
            cleanup_task: None,
        };

        // Start cleanup task
        let cleanup_manager = manager.clone();
        let cleanup_task = tokio::spawn(async move {
            cleanup_manager.cleanup_loop().await;
        });

        Self {
            cleanup_task: Some(cleanup_task),
            ..manager
        }
    }

    async fn cleanup_loop(&self) {
        let mut interval = tokio::time::interval(std::time::Duration::from_secs(60));
        
        loop {
            interval.tick().await;
            if let Err(e) = self.cleanup_expired_segments().await {
                error!("Failed to cleanup segments: {}", e);
            }
        }
    }

    async fn cleanup_expired_segments(&self) -> Result<(), SegmentError> {
        let now = Utc::now();
        let mut segments = self.segments.write().await;
        let mut stats = self.storage_stats.write().await;
        
        for (_, stream_segments) in segments.iter_mut() {
            stream_segments.retain(|segment| {
                let age = now.signed_duration_since(segment.timestamp);
                if age > self.config.retention_duration {
                    // Delete from disk
                    let path = segment.file_path.clone();
                    tokio::spawn(async move {
                        let _ = fs::remove_file(path).await;
                    });
                    
                    stats.total_size_bytes = stats.total_size_bytes.saturating_sub(segment.size as u64);
                    stats.segment_count = stats.segment_count.saturating_sub(1);
                    false
                } else {
                    true
                }
            });
        }
        
        stats.last_cleanup = Some(now);
        Ok(())
    }

    pub async fn add_segment(
        &self,
        stream_id: &str,
        quality: VideoQuality,
        sequence: u64,
        data: Bytes,
        duration: f64,
        discontinuity: bool,
    ) -> Result<String, SegmentError> {
        // Check storage limits
        let stats = self.storage_stats.read().await;
        if stats.total_size_bytes > self.config.max_storage_size_gb * 1024 * 1024 * 1024 {
            return Err(SegmentError::StorageLimitExceeded);
        }
        drop(stats);

        let segment_id = format!("{}-{}-{}", stream_id, quality as u32, sequence);
        let file_path = self.config.storage_path
            .join(stream_id)
            .join(format!("{}", quality as u32))
            .join(format!("segment-{}.ts", sequence));

        // Create directories
        if let Some(parent) = file_path.parent() {
            fs::create_dir_all(parent).await?;
        }

        // Write to disk
        let mut file = fs::File::create(&file_path).await?;
        file.write_all(&data).await?;
        file.sync_all().await?;

        let segment_data = SegmentData {
            segment_id: segment_id.clone(),
            stream_id: stream_id.to_string(),
            quality,
            sequence,
            duration,
            size: data.len(),
            timestamp: Utc::now(),
            file_path: file_path.clone(),
            parts: Vec::new(),
            discontinuity,
            key_frame: true,
        };

        // Store in memory
        let mut segments = self.segments.write().await;
        let stream_key = format!("{}-{}", stream_id, quality as u32);
        
        let stream_segments = segments.entry(stream_key.clone()).or_insert_with(VecDeque::new);
        
        // Enforce max segments limit
        while stream_segments.len() >= self.config.max_segments_per_stream {
            if let Some(old_segment) = stream_segments.pop_front() {
                // Delete old file
                let old_path = old_segment.file_path.clone();
                tokio::spawn(async move {
                    let _ = fs::remove_file(old_path).await;
                });
            }
        }
        
        stream_segments.push_back(segment_data);

        // Update stats
        let mut stats = self.storage_stats.write().await;
        stats.total_size_bytes += data.len() as u64;
        stats.segment_count += 1;

        info!("Added segment {} for stream {} quality {:?}", segment_id, stream_id, quality);
        Ok(segment_id)
    }

    pub async fn add_part(
        &self,
        stream_id: &str,
        quality: VideoQuality,
        segment_sequence: u64,
        part_index: u64,
        data: Bytes,
        duration: f64,
        independent: bool,
    ) -> Result<String, SegmentError> {
        let part_id = format!("{}-{}-{}-part-{}", stream_id, quality as u32, segment_sequence, part_index);
        let file_path = self.config.storage_path
            .join(stream_id)
            .join(format!("{}", quality as u32))
            .join(format!("part-{}-{}.ts", segment_sequence, part_index));

        // Create directories
        if let Some(parent) = file_path.parent() {
            fs::create_dir_all(parent).await?;
        }

        // Write to disk
        let mut file = fs::File::create(&file_path).await?;
        file.write_all(&data).await?;
        file.sync_all().await?;

        let part_data = PartData {
            part_id: part_id.clone(),
            index: part_index,
            duration,
            size: data.len(),
            file_path: file_path.clone(),
            independent,
        };

        // Store in cache
        let mut parts = self.parts_cache.write().await;
        parts.insert(part_id.clone(), part_data.clone());

        // Add to segment
        let mut segments = self.segments.write().await;
        let stream_key = format!("{}-{}", stream_id, quality as u32);
        
        if let Some(stream_segments) = segments.get_mut(&stream_key) {
            if let Some(segment) = stream_segments.iter_mut()
                .find(|s| s.sequence == segment_sequence) {
                
                // Enforce max parts limit
                if segment.parts.len() >= self.config.max_parts_per_segment {
                    segment.parts.remove(0);
                }
                
                segment.parts.push(part_data);
            }
        }

        // Update stats
        let mut stats = self.storage_stats.write().await;
        stats.total_size_bytes += data.len() as u64;
        stats.part_count += 1;

        debug!("Added part {} for segment {}", part_id, segment_sequence);
        Ok(part_id)
    }

    pub async fn get_segments(
        &self,
        stream_id: &str,
        quality: VideoQuality,
    ) -> Result<Vec<Segment>, SegmentError> {
        let segments = self.segments.read().await;
        let stream_key = format!("{}-{}", stream_id, quality as u32);
        
        if let Some(stream_segments) = segments.get(&stream_key) {
            let result: Vec<Segment> = stream_segments.iter().map(|s| Segment {
                sequence: s.sequence,
                duration: s.duration,
                uri: format!("/hls/{}/{}/segment-{}.ts", 
                    stream_id, 
                    quality_to_string(quality), 
                    s.sequence),
                timestamp: s.timestamp,
                discontinuity: s.discontinuity,
            }).collect();
            
            Ok(result)
        } else {
            Ok(Vec::new())
        }
    }

    pub async fn get_ll_segments(
        &self,
        stream_id: &str,
        quality: VideoQuality,
    ) -> Result<(Vec<Segment>, Vec<Part>), SegmentError> {
        let segments_lock = self.segments.read().await;
        let stream_key = format!("{}-{}", stream_id, quality as u32);
        
        if let Some(stream_segments) = segments_lock.get(&stream_key) {
            let segments: Vec<Segment> = stream_segments.iter().map(|s| Segment {
                sequence: s.sequence,
                duration: s.duration,
                uri: format!("/ll-hls/{}/{}/segment-{}.ts", 
                    stream_id, 
                    quality_to_string(quality), 
                    s.sequence),
                timestamp: s.timestamp,
                discontinuity: s.discontinuity,
            }).collect();
            
            let parts: Vec<Part> = stream_segments.iter()
                .flat_map(|s| s.parts.iter().map(|p| Part {
                    index: p.index,
                    duration: p.duration,
                    uri: format!("/ll-hls/{}/{}/part-{}.ts", 
                        stream_id, 
                        quality_to_string(quality), 
                        p.index),
                    independent: p.independent,
                }))
                .collect();
            
            Ok((segments, parts))
        } else {
            Ok((Vec::new(), Vec::new()))
        }
    }

    pub async fn get_segment(
        &self,
        stream_id: &str,
        quality: VideoQuality,
        segment_name: &str,
    ) -> Result<Bytes, SegmentError> {
        // Parse segment number from name (e.g., "segment-5.ts" -> 5)
        let sequence = segment_name
            .strip_prefix("segment-")
            .and_then(|s| s.strip_suffix(".ts"))
            .and_then(|s| s.parse::<u64>().ok())
            .ok_or_else(|| SegmentError::InvalidFormat(segment_name.to_string()))?;

        let segments = self.segments.read().await;
        let stream_key = format!("{}-{}", stream_id, quality as u32);
        
        if let Some(stream_segments) = segments.get(&stream_key) {
            if let Some(segment) = stream_segments.iter().find(|s| s.sequence == sequence) {
                // Read from disk
                let mut file = fs::File::open(&segment.file_path).await?;
                let mut buffer = Vec::new();
                file.read_to_end(&mut buffer).await?;
                return Ok(Bytes::from(buffer));
            }
        }
        
        Err(SegmentError::NotFound(segment_name.to_string()))
    }

    pub async fn get_part(
        &self,
        stream_id: &str,
        quality: VideoQuality,
        part_name: &str,
    ) -> Result<Bytes, SegmentError> {
        // Parse part number from name
        let part_index = part_name
            .strip_prefix("part-")
            .and_then(|s| s.strip_suffix(".ts"))
            .and_then(|s| s.parse::<u64>().ok())
            .ok_or_else(|| SegmentError::InvalidFormat(part_name.to_string()))?;

        let parts = self.parts_cache.read().await;
        let part_id = format!("{}-{}-part-{}", stream_id, quality as u32, part_index);
        
        if let Some(part) = parts.get(&part_id) {
            // Read from disk
            let mut file = fs::File::open(&part.file_path).await?;
            let mut buffer = Vec::new();
            file.read_to_end(&mut buffer).await?;
            return Ok(Bytes::from(buffer));
        }
        
        Err(SegmentError::NotFound(part_name.to_string()))
    }

    pub async fn delete_stream_segments(&self, stream_id: &str) -> Result<(), SegmentError> {
        let mut segments = self.segments.write().await;
        let mut stats = self.storage_stats.write().await;
        
        // Find all keys for this stream
        let keys_to_remove: Vec<String> = segments.keys()
            .filter(|k| k.starts_with(&format!("{}-", stream_id)))
            .cloned()
            .collect();
        
        for key in keys_to_remove {
            if let Some(stream_segments) = segments.remove(&key) {
                for segment in stream_segments {
                    // Delete from disk
                    let _ = fs::remove_file(&segment.file_path).await;
                    stats.total_size_bytes = stats.total_size_bytes.saturating_sub(segment.size as u64);
                    stats.segment_count = stats.segment_count.saturating_sub(1);
                }
            }
        }
        
        // Clean up directory
        let stream_path = self.config.storage_path.join(stream_id);
        let _ = fs::remove_dir_all(stream_path).await;
        
        info!("Deleted all segments for stream {}", stream_id);
        Ok(())
    }

    pub async fn get_storage_stats(&self) -> (u64, usize, usize) {
        let stats = self.storage_stats.read().await;
        (stats.total_size_bytes, stats.segment_count, stats.part_count)
    }
}

impl Clone for SegmentManager {
    fn clone(&self) -> Self {
        Self {
            config: self.config.clone(),
            segments: self.segments.clone(),
            parts_cache: self.parts_cache.clone(),
            storage_stats: self.storage_stats.clone(),
            cleanup_task: None, // Don't clone the cleanup task
        }
    }
}

impl Drop for SegmentManager {
    fn drop(&mut self) {
        if let Some(task) = self.cleanup_task.take() {
            task.abort();
        }
    }
}

fn quality_to_string(quality: VideoQuality) -> &'static str {
    match quality {
        VideoQuality::Q144p => "144p",
        VideoQuality::Q240p => "240p",
        VideoQuality::Q360p => "360p",
        VideoQuality::Q480p => "480p",
        VideoQuality::Q720p => "720p",
        VideoQuality::Q1080p => "1080p",
        VideoQuality::Q1440p => "1440p",
        VideoQuality::Q2160p => "2160p",
        VideoQuality::Q4320p => "4320p",
        VideoQuality::Auto => "auto",
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use tempfile::tempdir;

    #[tokio::test]
    async fn test_add_and_get_segment() {
        let temp_dir = tempdir().unwrap();
        let config = SegmentConfig {
            storage_path: temp_dir.path().to_path_buf(),
            ..Default::default()
        };
        
        let manager = SegmentManager::new(config);
        
        // Add a segment
        let data = Bytes::from(vec![0u8; 1024]);
        let segment_id = manager.add_segment(
            "test-stream",
            VideoQuality::Q720p,
            1,
            data.clone(),
            6.0,
            false,
        ).await.unwrap();
        
        // Get segments
        let segments = manager.get_segments("test-stream", VideoQuality::Q720p).await.unwrap();
        assert_eq!(segments.len(), 1);
        assert_eq!(segments[0].sequence, 1);
        
        // Get segment data
        let retrieved = manager.get_segment(
            "test-stream",
            VideoQuality::Q720p,
            "segment-1.ts",
        ).await.unwrap();
        
        assert_eq!(retrieved.len(), 1024);
    }

    #[tokio::test]
    async fn test_segment_retention_limit() {
        let temp_dir = tempdir().unwrap();
        let config = SegmentConfig {
            storage_path: temp_dir.path().to_path_buf(),
            max_segments_per_stream: 3,
            ..Default::default()
        };
        
        let manager = SegmentManager::new(config);
        
        // Add 5 segments (should only keep last 3)
        for i in 1..=5 {
            let data = Bytes::from(vec![0u8; 100]);
            manager.add_segment(
                "test-stream",
                VideoQuality::Q720p,
                i,
                data,
                6.0,
                false,
            ).await.unwrap();
        }
        
        // Should only have 3 segments
        let segments = manager.get_segments("test-stream", VideoQuality::Q720p).await.unwrap();
        assert_eq!(segments.len(), 3);
        assert_eq!(segments[0].sequence, 3); // Oldest should be 3
        assert_eq!(segments[2].sequence, 5); // Newest should be 5
    }
}