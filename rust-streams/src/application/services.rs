use async_trait::async_trait;
use chrono::{DateTime, Utc};
use std::sync::Arc;
use uuid::Uuid;

use crate::{
    application::{
        StreamApplication, LiveStreamApplication, StreamDto, LiveStreamDto,
        CreateStreamCommand, InitStreamCommand, SetStreamPricingCommand,
        GrantUserAccessCommand, UpdateWatchProgressCommand,
        CreateLiveStreamCommand, ConfigureLiveStreamCommand, AddViewerCommand,
        GetStreamsQuery,
    },
    domain::{
        errors::DomainError,
        stream::{Stream, StreamCommand},
        live_stream::{LiveStream, LiveStreamCommand},
        aggregate::Aggregate,
    },
    infrastructure::postgres::{
        event_repository::AggregateRepository,
        repositories::{StreamRepository, LiveStreamRepository, StreamReadModel, LiveStreamReadModel},
    },
};

pub struct StreamApplicationService {
    stream_aggregate_repo: Arc<AggregateRepository<Stream>>,
    stream_read_repo: Arc<dyn StreamRepository>,
}

impl StreamApplicationService {
    pub fn new(
        stream_aggregate_repo: Arc<AggregateRepository<Stream>>,
        stream_read_repo: Arc<dyn StreamRepository>,
    ) -> Self {
        Self {
            stream_aggregate_repo,
            stream_read_repo,
        }
    }

    async fn map_to_dto(&self, model: StreamReadModel) -> StreamDto {
        StreamDto {
            id: model.id,
            title: model.title,
            description: model.description,
            stream_type: model.stream_type,
            status: model.status,
            stream_url: model.stream_url,
            thumbnail_url: model.thumbnail_url,
            duration_seconds: model.duration_seconds,
            content_rating: model.content_rating,
            pricing: serde_json::from_value(model.pricing).unwrap_or_default(),
            is_premium: model.is_premium,
            published_at: model.published_at,
        }
    }
}

#[async_trait]
impl StreamApplication for StreamApplicationService {
    async fn create_stream(&self, cmd: CreateStreamCommand) -> Result<Uuid, DomainError> {
        let mut stream = Stream::new(cmd.title.clone(), cmd.stream_type.clone());
        let stream_id = stream.aggregate_id();
        
        self.stream_aggregate_repo.save(&mut stream).await?;
        
        // Save to read model
        let read_model = StreamReadModel {
            id: stream_id,
            title: cmd.title,
            description: None,
            synopsis: None,
            stream_type: cmd.stream_type,
            status: crate::domain::StreamStatus::Draft,
            stream_url: None,
            thumbnail_url: None,
            preview_url: None,
            duration_seconds: None,
            content_rating: crate::domain::ContentRating::Unrated,
            qualities: serde_json::json!([]),
            subtitles: serde_json::json!([]),
            audio_tracks: serde_json::json!([]),
            pricing: serde_json::json!({}),
            metadata_info: serde_json::json!({}),
            series_info: None,
            analytics: serde_json::json!({}),
            is_live: false,
            is_premium: false,
            is_exclusive: false,
            is_featured: false,
            published_at: None,
            created_at: Utc::now(),
            updated_at: Utc::now(),
        };
        
        self.stream_read_repo.save(&read_model).await?;
        
        Ok(stream_id)
    }

    async fn init_stream(&self, cmd: InitStreamCommand) -> Result<(), DomainError> {
        let mut stream = self.stream_aggregate_repo
            .load(cmd.stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: cmd.stream_id.to_string(),
            })?;

        stream.handle_command(StreamCommand::InitStream {
            description: cmd.description,
            stream_url: cmd.stream_url,
            duration_seconds: cmd.duration_seconds,
            content_rating: cmd.content_rating,
        }).await?;

