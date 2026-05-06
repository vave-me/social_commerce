use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};

use crate::domain::value_objects::StreamType;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GetStreamsQuery {
    pub stream_type: Option<StreamType>,
    pub limit: i32,
    pub offset: i32,
    pub sort_by: Option<SortBy>,
    pub filter: Option<StreamFilter>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum SortBy {
    PublishedAt,
    Title,
    Rating,
    Views,
    Duration,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamFilter {
    pub is_premium: Option<bool>,
    pub is_live: Option<bool>,
    pub is_featured: Option<bool>,
    pub genres: Option<Vec<String>>,
    pub min_rating: Option<f32>,
    pub max_duration_seconds: Option<i64>,
    pub content_rating: Option<Vec<String>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SearchQuery {
    pub query: String,
    pub limit: i32,
    pub offset: i32,
    pub filters: Option<StreamFilter>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GetLiveStreamsQuery {
    pub event_type: Option<String>,
    pub status: Option<String>,
    pub limit: i32,
    pub offset: i32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PaginatedResult<T> {
    pub items: Vec<T>,
    pub total: i64,
    pub limit: i32,
    pub offset: i32,
    pub has_more: bool,
}