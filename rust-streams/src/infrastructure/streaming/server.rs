use axum::{
    extract::{Path, Query, State},
    http::{header, StatusCode, HeaderMap, HeaderValue},
    response::{IntoResponse, Response},
    routing::{get, post},
    Router,
    Json,
};
use std::sync::Arc;
use tokio::sync::RwLock;
use uuid::Uuid;
use serde::{Deserialize, Serialize};
use tracing::{info, warn, error};
use std::collections::HashMap;
use bytes::Bytes;

use crate::{
    domain::value_objects::{StreamProtocol, VideoQuality},
    infrastructure::{
        resilience::{CircuitBreaker, CircuitBreakerConfig, RateLimiter, RateLimitConfig},
    },
};

use super::{
    manifest::{HLSManifestGenerator, DASHManifestGenerator},
    segment_manager::SegmentManager,
    quality_manager::QualityManager,
    viewer_tracker::ViewerTracker,
};

#[derive(Clone)]
pub struct StreamingServerState {
    pub segment_manager: Arc<SegmentManager>,
    pub quality_manager: Arc<QualityManager>,
    pub viewer_tracker: Arc<ViewerTracker>,
    pub hls_generator: Arc<HLSManifestGenerator>,
    pub dash_generator: Arc<DASHManifestGenerator>,
    pub circuit_breaker: Arc<CircuitBreaker>,
    pub rate_limiter: Arc<RateLimiter>,
    pub cdn_urls: Arc<RwLock<HashMap<String, String>>>,
}

pub struct StreamingServer {
    state: StreamingServerState,
}

impl StreamingServer {
    pub fn new(
        segment_manager: Arc<SegmentManager>,
        quality_manager: Arc<QualityManager>,
        viewer_tracker: Arc<ViewerTracker>,
    ) -> Self {
        let state = StreamingServerState {
            segment_manager,
            quality_manager,
            viewer_tracker,
            hls_generator: Arc::new(HLSManifestGenerator::new()),
            dash_generator: Arc::new(DASHManifestGenerator::new()),
            circuit_breaker: Arc::new(CircuitBreaker::new(
                "streaming-server".to_string(),
                CircuitBreakerConfig::default(),
            )),
            rate_limiter: Arc::new(RateLimiter::new(RateLimitConfig {
                requests_per_second: 100.0,
                burst_size: 200,
                ..Default::default()
            })),
            cdn_urls: Arc::new(RwLock::new(HashMap::new())),
        };

        Self { state }
    }

    pub fn router(&self) -> Router {
        Router::new()
            // HLS endpoints
            .route("/hls/:stream_id/master.m3u8", get(Self::get_hls_master_playlist))
            .route("/hls/:stream_id/:quality/playlist.m3u8", get(Self::get_hls_media_playlist))
            .route("/hls/:stream_id/:quality/:segment", get(Self::get_hls_segment))
            
            // DASH endpoints
            .route("/dash/:stream_id/manifest.mpd", get(Self::get_dash_manifest))
            .route("/dash/:stream_id/:quality/:segment", get(Self::get_dash_segment))
            
            // Low-latency HLS
            .route("/ll-hls/:stream_id/master.m3u8", get(Self::get_ll_hls_master_playlist))
            .route("/ll-hls/:stream_id/:quality/playlist.m3u8", get(Self::get_ll_hls_media_playlist))
            .route("/ll-hls/:stream_id/:quality/part/:part", get(Self::get_ll_hls_part))
            
            // WebRTC endpoints
            .route("/webrtc/:stream_id/offer", post(Self::webrtc_offer))
            .route("/webrtc/:stream_id/answer", post(Self::webrtc_answer))
            
            // Statistics and monitoring
            .route("/stats/:stream_id", get(Self::get_stream_stats))
            .route("/viewer/join/:stream_id", post(Self::viewer_join))
            .route("/viewer/leave/:stream_id", post(Self::viewer_leave))
            
            .with_state(self.state.clone())
    }