        self.stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model
        if let Some(mut read_model) = self.stream_read_repo.find_by_id(cmd.stream_id).await? {
            read_model.status = crate::domain::StreamStatus::Processing;
            read_model.updated_at = Utc::now();
            self.stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn publish_stream(&self, stream_id: Uuid) -> Result<(), DomainError> {
        let mut stream = self.stream_aggregate_repo
            .load(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: stream_id.to_string(),
            })?;

        stream.handle_command(StreamCommand::PublishStream).await?;
        self.stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model
        if let Some(mut read_model) = self.stream_read_repo.find_by_id(stream_id).await? {
            read_model.status = crate::domain::StreamStatus::Published;
            read_model.published_at = Some(Utc::now());
            read_model.updated_at = Utc::now();
            self.stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn archive_stream(&self, stream_id: Uuid) -> Result<(), DomainError> {
        let mut stream = self.stream_aggregate_repo
            .load(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: stream_id.to_string(),
            })?;

        stream.handle_command(StreamCommand::ArchiveStream).await?;
        self.stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model
        if let Some(mut read_model) = self.stream_read_repo.find_by_id(stream_id).await? {
            read_model.status = crate::domain::StreamStatus::Archived;
            read_model.updated_at = Utc::now();
            self.stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn set_stream_pricing(&self, cmd: SetStreamPricingCommand) -> Result<(), DomainError> {
        let mut stream = self.stream_aggregate_repo
            .load(cmd.stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: cmd.stream_id.to_string(),
            })?;

        stream.handle_command(StreamCommand::SetPricing { pricing: cmd.pricing.clone() }).await?;
        self.stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model
        if let Some(mut read_model) = self.stream_read_repo.find_by_id(cmd.stream_id).await? {
            read_model.pricing = serde_json::to_value(&cmd.pricing).unwrap();
            read_model.is_premium = !cmd.pricing.is_free;
            read_model.updated_at = Utc::now();
            self.stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn grant_user_access(&self, cmd: GrantUserAccessCommand) -> Result<(), DomainError> {
        let mut stream = self.stream_aggregate_repo
            .load(cmd.stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: cmd.stream_id.to_string(),
            })?;

        stream.handle_command(StreamCommand::GrantUserAccess {
            user_id: cmd.user_id,
            access_type: cmd.access_type,
            expires_at: cmd.expires_at,
        }).await?;

        self.stream_aggregate_repo.save(&mut stream).await?;
        Ok(())
    }

    async fn revoke_user_access(&self, stream_id: Uuid, user_id: String) -> Result<(), DomainError> {
        let mut stream = self.stream_aggregate_repo
            .load(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: stream_id.to_string(),
            })?;

        stream.handle_command(StreamCommand::RevokeUserAccess { user_id }).await?;
        self.stream_aggregate_repo.save(&mut stream).await?;
        Ok(())
    }

    async fn update_watch_progress(&self, cmd: UpdateWatchProgressCommand) -> Result<(), DomainError> {
        let mut stream = self.stream_aggregate_repo
            .load(cmd.stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: cmd.stream_id.to_string(),
            })?;

        stream.handle_command(StreamCommand::UpdateWatchProgress {
            user_id: cmd.user_id,
            watched_seconds: cmd.watched_seconds,
        }).await?;

        self.stream_aggregate_repo.save(&mut stream).await?;
        Ok(())
    }

    async fn get_stream(&self, stream_id: Uuid) -> Result<StreamDto, DomainError> {
        let model = self.stream_read_repo
            .find_by_id(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "Stream".to_string(),
                id: stream_id.to_string(),
            })?;

        Ok(self.map_to_dto(model).await)
    }

    async fn get_streams(&self, query: GetStreamsQuery) -> Result<Vec<StreamDto>, DomainError> {
        let models = if let Some(stream_type) = query.stream_type {
            self.stream_read_repo.find_by_type(stream_type, query.limit, query.offset).await?
        } else {
            self.stream_read_repo.find_all(query.limit, query.offset).await?
        };

        let mut dtos = Vec::new();
        for model in models {
            dtos.push(self.map_to_dto(model).await);
        }
        Ok(dtos)
    }

    async fn get_user_streams(&self, user_id: String, limit: i32, offset: i32) -> Result<Vec<StreamDto>, DomainError> {
        let models = self.stream_read_repo.find_by_user_access(&user_id, limit, offset).await?;
        
        let mut dtos = Vec::new();
        for model in models {
            dtos.push(self.map_to_dto(model).await);
        }
        Ok(dtos)
    }

