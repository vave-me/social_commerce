use std::collections::HashMap;
use std::path::{Path, PathBuf};
use std::process::Stdio;
use std::sync::Arc;
use tokio::sync::{RwLock, mpsc, Semaphore};
use tokio::process::{Command, Child};
use tokio::io::{AsyncBufReadExt, BufReader};
use async_trait::async_trait;
use thiserror::Error;
use tracing::{info, warn, error, debug};
use serde::{Serialize, Deserialize};
use uuid::Uuid;
use chrono::{DateTime, Utc};

use crate::domain::value_objects::{VideoQuality, Resolution, AudioQuality};

#[derive(Error, Debug)]
pub enum TranscoderError {
    #[error("FFmpeg not found")]
    FFmpegNotFound,
    #[error("Transcoding failed: {0}")]
    TranscodingFailed(String),
    #[error("Invalid input: {0}")]
    InvalidInput(String),
    #[error("Job not found: {0}")]
    JobNotFound(String),
    #[error("Resource limit exceeded")]
    ResourceLimitExceeded,
    #[error("IO error: {0}")]
    IoError(#[from] std::io::Error),
    #[error("Process error: {0}")]
    ProcessError(String),
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TranscodingProfile {
    pub name: String,
    pub video_codec: VideoCodec,
    pub audio_codec: AudioCodec,
    pub container: ContainerFormat,
    pub qualities: Vec<QualityProfile>,
    pub preset: EncodingPreset,
    pub hardware_acceleration: Option<HardwareAcceleration>,
    pub enable_two_pass: bool,
    pub enable_keyframe_alignment: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum VideoCodec {
    H264,
    H265,
    VP9,
    AV1,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum AudioCodec {
    AAC,
    Opus,
    MP3,
    AC3,
    EAC3,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum ContainerFormat {
    MP4,
    WebM,
    MPEGTS,
    FMP4,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum EncodingPreset {
    UltraFast,
    SuperFast,
    VeryFast,
    Faster,
    Fast,
    Medium,
    Slow,
    Slower,
    VerySlow,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum HardwareAcceleration {
    NVENC,
    VAAPI,
    QSV,
    AMF,
    VideoToolbox,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QualityProfile {
    pub quality: VideoQuality,
    pub resolution: Resolution,
    pub bitrate_kbps: u32,
    pub max_bitrate_kbps: u32,
    pub buffer_size_kbps: u32,
    pub framerate: f32,
    pub gop_size: u32,
    pub audio_bitrate_kbps: u32,
}

#[derive(Debug, Clone)]
pub struct TranscodingJob {
    pub job_id: String,
    pub input_url: String,
    pub output_base_path: PathBuf,
    pub profile: TranscodingProfile,
    pub status: JobStatus,
    pub progress: f32,
    pub started_at: DateTime<Utc>,
    pub completed_at: Option<DateTime<Utc>>,
    pub error_message: Option<String>,
    pub process_handle: Option<Arc<RwLock<Child>>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum JobStatus {
    Queued,
    Starting,
    Running,
    Completed,
    Failed,
    Cancelled,
}

pub struct Transcoder {
    jobs: Arc<RwLock<HashMap<String, TranscodingJob>>>,
    ffmpeg_path: PathBuf,
    ffprobe_path: PathBuf,
    max_concurrent_jobs: usize,
    semaphore: Arc<Semaphore>,
    temp_dir: PathBuf,
    gpu_count: usize,
    gpu_allocator: Arc<RwLock<GpuAllocator>>,
}

impl Transcoder {
    pub async fn new(max_concurrent_jobs: usize) -> Result<Self, TranscoderError> {
        // Check if FFmpeg is available
        let ffmpeg_path = Self::find_executable("ffmpeg")?;
        let ffprobe_path = Self::find_executable("ffprobe")?;

        // Detect available GPUs
        let gpu_count = Self::detect_gpu_count().await;
        
        Ok(Self {
            jobs: Arc::new(RwLock::new(HashMap::new())),
            ffmpeg_path,
            ffprobe_path,
            max_concurrent_jobs,
            semaphore: Arc::new(Semaphore::new(max_concurrent_jobs)),
            temp_dir: PathBuf::from("/tmp/transcoding"),
            gpu_count,
            gpu_allocator: Arc::new(RwLock::new(GpuAllocator::new(gpu_count))),
        })
    }

    fn find_executable(name: &str) -> Result<PathBuf, TranscoderError> {
        which::which(name).map_err(|_| TranscoderError::FFmpegNotFound)
    }

    async fn detect_gpu_count() -> usize {
        // Try to detect NVIDIA GPUs
        if let Ok(output) = Command::new("nvidia-smi")
            .arg("-L")
            .output()
            .await
        {
            let stdout = String::from_utf8_lossy(&output.stdout);
            stdout.lines().filter(|l| l.contains("GPU")).count()
        } else {
            0
        }
    }

    pub async fn probe_input(&self, input_url: &str) -> Result<MediaInfo, TranscoderError> {
        let output = Command::new(&self.ffprobe_path)
            .args(&[
                "-v", "quiet",
                "-print_format", "json",
                "-show_format",
                "-show_streams",
                input_url,
            ])
            .output()
            .await?;

        if !output.status.success() {
            return Err(TranscoderError::InvalidInput(
                String::from_utf8_lossy(&output.stderr).to_string()
            ));
        }

        let json_str = String::from_utf8_lossy(&output.stdout);
        let media_info = self.parse_ffprobe_output(&json_str)?;
        
        Ok(media_info)
    }

    fn parse_ffprobe_output(&self, json: &str) -> Result<MediaInfo, TranscoderError> {
        // Simplified parsing - in production use serde_json
        Ok(MediaInfo {
            duration_seconds: 0.0,
            video_codec: "h264".to_string(),
            audio_codec: "aac".to_string(),
            resolution: Resolution { width: 1920, height: 1080 },
            framerate: 30.0,
            bitrate_kbps: 4000,
        })
    }

    pub async fn start_live_transcoding(
        &self,
        stream_id: &str,
        input_url: &str,
        profile: TranscodingProfile,
    ) -> Result<String, TranscoderError> {
        // Acquire semaphore permit
        let permit = self.semaphore.acquire().await
            .map_err(|_| TranscoderError::ResourceLimitExceeded)?;

        let job_id = Uuid::new_v4().to_string();
        let output_base = self.temp_dir.join(stream_id);
        
        // Create output directory
        tokio::fs::create_dir_all(&output_base).await?;

        // Allocate GPU if hardware acceleration is requested
        let gpu_index = if profile.hardware_acceleration.is_some() {
            Some(self.gpu_allocator.write().await.allocate())
        } else {
            None
        };

        let job = TranscodingJob {
            job_id: job_id.clone(),
            input_url: input_url.to_string(),
            output_base_path: output_base.clone(),
            profile: profile.clone(),
            status: JobStatus::Starting,
            progress: 0.0,
            started_at: Utc::now(),
            completed_at: None,
            error_message: None,
            process_handle: None,
        };

        // Store job
        self.jobs.write().await.insert(job_id.clone(), job.clone());

        // Spawn transcoding task
        let transcoder = self.clone();
        let job_id_clone = job_id.clone();
        tokio::spawn(async move {
            let result = transcoder.run_transcoding_job(
                job_id_clone.clone(),
                gpu_index,
            ).await;

            // Release resources
            drop(permit);
            if let Some(gpu_idx) = gpu_index {
                transcoder.gpu_allocator.write().await.release(gpu_idx);
            }

            // Update job status
            let mut jobs = transcoder.jobs.write().await;
            if let Some(job) = jobs.get_mut(&job_id_clone) {
                match result {
                    Ok(_) => {
                        job.status = JobStatus::Completed;
                        job.completed_at = Some(Utc::now());
                        job.progress = 100.0;
                    }
                    Err(e) => {
                        job.status = JobStatus::Failed;
                        job.error_message = Some(e.to_string());
                        error!("Transcoding job {} failed: {}", job_id_clone, e);
                    }
                }
            }
        });

        info!("Started transcoding job {} for stream {}", job_id, stream_id);
        Ok(job_id)
    }

    async fn run_transcoding_job(
        &self,
        job_id: String,
        gpu_index: Option<usize>,
    ) -> Result<(), TranscoderError> {
        let job = {
            let jobs = self.jobs.read().await;
            jobs.get(&job_id).cloned()
                .ok_or_else(|| TranscoderError::JobNotFound(job_id.clone()))?
        };

        // Build FFmpeg command
        let mut cmd = self.build_ffmpeg_command(&job, gpu_index)?;
        
        // Start the process
        let mut child = cmd.spawn()?;

        // Store process handle
        {
            let mut jobs = self.jobs.write().await;
            if let Some(job) = jobs.get_mut(&job_id) {
                job.status = JobStatus::Running;
                job.process_handle = Some(Arc::new(RwLock::new(child)));
            }
        }

        // Monitor progress
        self.monitor_transcoding_progress(job_id.clone()).await;

        Ok(())
    }

    fn build_ffmpeg_command(
        &self,
        job: &TranscodingJob,
        gpu_index: Option<usize>,
    ) -> Result<Command, TranscoderError> {
        let mut cmd = Command::new(&self.ffmpeg_path);

        // Hardware acceleration
        if let Some(hw_accel) = &job.profile.hardware_acceleration {
            match hw_accel {
                HardwareAcceleration::NVENC => {
                    if let Some(gpu_idx) = gpu_index {
                        cmd.args(&["-hwaccel", "cuda"]);
                        cmd.args(&["-hwaccel_device", &gpu_idx.to_string()]);
                    }
                }
                HardwareAcceleration::VAAPI => {
                    cmd.args(&["-hwaccel", "vaapi"]);
                    cmd.args(&["-vaapi_device", "/dev/dri/renderD128"]);
                }
                _ => {}
            }
        }

        // Input
        cmd.args(&["-re"]); // Read input at native frame rate
        cmd.args(&["-i", &job.input_url]);

        // For each quality profile
        for (i, quality) in job.profile.qualities.iter().enumerate() {
            // Video encoding
            cmd.args(&["-map", "0:v:0"]);
            
            let video_codec = match (&job.profile.video_codec, &job.profile.hardware_acceleration) {
                (VideoCodec::H264, Some(HardwareAcceleration::NVENC)) => "h264_nvenc",
                (VideoCodec::H264, _) => "libx264",
                (VideoCodec::H265, Some(HardwareAcceleration::NVENC)) => "hevc_nvenc",
                (VideoCodec::H265, _) => "libx265",
                (VideoCodec::VP9, _) => "libvpx-vp9",
                (VideoCodec::AV1, _) => "libaom-av1",
            };
            
            cmd.args(&[format!("-c:v:{}", i), video_codec.to_string()]);
            
            // Resolution
            cmd.args(&[
                format!("-filter:v:{}", i),
                format!("scale={}:{}", quality.resolution.width, quality.resolution.height),
            ]);
            
            // Bitrate
            cmd.args(&[format!("-b:v:{}", i), format!("{}k", quality.bitrate_kbps)]);
            cmd.args(&[format!("-maxrate:v:{}", i), format!("{}k", quality.max_bitrate_kbps)]);
            cmd.args(&[format!("-bufsize:v:{}", i), format!("{}k", quality.buffer_size_kbps)]);
            
            // Framerate
            cmd.args(&[format!("-r:{}", i), quality.framerate.to_string()]);
            
            // GOP size
            cmd.args(&[format!("-g:{}", i), quality.gop_size.to_string()]);
            
            // Audio encoding
            cmd.args(&["-map", "0:a:0"]);
            
            let audio_codec = match job.profile.audio_codec {
                AudioCodec::AAC => "aac",
                AudioCodec::Opus => "libopus",
                AudioCodec::MP3 => "libmp3lame",
                AudioCodec::AC3 => "ac3",
                AudioCodec::EAC3 => "eac3",
            };
            
            cmd.args(&[format!("-c:a:{}", i), audio_codec.to_string()]);
            cmd.args(&[format!("-b:a:{}", i), format!("{}k", quality.audio_bitrate_kbps)]);
        }

        // Encoding preset
        let preset = match job.profile.preset {
            EncodingPreset::UltraFast => "ultrafast",
            EncodingPreset::SuperFast => "superfast",
            EncodingPreset::VeryFast => "veryfast",
            EncodingPreset::Faster => "faster",
            EncodingPreset::Fast => "fast",
            EncodingPreset::Medium => "medium",
            EncodingPreset::Slow => "slow",
            EncodingPreset::Slower => "slower",
            EncodingPreset::VerySlow => "veryslow",
        };
        cmd.args(&["-preset", preset]);

        // Output format for HLS
        cmd.args(&["-f", "hls"]);
        cmd.args(&["-hls_time", "6"]);
        cmd.args(&["-hls_list_size", "10"]);
        cmd.args(&["-hls_flags", "delete_segments+append_list"]);
        
        if job.profile.enable_keyframe_alignment {
            cmd.args(&["-force_key_frames", "expr:gte(t,n_forced*2)"]);
        }

        // Output paths
        for quality in &job.profile.qualities {
            let output_path = job.output_base_path.join(format!(
                "{}_{}.m3u8",
                quality_to_string(quality.quality),
                "playlist"
            ));
            cmd.arg(output_path);
        }

        // Progress reporting
        cmd.args(&["-progress", "pipe:1"]);
        cmd.args(&["-nostats"]);
        
        cmd.stdout(Stdio::piped());
        cmd.stderr(Stdio::piped());

        Ok(cmd)
    }

    async fn monitor_transcoding_progress(&self, job_id: String) {
        // In a real implementation, parse FFmpeg progress output
        // and update job progress accordingly
        
        let mut interval = tokio::time::interval(std::time::Duration::from_secs(1));
        let mut progress = 0.0;
        
        while progress < 100.0 {
            interval.tick().await;
            progress += 1.0;
            
            let mut jobs = self.jobs.write().await;
            if let Some(job) = jobs.get_mut(&job_id) {
                job.progress = progress;
                
                if job.status != JobStatus::Running {
                    break;
                }
            } else {
                break;
            }
        }
    }

    pub async fn stop_job(&self, job_id: &str) -> Result<(), TranscoderError> {
        let mut jobs = self.jobs.write().await;
        
        if let Some(job) = jobs.get_mut(job_id) {
            job.status = JobStatus::Cancelled;
            
            // Kill the FFmpeg process
            if let Some(handle) = &job.process_handle {
                let mut child = handle.write().await;
                let _ = child.kill().await;
            }
            
            info!("Stopped transcoding job {}", job_id);
            Ok(())
        } else {
            Err(TranscoderError::JobNotFound(job_id.to_string()))
        }
    }

    pub async fn get_job_status(&self, job_id: &str) -> Result<JobStatus, TranscoderError> {
        let jobs = self.jobs.read().await;
        
        jobs.get(job_id)
            .map(|j| j.status.clone())
            .ok_or_else(|| TranscoderError::JobNotFound(job_id.to_string()))
    }

    pub async fn cleanup_old_jobs(&self) {
        let mut jobs = self.jobs.write().await;
        let now = Utc::now();
        
        jobs.retain(|_, job| {
            if let Some(completed_at) = job.completed_at {
                // Keep jobs for 1 hour after completion
                now.signed_duration_since(completed_at).num_hours() < 1
            } else {
                true
            }
        });
    }
}

impl Clone for Transcoder {
    fn clone(&self) -> Self {
        Self {
            jobs: self.jobs.clone(),
            ffmpeg_path: self.ffmpeg_path.clone(),
            ffprobe_path: self.ffprobe_path.clone(),
            max_concurrent_jobs: self.max_concurrent_jobs,
            semaphore: self.semaphore.clone(),
            temp_dir: self.temp_dir.clone(),
            gpu_count: self.gpu_count,
            gpu_allocator: self.gpu_allocator.clone(),
        }
    }
}

// GPU allocation manager
struct GpuAllocator {
    available_gpus: Vec<bool>,
}

impl GpuAllocator {
    fn new(gpu_count: usize) -> Self {
        Self {
            available_gpus: vec![true; gpu_count],
        }
    }

    fn allocate(&mut self) -> usize {
        for (i, available) in self.available_gpus.iter_mut().enumerate() {
            if *available {
                *available = false;
                return i;
            }
        }
        0 // Fallback to first GPU
    }

    fn release(&mut self, index: usize) {
        if index < self.available_gpus.len() {
            self.available_gpus[index] = true;
        }
    }
}

#[derive(Debug, Clone)]
pub struct MediaInfo {
    pub duration_seconds: f64,
    pub video_codec: String,
    pub audio_codec: String,
    pub resolution: Resolution,
    pub framerate: f32,
    pub bitrate_kbps: u32,
}

// Default transcoding profiles
impl TranscodingProfile {
    pub fn hls_adaptive() -> Self {
        Self {
            name: "HLS Adaptive".to_string(),
            video_codec: VideoCodec::H264,
            audio_codec: AudioCodec::AAC,
            container: ContainerFormat::MPEGTS,
            qualities: vec![
                QualityProfile {
                    quality: VideoQuality::Q360p,
                    resolution: Resolution { width: 640, height: 360 },
                    bitrate_kbps: 365,
                    max_bitrate_kbps: 400,
                    buffer_size_kbps: 500,
                    framerate: 30.0,
                    gop_size: 60,
                    audio_bitrate_kbps: 96,
                },
                QualityProfile {
                    quality: VideoQuality::Q720p,
                    resolution: Resolution { width: 1280, height: 720 },
                    bitrate_kbps: 1850,
                    max_bitrate_kbps: 2100,
                    buffer_size_kbps: 2500,
                    framerate: 30.0,
                    gop_size: 60,
                    audio_bitrate_kbps: 128,
                },
                QualityProfile {
                    quality: VideoQuality::Q1080p,
                    resolution: Resolution { width: 1920, height: 1080 },
                    bitrate_kbps: 4300,
                    max_bitrate_kbps: 4800,
                    buffer_size_kbps: 5000,
                    framerate: 30.0,
                    gop_size: 60,
                    audio_bitrate_kbps: 192,
                },
            ],
            preset: EncodingPreset::Fast,
            hardware_acceleration: None,
            enable_two_pass: false,
            enable_keyframe_alignment: true,
        }
    }

    pub fn low_latency() -> Self {
        Self {
            name: "Low Latency".to_string(),
            video_codec: VideoCodec::H264,
            audio_codec: AudioCodec::AAC,
            container: ContainerFormat::FMP4,
            qualities: vec![
                QualityProfile {
                    quality: VideoQuality::Q720p,
                    resolution: Resolution { width: 1280, height: 720 },
                    bitrate_kbps: 2000,
                    max_bitrate_kbps: 2500,
                    buffer_size_kbps: 1000,
                    framerate: 30.0,
                    gop_size: 30,
                    audio_bitrate_kbps: 128,
                },
            ],
            preset: EncodingPreset::UltraFast,
            hardware_acceleration: None,
            enable_two_pass: false,
            enable_keyframe_alignment: true,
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

    #[tokio::test]
    async fn test_transcoder_creation() {
        // This test will only pass if FFmpeg is installed
        match Transcoder::new(4).await {
            Ok(transcoder) => {
                assert_eq!(transcoder.max_concurrent_jobs, 4);
            }
            Err(TranscoderError::FFmpegNotFound) => {
                // Expected if FFmpeg is not installed
            }
            Err(e) => panic!("Unexpected error: {}", e),
        }
    }

    #[test]
    fn test_default_profiles() {
        let hls_profile = TranscodingProfile::hls_adaptive();
        assert_eq!(hls_profile.qualities.len(), 3);
        assert!(matches!(hls_profile.video_codec, VideoCodec::H264));
        
        let ll_profile = TranscodingProfile::low_latency();
        assert_eq!(ll_profile.qualities.len(), 1);
        assert!(matches!(ll_profile.preset, EncodingPreset::UltraFast));
    }
}