    // HLS Master Playlist
    async fn get_hls_master_playlist(
        Path(stream_id): Path<String>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        // Rate limiting
        if let Err(e) = state.rate_limiter.check_rate_limit(&stream_id).await {
            warn!("Rate limit exceeded for stream {}: {}", stream_id, e);
            return (StatusCode::TOO_MANY_REQUESTS, "Rate limit exceeded").into_response();
        }

        // Get available qualities
        let qualities = match state.quality_manager.get_available_qualities(&stream_id).await {
            Ok(q) => q,
            Err(e) => {
                error!("Failed to get qualities for stream {}: {}", stream_id, e);
                return (StatusCode::NOT_FOUND, "Stream not found").into_response();
            }
        };

        // Generate master playlist
        let playlist = state.hls_generator.generate_master_playlist(&stream_id, qualities);
        
        Response::builder()
            .status(StatusCode::OK)
            .header(header::CONTENT_TYPE, "application/vnd.apple.mpegurl")
            .header(header::CACHE_CONTROL, "no-cache")
            .header("Access-Control-Allow-Origin", "*")
            .body(playlist.into())
            .unwrap()
    }

    // HLS Media Playlist
    async fn get_hls_media_playlist(
        Path((stream_id, quality)): Path<(String, String)>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        // Parse quality
        let quality = match parse_quality(&quality) {
            Some(q) => q,
            None => return (StatusCode::BAD_REQUEST, "Invalid quality").into_response(),
        };

        // Get segments for this quality
        let segments = match state.segment_manager.get_segments(&stream_id, quality).await {
            Ok(s) => s,
            Err(e) => {
                error!("Failed to get segments for stream {}: {}", stream_id, e);
                return (StatusCode::NOT_FOUND, "Segments not found").into_response();
            }
        };

        // Generate media playlist
        let playlist = state.hls_generator.generate_media_playlist(
            &stream_id,
            quality,
            segments,
            6, // target duration
        );
        
        Response::builder()
            .status(StatusCode::OK)
            .header(header::CONTENT_TYPE, "application/vnd.apple.mpegurl")
            .header(header::CACHE_CONTROL, "no-cache")
            .header("Access-Control-Allow-Origin", "*")
            .body(playlist.into())
            .unwrap()
    }

    // HLS Segment
    async fn get_hls_segment(
        Path((stream_id, quality, segment)): Path<(String, String, String)>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        // Parse quality
        let quality = match parse_quality(&quality) {
            Some(q) => q,
            None => return (StatusCode::BAD_REQUEST, "Invalid quality").into_response(),
        };

        // Track viewer
        state.viewer_tracker.track_segment_request(&stream_id, quality).await;

        // Try CDN first
        if let Some(cdn_url) = state.cdn_urls.read().await.get(&stream_id) {
            let segment_url = format!("{}/hls/{}/{}/{}", cdn_url, stream_id, quality_to_string(quality), segment);
            
            // Use circuit breaker for CDN
            match state.circuit_breaker.call(|| {
                Box::pin(fetch_from_cdn(segment_url.clone()))
            }).await {
                Ok(Ok(data)) => {
                    return Response::builder()
                        .status(StatusCode::OK)
                        .header(header::CONTENT_TYPE, "video/mp2t")
                        .header(header::CACHE_CONTROL, "public, max-age=3600")
                        .header("Access-Control-Allow-Origin", "*")
                        .body(data.into())
                        .unwrap();
                }
                _ => {
                    warn!("CDN fetch failed for segment {}, falling back to local", segment);
                }
            }
        }

        // Fallback to local storage
        match state.segment_manager.get_segment(&stream_id, quality, &segment).await {
            Ok(data) => {
                Response::builder()
                    .status(StatusCode::OK)
                    .header(header::CONTENT_TYPE, "video/mp2t")
                    .header(header::CACHE_CONTROL, "public, max-age=3600")
                    .header("Access-Control-Allow-Origin", "*")
                    .body(data.into())
                    .unwrap()
            }
            Err(e) => {
                error!("Failed to get segment {}: {}", segment, e);
                (StatusCode::NOT_FOUND, "Segment not found").into_response()
            }
        }
    }

