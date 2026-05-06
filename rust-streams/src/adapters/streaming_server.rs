use async_trait::async_trait;
use reqwest::Client;
use serde::{Deserialize, Serialize};
use std::time::Duration;
use uuid::Uuid;
use anyhow::Result;
use tracing::{info, warn, error};

use crate::domain::{
    value_objects::{StreamProtocol, Resolution},
    events::StreamingConfig,
};

#[async_trait]
pub trait StreamingServerAdapter: Send + Sync {
    async fn create_stream(&self, config: &StreamCreateRequest) -> Result<StreamCreateResponse>;
    async fn start_stream(&self, stream_id: &str) -> Result<()>;
    async fn stop_stream(&self, stream_id: &str) -> Result<()>;
    async fn get_stream_status(&self, stream_id: &str) -> Result<StreamStatus>;
    async fn update_stream_config(&self, stream_id: &str, config: &StreamingConfig) -> Result<()>;
    async fn get_stream_metrics(&self, stream_id: &str) -> Result<StreamMetrics>;
    async fn enable_recording(&self, stream_id: &str, path: &str) -> Result<()>;
    async fn disable_recording(&self, stream_id: &str) -> Result<String>; // Returns recording path
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamCreateRequest {
    pub stream_id: Uuid,
    pub title: String,
    pub ingest_protocol: StreamProtocol,
    pub output_protocols: Vec<StreamProtocol>,
    pub bitrates: Vec<u32>,
    pub resolutions: Vec<Resolution>,
    pub keyframe_interval: u32,
    pub segment_duration: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamCreateResponse {
    pub stream_key: String,
    pub ingest_url: String,
    pub playback_urls: Vec<PlaybackUrl>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PlaybackUrl {
    pub protocol: StreamProtocol,
    pub url: String,
    pub cdn_url: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamStatus {
    pub is_active: bool,
    pub is_healthy: bool,
    pub current_bitrate: u32,
    pub current_fps: f32,
    pub dropped_frames: u32,
    pub connection_count: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamMetrics {
    pub bitrate: u32,
    pub fps: f32,
    pub resolution: Resolution,
    pub keyframe_interval: f32,
    pub audio_bitrate: u32,
    pub audio_sample_rate: u32,
    pub dropped_frames: u32,
    pub network_latency_ms: u32,
    pub buffer_size_bytes: u64,
    pub total_bytes_sent: u64,
    pub total_bytes_received: u64,
}

pub struct WowzaStreamingAdapter {
    client: Client,
    base_url: String,
    api_key: String,
    application_name: String,
}

impl WowzaStreamingAdapter {
    pub fn new(base_url: String, api_key: String, application_name: String) -> Self {
        let client = Client::builder()
            .timeout(Duration::from_secs(30))
            .connect_timeout(Duration::from_secs(10))
            .build()
            .expect("Failed to create HTTP client");

        Self {
            client,
            base_url,
            api_key,
            application_name,
        }
    }

    async fn make_request<T: for<'de> Deserialize<'de>>(
        &self,
        method: reqwest::Method,
        path: &str,
        body: Option<serde_json::Value>,
    ) -> Result<T> {
        let url = format!("{}/{}", self.base_url, path);
        
        let mut request = self.client
            .request(method, &url)
            .header("Authorization", format!("Bearer {}", self.api_key))
            .header("Content-Type", "application/json");

        if let Some(body) = body {
            request = request.json(&body);
        }

        let response = request.send().await?;
        
        if !response.status().is_success() {
            let status = response.status();
            let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
            error!("Streaming server error: {} - {}", status, error_text);
            anyhow::bail!("Streaming server error: {} - {}", status, error_text);
        }

        let result = response.json::<T>().await?;
        Ok(result)
    }
}

#[async_trait]
impl StreamingServerAdapter for WowzaStreamingAdapter {
    async fn create_stream(&self, config: &StreamCreateRequest) -> Result<StreamCreateResponse> {
        info!("Creating stream: {}", config.stream_id);
        
        let stream_name = format!("stream_{}", config.stream_id);
        
        // Create stream configuration
        let mut transcoders = Vec::new();
        for (i, bitrate) in config.bitrates.iter().enumerate() {
            let resolution = config.resolutions.get(i)
                .unwrap_or(&config.resolutions[0]);
            
            transcoders.push(serde_json::json!({
                "name": format!("{}p_{}", resolution.height, bitrate),
                "width": resolution.width,
                "height": resolution.height,
                "videoBitrate": bitrate,
                "audioBitrate": 128000,
                "profile": "main",
                "keyFrameInterval": config.keyframe_interval,
            }));
        }

        let body = serde_json::json!({
            "name": stream_name,
            "streamName": stream_name,
            "application": self.application_name,
            "transcoder": {
                "enable": true,
                "templates": transcoders,
            },
            "recording": {
                "enable": false,
                "format": "mp4",
            },
            "dvr": {
                "enable": true,
                "windowDuration": 7200, // 2 hours
            },
        });

        let response: serde_json::Value = self.make_request(
            reqwest::Method::POST,
            "v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/streamfiles",
            Some(body),
        ).await?;

        let stream_key = Uuid::new_v4().to_string();
        let ingest_url = match config.ingest_protocol {
            StreamProtocol::RTMP => {
                format!("rtmp://{}/live/{}", self.base_url.replace("https://", "").replace("http://", ""), stream_key)
            }
            StreamProtocol::SRT => {
                format!("srt://{}:9998?streamid={}", self.base_url.replace("https://", "").replace("http://", ""), stream_key)
            }
            _ => anyhow::bail!("Unsupported ingest protocol: {:?}", config.ingest_protocol),
        };

        let mut playback_urls = Vec::new();
        for protocol in &config.output_protocols {
            let url = match protocol {
                StreamProtocol::HLS => {
                    format!("https://{}/live/{}/playlist.m3u8", self.base_url.replace("https://", "").replace("http://", ""), stream_name)
                }
                StreamProtocol::DASH => {
                    format!("https://{}/live/{}/manifest.mpd", self.base_url.replace("https://", "").replace("http://", ""), stream_name)
                }
                _ => continue,
            };

            playback_urls.push(PlaybackUrl {
                protocol: protocol.clone(),
                url: url.clone(),
                cdn_url: Some(format!("https://cdn.example.com/{}", stream_name)),
            });
        }

        Ok(StreamCreateResponse {
            stream_key,
            ingest_url,
            playback_urls,
        })
    }

    async fn start_stream(&self, stream_id: &str) -> Result<()> {
        info!("Starting stream: {}", stream_id);
        
        let stream_name = format!("stream_{}", stream_id);
        let body = serde_json::json!({
            "action": "start",
        });

        let _: serde_json::Value = self.make_request(
            reqwest::Method::PUT,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/instances/_definst_/incomingstreams/{}", stream_name),
            Some(body),
        ).await?;

        Ok(())
    }

    async fn stop_stream(&self, stream_id: &str) -> Result<()> {
        info!("Stopping stream: {}", stream_id);
        
        let stream_name = format!("stream_{}", stream_id);
        let body = serde_json::json!({
            "action": "stop",
        });

        let _: serde_json::Value = self.make_request(
            reqwest::Method::PUT,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/instances/_definst_/incomingstreams/{}", stream_name),
            Some(body),
        ).await?;

        Ok(())
    }

    async fn get_stream_status(&self, stream_id: &str) -> Result<StreamStatus> {
        let stream_name = format!("stream_{}", stream_id);
        
        let response: serde_json::Value = self.make_request(
            reqwest::Method::GET,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/instances/_definst_/incomingstreams/{}", stream_name),
            None,
        ).await?;

        Ok(StreamStatus {
            is_active: response["isConnected"].as_bool().unwrap_or(false),
            is_healthy: response["isHealthy"].as_bool().unwrap_or(false),
            current_bitrate: response["videoBitrate"].as_u64().unwrap_or(0) as u32,
            current_fps: response["videoFrameRate"].as_f64().unwrap_or(0.0) as f32,
            dropped_frames: response["videoLossPacketCount"].as_u64().unwrap_or(0) as u32,
            connection_count: response["connectionCount"].as_u64().unwrap_or(0) as u32,
        })
    }

    async fn update_stream_config(&self, stream_id: &str, config: &StreamingConfig) -> Result<()> {
        info!("Updating stream config: {}", stream_id);
        
        let stream_name = format!("stream_{}", stream_id);
        
        let mut transcoders = Vec::new();
        for (i, bitrate) in config.bitrates.iter().enumerate() {
            let resolution = config.resolutions.get(i)
                .unwrap_or(&config.resolutions[0]);
            
            transcoders.push(serde_json::json!({
                "name": format!("{}p_{}", resolution.height, bitrate),
                "width": resolution.width,
                "height": resolution.height,
                "videoBitrate": bitrate,
                "keyFrameInterval": config.keyframe_interval,
            }));
        }

        let body = serde_json::json!({
            "transcoder": {
                "templates": transcoders,
            },
        });

        let _: serde_json::Value = self.make_request(
            reqwest::Method::PUT,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/streamfiles/{}", stream_name),
            Some(body),
        ).await?;

        Ok(())
    }

    async fn get_stream_metrics(&self, stream_id: &str) -> Result<StreamMetrics> {
        let stream_name = format!("stream_{}", stream_id);
        
        let response: serde_json::Value = self.make_request(
            reqwest::Method::GET,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/instances/_definst_/incomingstreams/{}/monitoring/current", stream_name),
            None,
        ).await?;

        Ok(StreamMetrics {
            bitrate: response["videoBitrate"].as_u64().unwrap_or(0) as u32,
            fps: response["videoFrameRate"].as_f64().unwrap_or(0.0) as f32,
            resolution: Resolution {
                width: response["videoWidth"].as_u64().unwrap_or(0) as u32,
                height: response["videoHeight"].as_u64().unwrap_or(0) as u32,
            },
            keyframe_interval: response["videoKeyFrameInterval"].as_f64().unwrap_or(0.0) as f32,
            audio_bitrate: response["audioBitrate"].as_u64().unwrap_or(0) as u32,
            audio_sample_rate: response["audioSampleRate"].as_u64().unwrap_or(0) as u32,
            dropped_frames: response["videoLossPacketCount"].as_u64().unwrap_or(0) as u32,
            network_latency_ms: response["networkLatency"].as_u64().unwrap_or(0) as u32,
            buffer_size_bytes: response["bufferSize"].as_u64().unwrap_or(0),
            total_bytes_sent: response["bytesSent"].as_u64().unwrap_or(0),
            total_bytes_received: response["bytesReceived"].as_u64().unwrap_or(0),
        })
    }

    async fn enable_recording(&self, stream_id: &str, path: &str) -> Result<()> {
        info!("Enabling recording for stream: {}", stream_id);
        
        let stream_name = format!("stream_{}", stream_id);
        let body = serde_json::json!({
            "recording": {
                "enable": true,
                "format": "mp4",
                "outputPath": path,
                "segmentDuration": 3600000, // 1 hour segments
            },
        });

        let _: serde_json::Value = self.make_request(
            reqwest::Method::PUT,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/streamfiles/{}", stream_name),
            Some(body),
        ).await?;

        Ok(())
    }

    async fn disable_recording(&self, stream_id: &str) -> Result<String> {
        info!("Disabling recording for stream: {}", stream_id);
        
        let stream_name = format!("stream_{}", stream_id);
        
        // Get current recording info first
        let response: serde_json::Value = self.make_request(
            reqwest::Method::GET,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/streamfiles/{}/recording", stream_name),
            None,
        ).await?;
        
        let recording_path = response["outputPath"].as_str().unwrap_or("").to_string();
        
        // Disable recording
        let body = serde_json::json!({
            "recording": {
                "enable": false,
            },
        });

        let _: serde_json::Value = self.make_request(
            reqwest::Method::PUT,
            &format!("v2/servers/_defaultServer_/vhosts/_defaultVHost_/applications/live/streamfiles/{}", stream_name),
            Some(body),
        ).await?;

        Ok(recording_path)
    }
}

// Alternative implementation for nginx-rtmp
pub struct NginxRtmpAdapter {
    client: Client,
    stats_url: String,
    control_url: String,
}

impl NginxRtmpAdapter {
    pub fn new(stats_url: String, control_url: String) -> Self {
        let client = Client::builder()
            .timeout(Duration::from_secs(10))
            .build()
            .expect("Failed to create HTTP client");

        Self {
            client,
            stats_url,
            control_url,
        }
    }
}

#[async_trait]
impl StreamingServerAdapter for NginxRtmpAdapter {
    async fn create_stream(&self, config: &StreamCreateRequest) -> Result<StreamCreateResponse> {
        // nginx-rtmp doesn't require pre-creation, streams are created on publish
        let stream_key = Uuid::new_v4().to_string();
        
        let ingest_url = match config.ingest_protocol {
            StreamProtocol::RTMP => {
                format!("rtmp://localhost:1935/live/{}", stream_key)
            }
            _ => anyhow::bail!("nginx-rtmp only supports RTMP ingest"),
        };

        let mut playback_urls = Vec::new();
        for protocol in &config.output_protocols {
            let url = match protocol {
                StreamProtocol::HLS => {
                    format!("http://localhost:8080/hls/{}.m3u8", stream_key)
                }
                StreamProtocol::DASH => {
                    format!("http://localhost:8080/dash/{}/manifest.mpd", stream_key)
                }
                _ => continue,
            };

            playback_urls.push(PlaybackUrl {
                protocol: protocol.clone(),
                url,
                cdn_url: None,
            });
        }

        Ok(StreamCreateResponse {
            stream_key,
            ingest_url,
            playback_urls,
        })
    }

    async fn start_stream(&self, _stream_id: &str) -> Result<()> {
        // nginx-rtmp starts automatically when publisher connects
        Ok(())
    }

    async fn stop_stream(&self, stream_id: &str) -> Result<()> {
        // Drop connection in nginx-rtmp
        let response = self.client
            .post(&format!("{}/control/drop/publisher", self.control_url))
            .query(&[("app", "live"), ("name", stream_id)])
            .send()
            .await?;

        if !response.status().is_success() {
            warn!("Failed to drop stream connection: {}", response.status());
        }

        Ok(())
    }

    async fn get_stream_status(&self, stream_id: &str) -> Result<StreamStatus> {
        let response = self.client
            .get(&self.stats_url)
            .send()
            .await?;

        let stats_xml = response.text().await?;
        
        // Parse nginx-rtmp stats XML (simplified)
        // In production, use proper XML parsing
        let is_active = stats_xml.contains(&format!("<name>{}</name>", stream_id));
        
        Ok(StreamStatus {
            is_active,
            is_healthy: is_active,
            current_bitrate: 0,
            current_fps: 0.0,
            dropped_frames: 0,
            connection_count: if is_active { 1 } else { 0 },
        })
    }

    async fn update_stream_config(&self, _stream_id: &str, _config: &StreamingConfig) -> Result<()> {
        // nginx-rtmp configuration is static, would need to reload config
        warn!("Dynamic stream config updates not supported in nginx-rtmp");
        Ok(())
    }

    async fn get_stream_metrics(&self, stream_id: &str) -> Result<StreamMetrics> {
        // Parse nginx-rtmp stats for metrics
        let response = self.client
            .get(&self.stats_url)
            .send()
            .await?;

        let _stats_xml = response.text().await?;
        
        // Simplified - would parse XML in production
        Ok(StreamMetrics {
            bitrate: 0,
            fps: 0.0,
            resolution: Resolution { width: 1920, height: 1080 },
            keyframe_interval: 2.0,
            audio_bitrate: 128000,
            audio_sample_rate: 44100,
            dropped_frames: 0,
            network_latency_ms: 0,
            buffer_size_bytes: 0,
            total_bytes_sent: 0,
            total_bytes_received: 0,
        })
    }

    async fn enable_recording(&self, stream_id: &str, _path: &str) -> Result<()> {
        // nginx-rtmp recording is configured in nginx.conf
        info!("Recording should be configured in nginx.conf for stream: {}", stream_id);
        Ok(())
    }

    async fn disable_recording(&self, stream_id: &str) -> Result<String> {
        info!("Recording should be disabled in nginx.conf for stream: {}", stream_id);
        Ok(format!("/var/recordings/{}.flv", stream_id))
    }
}