    async fn get_trending_streams(&self, limit: i32) -> Result<Vec<StreamDto>, DomainError> {
        let models = self.stream_read_repo.find_trending(limit).await?;
        
        let mut dtos = Vec::new();
        for model in models {
            dtos.push(self.map_to_dto(model).await);
        }
        Ok(dtos)
    }

    async fn search_streams(&self, query: String, limit: i32, offset: i32) -> Result<Vec<StreamDto>, DomainError> {
        let models = self.stream_read_repo.search(&query, limit, offset).await?;
        
        let mut dtos = Vec::new();
        for model in models {
            dtos.push(self.map_to_dto(model).await);
        }
        Ok(dtos)
    }
}

pub struct LiveStreamApplicationService {
    live_stream_aggregate_repo: Arc<AggregateRepository<LiveStream>>,
    live_stream_read_repo: Arc<dyn LiveStreamRepository>,
}

impl LiveStreamApplicationService {
    pub fn new(
        live_stream_aggregate_repo: Arc<AggregateRepository<LiveStream>>,
        live_stream_read_repo: Arc<dyn LiveStreamRepository>,
    ) -> Self {
        Self {
            live_stream_aggregate_repo,
            live_stream_read_repo,
        }
    }

    async fn map_to_dto(&self, model: LiveStreamReadModel) -> LiveStreamDto {
        let playback_urls: Vec<(String, String)> = serde_json::from_value(model.playback_urls)
            .unwrap_or_else(|_| Vec::new());

        LiveStreamDto {
            id: model.id,
            title: model.title,
            description: model.description,
            event_type: model.event_type,
            status: model.status,
            scheduled_start: model.scheduled_start,
            stream_key: model.stream_key,
            playback_urls,
            current_viewers: model.current_viewers as u32,
            peak_viewers: model.peak_viewers as u32,
        }
    }
}

#[async_trait]
impl LiveStreamApplication for LiveStreamApplicationService {
    async fn create_live_stream(&self, cmd: CreateLiveStreamCommand) -> Result<Uuid, DomainError> {
        let mut stream = LiveStream::new(
            cmd.title.clone(),
            cmd.event_type.clone(),
            cmd.scheduled_start,
        );
        
        if let Some(desc) = cmd.description.clone() {
            stream.description = Some(desc);
        }
        
        if let Some(end) = cmd.scheduled_end {
            stream.scheduled_end = Some(end);
        }
        
        let stream_id = stream.aggregate_id();
        self.live_stream_aggregate_repo.save(&mut stream).await?;
        
        // Save to read model
        let read_model = LiveStreamReadModel {
            id: stream_id,
            title: cmd.title,
            description: cmd.description,
            event_type: format!("{:?}", cmd.event_type),
            status: "Scheduled".to_string(),
            scheduled_start: cmd.scheduled_start,
            scheduled_end: cmd.scheduled_end,
            actual_start: None,
            actual_end: None,
            sport_info: None,
            stream_key: None,
            playback_urls: serde_json::json!({}),
            current_viewers: 0,
            peak_viewers: 0,
            total_viewers: 0,
            pricing: serde_json::json!({}),
            thumbnail_url: None,
            created_at: Utc::now(),
            updated_at: Utc::now(),
        };
        
        self.live_stream_read_repo.save(&read_model).await?;
        
        Ok(stream_id)
    }

    async fn configure_live_stream(&self, cmd: ConfigureLiveStreamCommand) -> Result<(), DomainError> {
        let mut stream = self.live_stream_aggregate_repo
            .load(cmd.stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "LiveStream".to_string(),
                id: cmd.stream_id.to_string(),
            })?;

        stream.handle_command(LiveStreamCommand::ConfigureStreaming {
            streaming_config: cmd.streaming_config,
            cdn_config: cmd.cdn_config,
        }).await?;