    // DASH Manifest
    async fn get_dash_manifest(
        Path(stream_id): Path<String>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        // Get available qualities
        let qualities = match state.quality_manager.get_available_qualities(&stream_id).await {
            Ok(q) => q,
            Err(e) => {
                error!("Failed to get qualities for stream {}: {}", stream_id, e);
                return (StatusCode::NOT_FOUND, "Stream not found").into_response();
            }
        };

        // Generate DASH manifest
        let manifest = state.dash_generator.generate_manifest(&stream_id, qualities);
        
        Response::builder()
            .status(StatusCode::OK)
            .header(header::CONTENT_TYPE, "application/dash+xml")
            .header(header::CACHE_CONTROL, "no-cache")
            .header("Access-Control-Allow-Origin", "*")
            .body(manifest.into())
            .unwrap()
    }

    // DASH Segment
    async fn get_dash_segment(
        Path((stream_id, quality, segment)): Path<(String, String, String)>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        // Similar to HLS segment but for DASH
        Self::get_hls_segment(Path((stream_id, quality, segment)), State(state)).await
    }

    // Low-Latency HLS Master Playlist
    async fn get_ll_hls_master_playlist(
        Path(stream_id): Path<String>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        let qualities = match state.quality_manager.get_available_qualities(&stream_id).await {
            Ok(q) => q,
            Err(e) => {
                error!("Failed to get qualities for stream {}: {}", stream_id, e);
                return (StatusCode::NOT_FOUND, "Stream not found").into_response();
            }
        };

        let playlist = state.hls_generator.generate_ll_master_playlist(&stream_id, qualities);
        
        Response::builder()
            .status(StatusCode::OK)
            .header(header::CONTENT_TYPE, "application/vnd.apple.mpegurl")
            .header(header::CACHE_CONTROL, "no-cache")
            .header("Access-Control-Allow-Origin", "*")
            .body(playlist.into())
            .unwrap()
    }

    // Low-Latency HLS Media Playlist
    async fn get_ll_hls_media_playlist(
        Path((stream_id, quality)): Path<(String, String)>,
        Query(params): Query<LLHLSParams>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        let quality = match parse_quality(&quality) {
            Some(q) => q,
            None => return (StatusCode::BAD_REQUEST, "Invalid quality").into_response(),
        };

        // Get segments and parts
        let (segments, parts) = match state.segment_manager.get_ll_segments(&stream_id, quality).await {
            Ok(data) => data,
            Err(e) => {
                error!("Failed to get LL-HLS segments: {}", e);
                return (StatusCode::NOT_FOUND, "Segments not found").into_response();
            }
        };

        let playlist = state.hls_generator.generate_ll_media_playlist(
            &stream_id,
            quality,
            segments,
            parts,
            params.msn,
            params.part,
        );
        
        Response::builder()
            .status(StatusCode::OK)
            .header(header::CONTENT_TYPE, "application/vnd.apple.mpegurl")
            .header(header::CACHE_CONTROL, "no-cache")
            .header("Access-Control-Allow-Origin", "*")
            .body(playlist.into())
            .unwrap()
    }

    // Low-Latency HLS Part
    async fn get_ll_hls_part(
        Path((stream_id, quality, part)): Path<(String, String, String)>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        let quality = match parse_quality(&quality) {
            Some(q) => q,
            None => return (StatusCode::BAD_REQUEST, "Invalid quality").into_response(),
        };

        match state.segment_manager.get_part(&stream_id, quality, &part).await {
            Ok(data) => {
                Response::builder()
                    .status(StatusCode::OK)
                    .header(header::CONTENT_TYPE, "video/mp2t")
                    .header(header::CACHE_CONTROL, "no-cache")
                    .header("Access-Control-Allow-Origin", "*")
                    .body(data.into())
                    .unwrap()
            }
            Err(e) => {
                error!("Failed to get part {}: {}", part, e);
                (StatusCode::NOT_FOUND, "Part not found").into_response()
            }
        }
    }

