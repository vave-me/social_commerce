use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use uuid::Uuid;

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum StreamType {
    Movie,
    Series,
    Episode,
    Documentary,
    Sport,
    Event,
    Course,
    Podcast,
    Music,
    Other,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum StreamStatus {
    Draft,
    Processing,
    Published,
    Archived,
    Failed,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum ContentRating {
    G,      // General Audiences
    PG,     // Parental Guidance
    PG13,   // Parents Strongly Cautioned
    R,      // Restricted
    NC17,   // Adults Only
    Unrated,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamUrl {
    pub url: String,
    pub protocol: StreamProtocol,
    pub cdn_url: Option<String>,
    pub backup_urls: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum StreamProtocol {
    HLS,
    DASH,
    RTMP,
    SRT,
    WebRTC,
    HTTP,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamQuality {
    pub quality: VideoQuality,
    pub bitrate: u32,
    pub resolution: Resolution,
    pub fps: u8,
    pub codec: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum VideoQuality {
    Auto,
    Q144p,
    Q240p,
    Q360p,
    Q480p,
    Q720p,
    Q1080p,
    Q1440p,
    Q2160p,
    Q4320p,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Resolution {
    pub width: u32,
    pub height: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Subtitle {
    pub id: Uuid,
    pub language: String,
    pub language_code: String,
    pub url: String,
    pub format: SubtitleFormat,
    pub is_default: bool,
    pub is_forced: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum SubtitleFormat {
    VTT,
    SRT,
    ASS,
    TTML,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AudioTrack {
    pub id: Uuid,
    pub language: String,
    pub language_code: String,
    pub codec: String,
    pub bitrate: u32,
    pub channels: u8,
    pub is_default: bool,
    pub is_commentary: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamPricing {
    pub rental_price: Option<Money>,
    pub purchase_price: Option<Money>,
    pub subscription_tier: Option<SubscriptionTier>,
    pub pay_per_view_price: Option<Money>,
    pub early_access_price: Option<Money>,
    pub is_free: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Money {
    pub amount: i64, // in cents
    pub currency: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum SubscriptionTier {
    Free,
    Basic,
    Standard,
    Premium,
    Ultimate,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UserAccess {
    pub user_id: String,
    pub access_type: AccessType,
    pub granted_at: DateTime<Utc>,
    pub expires_at: Option<DateTime<Utc>>,
    pub is_active: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum AccessType {
    Rental,
    Purchase,
    Subscription,
    PayPerView,
    EarlyAccess,
    Free,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WatchProgress {
    pub user_id: String,
    pub watched_seconds: u64,
    pub total_seconds: u64,
    pub percentage: f32,
    pub last_position: u64,
    pub updated_at: DateTime<Utc>,
    pub completed: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamMetadata {
    pub release_date: Option<DateTime<Utc>>,
    pub production_year: Option<u16>,
    pub genres: Vec<String>,
    pub tags: Vec<String>,
    pub cast: Vec<CastMember>,
    pub directors: Vec<String>,
    pub producers: Vec<String>,
    pub writers: Vec<String>,
    pub studio: Option<String>,
    pub country: Option<String>,
    pub language: String,
    pub awards: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CastMember {
    pub name: String,
    pub role: String,
    pub character: Option<String>,
    pub order: u32,
    pub image_url: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SeriesInfo {
    pub series_id: Uuid,
    pub series_title: String,
    pub season_number: Option<u32>,
    pub episode_number: Option<u32>,
    pub episode_title: Option<String>,
    pub total_episodes: Option<u32>,
    pub total_seasons: Option<u32>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamAnalytics {
    pub total_views: u64,
    pub unique_viewers: u64,
    pub total_watch_time: u64,
    pub average_watch_percentage: f32,
    pub rating: Option<f32>,
    pub total_ratings: u64,
    pub total_likes: u64,
    pub total_shares: u64,
    pub revenue: Money,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CDNConfig {
    pub provider: CDNProvider,
    pub edge_locations: Vec<String>,
    pub cache_ttl: u32,
    pub failover_urls: Vec<String>,
    pub geo_restrictions: Vec<GeoRestriction>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum CDNProvider {
    Cloudflare,
    Akamai,
    Fastly,
    CloudFront,
    Custom(String),
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GeoRestriction {
    pub country_code: String,
    pub restriction_type: RestrictionType,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum RestrictionType {
    Allow,
    Block,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DRMConfig {
    pub provider: DRMProvider,
    pub license_url: String,
    pub certificate: Option<String>,
    pub headers: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum DRMProvider {
    Widevine,
    FairPlay,
    PlayReady,
    Custom(String),
}