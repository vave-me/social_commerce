use async_trait::async_trait;
use chrono::{DateTime, Utc};
use serde_json::Value as JsonValue;
use sqlx::{PgPool, Row};
use uuid::Uuid;

use crate::domain::{
    errors::DomainError,
    value_objects::*,
};

#[async_trait]
pub trait StreamRepository: Send + Sync {
    async fn find_by_id(&self, id: Uuid) -> Result<Option<StreamReadModel>, DomainError>;
    async fn find_all(&self, limit: i32, offset: i32) -> Result<Vec<StreamReadModel>, DomainError>;
    async fn find_by_type(&self, stream_type: StreamType, limit: i32, offset: i32) -> Result<Vec<StreamReadModel>, DomainError>;
    async fn find_by_user_access(&self, user_id: &str, limit: i32, offset: i32) -> Result<Vec<StreamReadModel>, DomainError>;
    async fn find_trending(&self, limit: i32) -> Result<Vec<StreamReadModel>, DomainError>;
    async fn search(&self, query: &str, limit: i32, offset: i32) -> Result<Vec<StreamReadModel>, DomainError>;
    async fn save(&self, stream: &StreamReadModel) -> Result<(), DomainError>;
    async fn update(&self, stream: &StreamReadModel) -> Result<(), DomainError>;
    async fn delete(&self, id: Uuid) -> Result<(), DomainError>;
}

#[async_trait]
pub trait LiveStreamRepository: Send + Sync {
    async fn find_by_id(&self, id: Uuid) -> Result<Option<LiveStreamReadModel>, DomainError>;
    async fn find_active(&self, limit: i32, offset: i32) -> Result<Vec<LiveStreamReadModel>, DomainError>;
    async fn find_scheduled(&self, from: DateTime<Utc>, to: DateTime<Utc>) -> Result<Vec<LiveStreamReadModel>, DomainError>;
    async fn find_by_event_type(&self, event_type: &str, limit: i32, offset: i32) -> Result<Vec<LiveStreamReadModel>, DomainError>;
    async fn save(&self, stream: &LiveStreamReadModel) -> Result<(), DomainError>;
    async fn update(&self, stream: &LiveStreamReadModel) -> Result<(), DomainError>;
    async fn delete(&self, id: Uuid) -> Result<(), DomainError>;
}

#[async_trait]
pub trait CatalogRepository: Send + Sync {
    async fn get_categories(&self) -> Result<Vec<Category>, DomainError>;
    async fn get_genres(&self) -> Result<Vec<Genre>, DomainError>;
    async fn get_featured(&self, limit: i32) -> Result<Vec<StreamReadModel>, DomainError>;
    async fn get_new_releases(&self, limit: i32) -> Result<Vec<StreamReadModel>, DomainError>;
    async fn get_recommendations(&self, user_id: &str, limit: i32) -> Result<Vec<StreamReadModel>, DomainError>;
}

// Read Models
#[derive(Debug, Clone)]
pub struct StreamReadModel {
    pub id: Uuid,
    pub title: String,
    pub description: Option<String>,
    pub synopsis: Option<String>,
    pub stream_type: StreamType,
    pub status: StreamStatus,
    pub stream_url: Option<String>,
    pub thumbnail_url: Option<String>,
    pub preview_url: Option<String>,
    pub duration_seconds: Option<i64>,
    pub content_rating: ContentRating,
    pub qualities: JsonValue,
    pub subtitles: JsonValue,
    pub audio_tracks: JsonValue,
    pub pricing: JsonValue,
    pub metadata_info: JsonValue,
    pub series_info: Option<JsonValue>,
    pub analytics: JsonValue,
    pub is_live: bool,
    pub is_premium: bool,
    pub is_exclusive: bool,
    pub is_featured: bool,
    pub published_at: Option<DateTime<Utc>>,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
}

#[derive(Debug, Clone)]
pub struct LiveStreamReadModel {
    pub id: Uuid,
    pub title: String,
    pub description: Option<String>,
    pub event_type: String,
    pub status: String,
    pub scheduled_start: DateTime<Utc>,
    pub scheduled_end: Option<DateTime<Utc>>,
    pub actual_start: Option<DateTime<Utc>>,
    pub actual_end: Option<DateTime<Utc>>,
    pub sport_info: Option<JsonValue>,
    pub stream_key: Option<String>,
    pub playback_urls: JsonValue,
    pub current_viewers: i32,
    pub peak_viewers: i32,
    pub total_viewers: i64,
    pub pricing: JsonValue,
    pub thumbnail_url: Option<String>,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
}

#[derive(Debug, Clone)]
pub struct Category {
    pub id: Uuid,
    pub name: String,
    pub slug: String,
    pub description: Option<String>,
    pub parent_id: Option<Uuid>,
    pub display_order: i32,
    pub is_active: bool,
}