    // WebRTC Offer
    async fn webrtc_offer(
        Path(stream_id): Path<String>,
        State(_state): State<StreamingServerState>,
        Json(offer): Json<WebRTCOffer>,
    ) -> impl IntoResponse {
        // WebRTC signaling implementation
        info!("Received WebRTC offer for stream {}", stream_id);
        
        // Generate answer (simplified)
        let answer = WebRTCAnswer {
            sdp: "v=0\r\no=- 0 0 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\n".to_string(),
            ice_candidates: vec![],
        };
        
        Json(answer)
    }

    // WebRTC Answer
    async fn webrtc_answer(
        Path(stream_id): Path<String>,
        State(_state): State<StreamingServerState>,
        Json(_answer): Json<WebRTCAnswer>,
    ) -> impl IntoResponse {
        info!("Received WebRTC answer for stream {}", stream_id);
        StatusCode::OK
    }

    // Stream Statistics
    async fn get_stream_stats(
        Path(stream_id): Path<String>,
        State(state): State<StreamingServerState>,
    ) -> impl IntoResponse {
        let stats = state.viewer_tracker.get_stream_stats(&stream_id).await;
        Json(stats)
    }

    // Viewer Join
    async fn viewer_join(
        Path(stream_id): Path<String>,
        State(state): State<StreamingServerState>,
        Json(request): Json<ViewerJoinRequest>,
    ) -> impl IntoResponse {
        let session_id = Uuid::new_v4().to_string();
        
        state.viewer_tracker.add_viewer(
            &stream_id,
            &session_id,
            request.user_id.as_deref(),
            &request.ip_address,
            &request.user_agent,
        ).await;
        
        Json(ViewerJoinResponse { session_id })
    }

    // Viewer Leave
    async fn viewer_leave(
        Path(stream_id): Path<String>,
        State(state): State<StreamingServerState>,
        Json(request): Json<ViewerLeaveRequest>,
    ) -> impl IntoResponse {
        state.viewer_tracker.remove_viewer(&stream_id, &request.session_id).await;
        StatusCode::OK
    }
}

// Helper functions
fn parse_quality(quality: &str) -> Option<VideoQuality> {
    match quality {
        "144p" => Some(VideoQuality::Q144p),
        "240p" => Some(VideoQuality::Q240p),
        "360p" => Some(VideoQuality::Q360p),
        "480p" => Some(VideoQuality::Q480p),
        "720p" => Some(VideoQuality::Q720p),
        "1080p" => Some(VideoQuality::Q1080p),
        "1440p" => Some(VideoQuality::Q1440p),
        "2160p" | "4k" => Some(VideoQuality::Q2160p),
        "4320p" | "8k" => Some(VideoQuality::Q4320p),
        "auto" => Some(VideoQuality::Auto),
        _ => None,
    }
}

fn quality_to_string(quality: VideoQuality) -> String {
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
    }.to_string()
}

async fn fetch_from_cdn(url: String) -> Result<Bytes, reqwest::Error> {
    let client = reqwest::Client::new();
    let response = client.get(&url).send().await?;
    response.bytes().await
}

// Request/Response types
#[derive(Debug, Deserialize)]
struct LLHLSParams {
    msn: Option<u64>,
    part: Option<u64>,
}

#[derive(Debug, Serialize, Deserialize)]
struct WebRTCOffer {
    sdp: String,
    ice_candidates: Vec<String>,
}

#[derive(Debug, Serialize, Deserialize)]
struct WebRTCAnswer {
    sdp: String,
    ice_candidates: Vec<String>,
}

#[derive(Debug, Deserialize)]
struct ViewerJoinRequest {
    user_id: Option<String>,
    ip_address: String,
    user_agent: String,
}

#[derive(Debug, Serialize)]
struct ViewerJoinResponse {
    session_id: String,
}

#[derive(Debug, Deserialize)]
struct ViewerLeaveRequest {
    session_id: String,
}