        self.live_stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model
        if let Some(mut read_model) = self.live_stream_read_repo.find_by_id(cmd.stream_id).await? {
            read_model.status = "Preparing".to_string();
            read_model.updated_at = Utc::now();
            self.live_stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn start_live_stream(&self, stream_id: Uuid) -> Result<(), DomainError> {
        let mut stream = self.live_stream_aggregate_repo
            .load(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "LiveStream".to_string(),
                id: stream_id.to_string(),
            })?;

        stream.handle_command(LiveStreamCommand::StartStream).await?;
        self.live_stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model
        if let Some(mut read_model) = self.live_stream_read_repo.find_by_id(stream_id).await? {
            read_model.status = "Live".to_string();
            read_model.actual_start = Some(Utc::now());
            read_model.updated_at = Utc::now();
            self.live_stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn end_live_stream(&self, stream_id: Uuid) -> Result<(), DomainError> {
        let mut stream = self.live_stream_aggregate_repo
            .load(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "LiveStream".to_string(),
                id: stream_id.to_string(),
            })?;

        stream.handle_command(LiveStreamCommand::EndStream).await?;
        self.live_stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model
        if let Some(mut read_model) = self.live_stream_read_repo.find_by_id(stream_id).await? {
            read_model.status = "Ended".to_string();
            read_model.actual_end = Some(Utc::now());
            read_model.updated_at = Utc::now();
            self.live_stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn add_viewer(&self, cmd: AddViewerCommand) -> Result<Uuid, DomainError> {
        let mut stream = self.live_stream_aggregate_repo
            .load(cmd.stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "LiveStream".to_string(),
                id: cmd.stream_id.to_string(),
            })?;

        let session_id = stream.add_viewer_session(cmd.user_id, cmd.ip_address, cmd.user_agent)?;
        self.live_stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model viewer count
        if let Some(mut read_model) = self.live_stream_read_repo.find_by_id(cmd.stream_id).await? {
            read_model.current_viewers += 1;
            read_model.total_viewers += 1;
            if read_model.current_viewers > read_model.peak_viewers {
                read_model.peak_viewers = read_model.current_viewers;
            }
            read_model.updated_at = Utc::now();
            self.live_stream_read_repo.update(&read_model).await?;
        }
        
        Ok(session_id)
    }

    async fn remove_viewer(&self, stream_id: Uuid, session_id: Uuid) -> Result<(), DomainError> {
        let mut stream = self.live_stream_aggregate_repo
            .load(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "LiveStream".to_string(),
                id: stream_id.to_string(),
            })?;

        stream.handle_command(LiveStreamCommand::RemoveViewerSession { session_id }).await?;
        self.live_stream_aggregate_repo.save(&mut stream).await?;
        
        // Update read model viewer count
        if let Some(mut read_model) = self.live_stream_read_repo.find_by_id(stream_id).await? {
            read_model.current_viewers = (read_model.current_viewers - 1).max(0);
            read_model.updated_at = Utc::now();
            self.live_stream_read_repo.update(&read_model).await?;
        }
        
        Ok(())
    }

    async fn get_live_stream(&self, stream_id: Uuid) -> Result<LiveStreamDto, DomainError> {
        let model = self.live_stream_read_repo
            .find_by_id(stream_id)
            .await?
            .ok_or_else(|| DomainError::NotFound {
                resource: "LiveStream".to_string(),
                id: stream_id.to_string(),
            })?;

        Ok(self.map_to_dto(model).await)
    }

    async fn get_active_live_streams(&self, limit: i32, offset: i32) -> Result<Vec<LiveStreamDto>, DomainError> {
        let models = self.live_stream_read_repo.find_active(limit, offset).await?;
        
        let mut dtos = Vec::new();
        for model in models {
            dtos.push(self.map_to_dto(model).await);
        }
        Ok(dtos)
    }

    async fn get_scheduled_live_streams(&self, from: DateTime<Utc>, to: DateTime<Utc>) -> Result<Vec<LiveStreamDto>, DomainError> {
        let models = self.live_stream_read_repo.find_scheduled(from, to).await?;
        
        let mut dtos = Vec::new();
        for model in models {
            dtos.push(self.map_to_dto(model).await);
        }
        Ok(dtos)
    }
}