#[derive(Debug, Clone)]
pub struct Genre {
    pub id: Uuid,
    pub name: String,
    pub slug: String,
    pub description: Option<String>,
}

// PostgreSQL Implementations
pub struct PostgresStreamRepository {
    pool: PgPool,
}

impl PostgresStreamRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl StreamRepository for PostgresStreamRepository {
    async fn find_by_id(&self, id: Uuid) -> Result<Option<StreamReadModel>, DomainError> {
        let row = sqlx::query_as!(
            StreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                synopsis,
                stream_type as "stream_type: StreamType",
                status as "status: StreamStatus",
                stream_url,
                thumbnail_url,
                preview_url,
                duration_seconds,
                content_rating as "content_rating: ContentRating",
                qualities,
                subtitles,
                audio_tracks,
                pricing,
                metadata_info,
                series_info,
                analytics,
                is_live,
                is_premium,
                is_exclusive,
                is_featured,
                published_at,
                created_at,
                updated_at
            FROM streams
            WHERE id = $1 AND deleted_at IS NULL
            "#,
            id
        )
        .fetch_optional(&self.pool)
        .await?;

        Ok(row)
    }

    async fn find_all(&self, limit: i32, offset: i32) -> Result<Vec<StreamReadModel>, DomainError> {
        let rows = sqlx::query_as!(
            StreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                synopsis,
                stream_type as "stream_type: StreamType",
                status as "status: StreamStatus",
                stream_url,
                thumbnail_url,
                preview_url,
                duration_seconds,
                content_rating as "content_rating: ContentRating",
                qualities,
                subtitles,
                audio_tracks,
                pricing,
                metadata_info,
                series_info,
                analytics,
                is_live,
                is_premium,
                is_exclusive,
                is_featured,
                published_at,
                created_at,
                updated_at
            FROM streams
            WHERE deleted_at IS NULL AND status = 'Published'
            ORDER BY published_at DESC
            LIMIT $1 OFFSET $2
            "#,
            limit,
            offset
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn find_by_type(
        &self,
        stream_type: StreamType,
        limit: i32,
        offset: i32,
    ) -> Result<Vec<StreamReadModel>, DomainError> {
        let type_str = format!("{:?}", stream_type);
        
        let rows = sqlx::query_as!(
            StreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                synopsis,
                stream_type as "stream_type: StreamType",
                status as "status: StreamStatus",
                stream_url,
                thumbnail_url,
                preview_url,
                duration_seconds,
                content_rating as "content_rating: ContentRating",
                qualities,
                subtitles,
                audio_tracks,
                pricing,
                metadata_info,
                series_info,
                analytics,
                is_live,
                is_premium,
                is_exclusive,
                is_featured,
                published_at,
                created_at,
                updated_at
            FROM streams
            WHERE deleted_at IS NULL 
                AND status = 'Published'
                AND stream_type = $1
            ORDER BY published_at DESC
            LIMIT $2 OFFSET $3
            "#,
            type_str,
            limit,
            offset
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn find_by_user_access(
        &self,
        user_id: &str,
        limit: i32,
        offset: i32,
    ) -> Result<Vec<StreamReadModel>, DomainError> {
        let rows = sqlx::query_as!(
            StreamReadModel,
            r#"
            SELECT 
                s.id,
                s.title,
                s.description,
                s.synopsis,
                s.stream_type as "stream_type: StreamType",
                s.status as "status: StreamStatus",
                s.stream_url,
                s.thumbnail_url,
                s.preview_url,
                s.duration_seconds,
                s.content_rating as "content_rating: ContentRating",
                s.qualities,
                s.subtitles,
                s.audio_tracks,
                s.pricing,
                s.metadata_info,
                s.series_info,
                s.analytics,
                s.is_live,
                s.is_premium,
                s.is_exclusive,
                s.is_featured,
                s.published_at,
                s.created_at,
                s.updated_at
            FROM streams s
            INNER JOIN stream_access sa ON s.id = sa.stream_id
            WHERE s.deleted_at IS NULL 
                AND s.status = 'Published'
                AND sa.user_id = $1
                AND sa.is_active = true
                AND (sa.expires_at IS NULL OR sa.expires_at > NOW())
            ORDER BY sa.granted_at DESC
            LIMIT $2 OFFSET $3
            "#,
            user_id,
            limit,
            offset
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn find_trending(&self, limit: i32) -> Result<Vec<StreamReadModel>, DomainError> {
        let rows = sqlx::query_as!(
            StreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                synopsis,
                stream_type as "stream_type: StreamType",
                status as "status: StreamStatus",
                stream_url,
                thumbnail_url,
                preview_url,
                duration_seconds,
                content_rating as "content_rating: ContentRating",
                qualities,
                subtitles,
                audio_tracks,
                pricing,
                metadata_info,
                series_info,
                analytics,
                is_live,
                is_premium,
                is_exclusive,
                is_featured,
                published_at,
                created_at,
                updated_at
            FROM streams
            WHERE deleted_at IS NULL 
                AND status = 'Published'
                AND published_at > NOW() - INTERVAL '7 days'
            ORDER BY 
                (analytics->>'total_views')::bigint DESC,
                (analytics->>'rating')::float DESC
            LIMIT $1
            "#,
            limit
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn search(&self, query: &str, limit: i32, offset: i32) -> Result<Vec<StreamReadModel>, DomainError> {
        let rows = sqlx::query_as!(
            StreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                synopsis,
                stream_type as "stream_type: StreamType",
                status as "status: StreamStatus",
                stream_url,
                thumbnail_url,
                preview_url,
                duration_seconds,
                content_rating as "content_rating: ContentRating",
                qualities,
                subtitles,
                audio_tracks,
                pricing,
                metadata_info,
                series_info,
                analytics,
                is_live,
                is_premium,
                is_exclusive,
                is_featured,
                published_at,
                created_at,
                updated_at
            FROM streams
            WHERE deleted_at IS NULL 
                AND status = 'Published'
                AND search_vector @@ plainto_tsquery('english', $1)
            ORDER BY ts_rank(search_vector, plainto_tsquery('english', $1)) DESC
            LIMIT $2 OFFSET $3
            "#,
            query,
            limit,
            offset
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn save(&self, stream: &StreamReadModel) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            INSERT INTO streams (
                id, title, description, synopsis, stream_type, status,
                stream_url, thumbnail_url, preview_url, duration_seconds,
                content_rating, qualities, subtitles, audio_tracks,
                pricing, metadata_info, series_info, analytics,
                is_live, is_premium, is_exclusive, is_featured,
                published_at, created_at, updated_at
            ) VALUES (
                $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
                $11, $12, $13, $14, $15, $16, $17, $18,
                $19, $20, $21, $22, $23, $24, $25
            )
            "#,
            stream.id,
            stream.title,
            stream.description,
            stream.synopsis,
            format!("{:?}", stream.stream_type),
            format!("{:?}", stream.status),
            stream.stream_url,
            stream.thumbnail_url,
            stream.preview_url,
            stream.duration_seconds,
            format!("{:?}", stream.content_rating),
            stream.qualities,
            stream.subtitles,
            stream.audio_tracks,
            stream.pricing,
            stream.metadata_info,
            stream.series_info,
            stream.analytics,
            stream.is_live,
            stream.is_premium,
            stream.is_exclusive,
            stream.is_featured,
            stream.published_at,
            stream.created_at,
            stream.updated_at
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn update(&self, stream: &StreamReadModel) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            UPDATE streams SET
                title = $2,
                description = $3,
                synopsis = $4,
                stream_type = $5,
                status = $6,
                stream_url = $7,
                thumbnail_url = $8,
                preview_url = $9,
                duration_seconds = $10,
                content_rating = $11,
                qualities = $12,
                subtitles = $13,
                audio_tracks = $14,
                pricing = $15,
                metadata_info = $16,
                series_info = $17,
                analytics = $18,
                is_live = $19,
                is_premium = $20,
                is_exclusive = $21,
                is_featured = $22,
                published_at = $23,
                updated_at = $24
            WHERE id = $1
            "#,
            stream.id,
            stream.title,
            stream.description,
            stream.synopsis,
            format!("{:?}", stream.stream_type),
            format!("{:?}", stream.status),
            stream.stream_url,
            stream.thumbnail_url,
            stream.preview_url,
            stream.duration_seconds,
            format!("{:?}", stream.content_rating),
            stream.qualities,
            stream.subtitles,
            stream.audio_tracks,
            stream.pricing,
            stream.metadata_info,
            stream.series_info,
            stream.analytics,
            stream.is_live,
            stream.is_premium,
            stream.is_exclusive,
            stream.is_featured,
            stream.published_at,
            Utc::now()
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn delete(&self, id: Uuid) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            UPDATE streams 
            SET deleted_at = $2
            WHERE id = $1
            "#,
            id,
            Utc::now()
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }
}

pub struct PostgresLiveStreamRepository {
    pool: PgPool,
}

impl PostgresLiveStreamRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl LiveStreamRepository for PostgresLiveStreamRepository {
    async fn find_by_id(&self, id: Uuid) -> Result<Option<LiveStreamReadModel>, DomainError> {
        let row = sqlx::query_as!(
            LiveStreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                event_type,
                status,
                scheduled_start,
                scheduled_end,
                actual_start,
                actual_end,
                sport_info,
                stream_key,
                playback_urls,
                current_viewers,
                peak_viewers,
                total_viewers,
                pricing,
                thumbnail_url,
                created_at,
                updated_at
            FROM live_streams
            WHERE id = $1
            "#,
            id
        )
        .fetch_optional(&self.pool)
        .await?;

        Ok(row)
    }

    async fn find_active(&self, limit: i32, offset: i32) -> Result<Vec<LiveStreamReadModel>, DomainError> {
        let rows = sqlx::query_as!(
            LiveStreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                event_type,
                status,
                scheduled_start,
                scheduled_end,
                actual_start,
                actual_end,
                sport_info,
                stream_key,
                playback_urls,
                current_viewers,
                peak_viewers,
                total_viewers,
                pricing,
                thumbnail_url,
                created_at,
                updated_at
            FROM live_streams
            WHERE status IN ('Live', 'Preparing')
            ORDER BY current_viewers DESC
            LIMIT $1 OFFSET $2
            "#,
            limit,
            offset
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn find_scheduled(
        &self,
        from: DateTime<Utc>,
        to: DateTime<Utc>,
    ) -> Result<Vec<LiveStreamReadModel>, DomainError> {
        let rows = sqlx::query_as!(
            LiveStreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                event_type,
                status,
                scheduled_start,
                scheduled_end,
                actual_start,
                actual_end,
                sport_info,
                stream_key,
                playback_urls,
                current_viewers,
                peak_viewers,
                total_viewers,
                pricing,
                thumbnail_url,
                created_at,
                updated_at
            FROM live_streams
            WHERE scheduled_start BETWEEN $1 AND $2
                AND status = 'Scheduled'
            ORDER BY scheduled_start ASC
            "#,
            from,
            to
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn find_by_event_type(
        &self,
        event_type: &str,
        limit: i32,
        offset: i32,
    ) -> Result<Vec<LiveStreamReadModel>, DomainError> {
        let rows = sqlx::query_as!(
            LiveStreamReadModel,
            r#"
            SELECT 
                id,
                title,
                description,
                event_type,
                status,
                scheduled_start,
                scheduled_end,
                actual_start,
                actual_end,
                sport_info,
                stream_key,
                playback_urls,
                current_viewers,
                peak_viewers,
                total_viewers,
                pricing,
                thumbnail_url,
                created_at,
                updated_at
            FROM live_streams
            WHERE event_type = $1
            ORDER BY scheduled_start DESC
            LIMIT $2 OFFSET $3
            "#,
            event_type,
            limit,
            offset
        )
        .fetch_all(&self.pool)
        .await?;

        Ok(rows)
    }

    async fn save(&self, stream: &LiveStreamReadModel) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            INSERT INTO live_streams (
                id, title, description, event_type, status,
                scheduled_start, scheduled_end, actual_start, actual_end,
                sport_info, stream_key, playback_urls,
                current_viewers, peak_viewers, total_viewers,
                pricing, thumbnail_url, created_at, updated_at
            ) VALUES (
                $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
                $11, $12, $13, $14, $15, $16, $17, $18, $19
            )
            "#,
            stream.id,
            stream.title,
            stream.description,
            stream.event_type,
            stream.status,
            stream.scheduled_start,
            stream.scheduled_end,
            stream.actual_start,
            stream.actual_end,
            stream.sport_info,
            stream.stream_key,
            stream.playback_urls,
            stream.current_viewers,
            stream.peak_viewers,
            stream.total_viewers,
            stream.pricing,
            stream.thumbnail_url,
            stream.created_at,
            stream.updated_at
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn update(&self, stream: &LiveStreamReadModel) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            UPDATE live_streams SET
                title = $2,
                description = $3,
                event_type = $4,
                status = $5,
                scheduled_start = $6,
                scheduled_end = $7,
                actual_start = $8,
                actual_end = $9,
                sport_info = $10,
                stream_key = $11,
                playback_urls = $12,
                current_viewers = $13,
                peak_viewers = $14,
                total_viewers = $15,
                pricing = $16,
                thumbnail_url = $17,
                updated_at = $18
            WHERE id = $1
            "#,
            stream.id,
            stream.title,
            stream.description,
            stream.event_type,
            stream.status,
            stream.scheduled_start,
            stream.scheduled_end,
            stream.actual_start,
            stream.actual_end,
            stream.sport_info,
            stream.stream_key,
            stream.playback_urls,
            stream.current_viewers,
            stream.peak_viewers,
            stream.total_viewers,
            stream.pricing,
            stream.thumbnail_url,
            Utc::now()
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }

    async fn delete(&self, id: Uuid) -> Result<(), DomainError> {
        sqlx::query!(
            r#"
            DELETE FROM live_streams 
            WHERE id = $1
            "#,
            id
        )
        .execute(&self.pool)
        .await?;

        Ok(())
    }
}