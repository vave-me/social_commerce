use async_trait::async_trait;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

use super::{
    aggregate::{Aggregate, AggregateMetadata},
    errors::DomainError,
    events::StreamEvent,
    value_objects::*,
};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Stream {
    pub metadata: AggregateMetadata,
    pub title: String,
    pub description: Option<String>,
    pub synopsis: Option<String>,
    pub stream_type: StreamType,
    pub status: StreamStatus,
    pub stream_url: Option<StreamUrl>,
    pub thumbnail_url: Option<String>,
    pub preview_url: Option<String>,
    pub duration_seconds: Option<u64>,
    pub file_size_bytes: Option<u64>,
    pub content_rating: ContentRating,
    pub qualities: Vec<StreamQuality>,
    pub subtitles: Vec<Subtitle>,
    pub audio_tracks: Vec<AudioTrack>,
    pub pricing: StreamPricing,
    pub user_access: Vec<UserAccess>,
    pub watch_progress: Vec<WatchProgress>,
    pub metadata_info: StreamMetadata,
    pub series_info: Option<SeriesInfo>,
    pub analytics: StreamAnalytics,
    pub cdn_config: Option<CDNConfig>,
    pub drm_config: Option<DRMConfig>,
    pub is_live: bool,
    pub is_premium: bool,
    pub is_exclusive: bool,
    pub is_featured: bool,
    pub published_at: Option<DateTime<Utc>>,
    pub scheduled_at: Option<DateTime<Utc>>,
    pub expires_at: Option<DateTime<Utc>>,
    
    // Event sourcing
    pending_events: Vec<StreamEvent>,
}

impl Stream {
    pub fn new(title: String, stream_type: StreamType) -> Self {
        let mut stream = Self {
            metadata: AggregateMetadata::default(),
            title,
            description: None,
            synopsis: None,
            stream_type,
            status: StreamStatus::Draft,
            stream_url: None,
            thumbnail_url: None,
            preview_url: None,
            duration_seconds: None,
            file_size_bytes: None,
            content_rating: ContentRating::Unrated,
            qualities: Vec::new(),
            subtitles: Vec::new(),
            audio_tracks: Vec::new(),
            pricing: StreamPricing {
                rental_price: None,
                purchase_price: None,
                subscription_tier: None,
                pay_per_view_price: None,
                early_access_price: None,
                is_free: false,
            },
            user_access: Vec::new(),
            watch_progress: Vec::new(),
            metadata_info: StreamMetadata {
                release_date: None,
                production_year: None,
                genres: Vec::new(),
                tags: Vec::new(),
                cast: Vec::new(),
                directors: Vec::new(),
                producers: Vec::new(),
                writers: Vec::new(),
                studio: None,
                country: None,
                language: "en".to_string(),
                awards: Vec::new(),
            },
            series_info: None,
            analytics: StreamAnalytics {
                total_views: 0,
                unique_viewers: 0,
                total_watch_time: 0,
                average_watch_percentage: 0.0,
                rating: None,
                total_ratings: 0,
                total_likes: 0,
                total_shares: 0,
                revenue: Money {
                    amount: 0,
                    currency: "USD".to_string(),
                },
            },
            cdn_config: None,
            drm_config: None,
            is_live: false,
            is_premium: false,
            is_exclusive: false,
            is_featured: false,
            published_at: None,
            scheduled_at: None,
            expires_at: None,
            pending_events: Vec::new(),
        };

        stream.add_event(StreamEvent::StreamCreated {
            stream_id: stream.metadata.id,
            title: stream.title.clone(),
            stream_type: stream.stream_type.clone(),
            created_at: stream.metadata.created_at,
        });

        stream
    }

    pub fn init_stream(
        &mut self,
        description: String,
        stream_url: StreamUrl,
        duration_seconds: u64,
        content_rating: ContentRating,
    ) -> Result<(), DomainError> {
        if self.status != StreamStatus::Draft {
            return Err(DomainError::InvalidStateTransition {
                from: format!("{:?}", self.status),
                to: "Initialized".to_string(),
            });
        }

        self.description = Some(description.clone());
        self.stream_url = Some(stream_url.clone());
        self.duration_seconds = Some(duration_seconds);
        self.content_rating = content_rating.clone();
        self.status = StreamStatus::Processing;

        self.add_event(StreamEvent::StreamInitialized {
            stream_id: self.metadata.id,
            description,
            stream_url,
            duration_seconds,
            content_rating,
        });

        Ok(())
    }

    pub fn publish_stream(&mut self) -> Result<(), DomainError> {
        if self.status != StreamStatus::Processing {
            return Err(DomainError::InvalidStateTransition {
                from: format!("{:?}", self.status),
                to: "Published".to_string(),
            });
        }

        if self.stream_url.is_none() {
            return Err(DomainError::ValidationError {
                field: "stream_url".to_string(),
                message: "Stream URL is required for publishing".to_string(),
            });
        }

        self.status = StreamStatus::Published;
        self.published_at = Some(Utc::now());

        self.add_event(StreamEvent::StreamPublished {
            stream_id: self.metadata.id,
            published_at: self.published_at.unwrap(),
        });

        Ok(())
    }

    pub fn archive_stream(&mut self) -> Result<(), DomainError> {
        if self.status != StreamStatus::Published {
            return Err(DomainError::InvalidStateTransition {
                from: format!("{:?}", self.status),
                to: "Archived".to_string(),
            });
        }

        self.status = StreamStatus::Archived;

        self.add_event(StreamEvent::StreamArchived {
            stream_id: self.metadata.id,
            archived_at: Utc::now(),
        });

        Ok(())
    }

    pub fn set_pricing(&mut self, pricing: StreamPricing) -> Result<(), DomainError> {
        self.pricing = pricing.clone();
        self.is_premium = !pricing.is_free;

        self.add_event(StreamEvent::PricingSet {
            stream_id: self.metadata.id,
            pricing,
        });

        Ok(())
    }

    pub fn grant_user_access(
        &mut self,
        user_id: String,
        access_type: AccessType,
        expires_at: Option<DateTime<Utc>>,
    ) -> Result<(), DomainError> {
        // Check if user already has access
        if self.user_access.iter().any(|a| a.user_id == user_id && a.is_active) {
            return Err(DomainError::ConflictError {
                resource: "UserAccess".to_string(),
                message: "User already has active access".to_string(),
            });
        }

        let access = UserAccess {
            user_id: user_id.clone(),
            access_type: access_type.clone(),
            granted_at: Utc::now(),
            expires_at,
            is_active: true,
        };

        self.user_access.push(access.clone());

        self.add_event(StreamEvent::UserAccessGranted {
            stream_id: self.metadata.id,
            user_id,
            access_type,
            expires_at,
        });

        Ok(())
    }

    pub fn revoke_user_access(&mut self, user_id: String) -> Result<(), DomainError> {
        let access = self.user_access
            .iter_mut()
            .find(|a| a.user_id == user_id && a.is_active)
            .ok_or_else(|| DomainError::NotFound {
                resource: "UserAccess".to_string(),
                id: user_id.clone(),
            })?;

        access.is_active = false;

        self.add_event(StreamEvent::UserAccessRevoked {
            stream_id: self.metadata.id,
            user_id,
        });

        Ok(())
    }

    pub fn update_watch_progress(
        &mut self,
        user_id: String,
        watched_seconds: u64,
    ) -> Result<(), DomainError> {
        let total_seconds = self.duration_seconds.ok_or_else(|| {
            DomainError::ValidationError {
                field: "duration_seconds".to_string(),
                message: "Stream duration not set".to_string(),
            }
        })?;

        if watched_seconds > total_seconds {
            return Err(DomainError::ValidationError {
                field: "watched_seconds".to_string(),
                message: "Watched seconds cannot exceed total duration".to_string(),
            });
        }

        let percentage = (watched_seconds as f32 / total_seconds as f32) * 100.0;
        let completed = percentage >= 95.0;

        let progress = self.watch_progress
            .iter_mut()
            .find(|p| p.user_id == user_id);

        match progress {
            Some(p) => {
                p.watched_seconds = watched_seconds;
                p.percentage = percentage;
                p.last_position = watched_seconds;
                p.updated_at = Utc::now();
                p.completed = completed;
            }
            None => {
                self.watch_progress.push(WatchProgress {
                    user_id: user_id.clone(),
                    watched_seconds,
                    total_seconds,
                    percentage,
                    last_position: watched_seconds,
                    updated_at: Utc::now(),
                    completed,
                });
            }
        }

        self.add_event(StreamEvent::WatchProgressUpdated {
            stream_id: self.metadata.id,
            user_id,
            watched_seconds,
            percentage,
            completed,
        });

        Ok(())
    }

    pub fn add_subtitle(&mut self, subtitle: Subtitle) -> Result<(), DomainError> {
        if self.subtitles.iter().any(|s| s.id == subtitle.id) {
            return Err(DomainError::ConflictError {
                resource: "Subtitle".to_string(),
                message: "Subtitle with this ID already exists".to_string(),
            });
        }

        self.subtitles.push(subtitle.clone());

        self.add_event(StreamEvent::SubtitleAdded {
            stream_id: self.metadata.id,
            subtitle,
        });

        Ok(())
    }

    pub fn add_audio_track(&mut self, audio_track: AudioTrack) -> Result<(), DomainError> {
        if self.audio_tracks.iter().any(|a| a.id == audio_track.id) {
            return Err(DomainError::ConflictError {
                resource: "AudioTrack".to_string(),
                message: "Audio track with this ID already exists".to_string(),
            });
        }

        self.audio_tracks.push(audio_track.clone());

        self.add_event(StreamEvent::AudioTrackAdded {
            stream_id: self.metadata.id,
            audio_track,
        });

        Ok(())
    }

    pub fn set_stream_qualities(&mut self, qualities: Vec<StreamQuality>) -> Result<(), DomainError> {
        if qualities.is_empty() {
            return Err(DomainError::ValidationError {
                field: "qualities".to_string(),
                message: "At least one quality must be provided".to_string(),
            });
        }

        self.qualities = qualities.clone();

        self.add_event(StreamEvent::QualitiesSet {
            stream_id: self.metadata.id,
            qualities,
        });

        Ok(())
    }

    pub fn update_metadata(&mut self, metadata: StreamMetadata) -> Result<(), DomainError> {
        self.metadata_info = metadata.clone();

        self.add_event(StreamEvent::MetadataUpdated {
            stream_id: self.metadata.id,
            metadata,
        });

        Ok(())
    }

    pub fn set_series_info(&mut self, series_info: SeriesInfo) -> Result<(), DomainError> {
        if self.stream_type != StreamType::Episode && self.stream_type != StreamType::Series {
            return Err(DomainError::ValidationError {
                field: "stream_type".to_string(),
                message: "Series info can only be set for Episode or Series types".to_string(),
            });
        }

        self.series_info = Some(series_info.clone());

        self.add_event(StreamEvent::SeriesInfoSet {
            stream_id: self.metadata.id,
            series_info,
        });

        Ok(())
    }

    fn add_event(&mut self, event: StreamEvent) {
        self.pending_events.push(event);
        self.metadata.version += 1;
        self.metadata.updated_at = Utc::now();
    }
}

#[async_trait]
impl Aggregate for Stream {
    type Command = StreamCommand;
    type Event = StreamEvent;
    type Error = DomainError;

    fn aggregate_id(&self) -> Uuid {
        self.metadata.id
    }

    fn aggregate_type() -> &'static str {
        "Stream"
    }

    fn version(&self) -> i64 {
        self.metadata.version
    }

    fn increment_version(&mut self) {
        self.metadata.version += 1;
    }

    async fn handle_command(&mut self, command: Self::Command) -> Result<Vec<Self::Event>, Self::Error> {
        match command {
            StreamCommand::InitStream { description, stream_url, duration_seconds, content_rating } => {
                self.init_stream(description, stream_url, duration_seconds, content_rating)?;
            }
            StreamCommand::PublishStream => {
                self.publish_stream()?;
            }
            StreamCommand::ArchiveStream => {
                self.archive_stream()?;
            }
            StreamCommand::SetPricing { pricing } => {
                self.set_pricing(pricing)?;
            }
            StreamCommand::GrantUserAccess { user_id, access_type, expires_at } => {
                self.grant_user_access(user_id, access_type, expires_at)?;
            }
            StreamCommand::RevokeUserAccess { user_id } => {
                self.revoke_user_access(user_id)?;
            }
            StreamCommand::UpdateWatchProgress { user_id, watched_seconds } => {
                self.update_watch_progress(user_id, watched_seconds)?;
            }
            StreamCommand::AddSubtitle { subtitle } => {
                self.add_subtitle(subtitle)?;
            }
            StreamCommand::AddAudioTrack { audio_track } => {
                self.add_audio_track(audio_track)?;
            }
            StreamCommand::SetStreamQualities { qualities } => {
                self.set_stream_qualities(qualities)?;
            }
            StreamCommand::UpdateMetadata { metadata } => {
                self.update_metadata(metadata)?;
            }
            StreamCommand::SetSeriesInfo { series_info } => {
                self.set_series_info(series_info)?;
            }
        }

        let events = self.pending_events.clone();
        Ok(events)
    }

    fn apply_event(&mut self, event: &Self::Event) {
        match event {
            StreamEvent::StreamCreated { .. } => {
                // Already handled in constructor
            }
            StreamEvent::StreamInitialized { description, stream_url, duration_seconds, content_rating, .. } => {
                self.description = Some(description.clone());
                self.stream_url = Some(stream_url.clone());
                self.duration_seconds = Some(*duration_seconds);
                self.content_rating = content_rating.clone();
                self.status = StreamStatus::Processing;
            }
            StreamEvent::StreamPublished { published_at, .. } => {
                self.status = StreamStatus::Published;
                self.published_at = Some(*published_at);
            }
            StreamEvent::StreamArchived { .. } => {
                self.status = StreamStatus::Archived;
            }
            StreamEvent::PricingSet { pricing, .. } => {
                self.pricing = pricing.clone();
                self.is_premium = !pricing.is_free;
            }
            StreamEvent::UserAccessGranted { user_id, access_type, expires_at, .. } => {
                self.user_access.push(UserAccess {
                    user_id: user_id.clone(),
                    access_type: access_type.clone(),
                    granted_at: Utc::now(),
                    expires_at: *expires_at,
                    is_active: true,
                });
            }
            StreamEvent::UserAccessRevoked { user_id, .. } => {
                if let Some(access) = self.user_access.iter_mut().find(|a| a.user_id == *user_id) {
                    access.is_active = false;
                }
            }
            StreamEvent::WatchProgressUpdated { user_id, watched_seconds, percentage, completed, .. } => {
                if let Some(progress) = self.watch_progress.iter_mut().find(|p| p.user_id == *user_id) {
                    progress.watched_seconds = *watched_seconds;
                    progress.percentage = *percentage;
                    progress.completed = *completed;
                    progress.updated_at = Utc::now();
                } else {
                    self.watch_progress.push(WatchProgress {
                        user_id: user_id.clone(),
                        watched_seconds: *watched_seconds,
                        total_seconds: self.duration_seconds.unwrap_or(0),
                        percentage: *percentage,
                        last_position: *watched_seconds,
                        updated_at: Utc::now(),
                        completed: *completed,
                    });
                }
            }
            StreamEvent::SubtitleAdded { subtitle, .. } => {
                self.subtitles.push(subtitle.clone());
            }
            StreamEvent::AudioTrackAdded { audio_track, .. } => {
                self.audio_tracks.push(audio_track.clone());
            }
            StreamEvent::QualitiesSet { qualities, .. } => {
                self.qualities = qualities.clone();
            }
            StreamEvent::MetadataUpdated { metadata, .. } => {
                self.metadata_info = metadata.clone();
            }
            StreamEvent::SeriesInfoSet { series_info, .. } => {
                self.series_info = Some(series_info.clone());
            }
        }
        
        self.metadata.version += 1;
        self.metadata.updated_at = Utc::now();
    }

    fn replay_events(&mut self, events: Vec<Self::Event>) {
        for event in events {
            self.apply_event(&event);
        }
    }

    fn pending_events(&self) -> &[Self::Event] {
        &self.pending_events
    }

    fn mark_events_committed(&mut self) {
        self.pending_events.clear();
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum StreamCommand {
    InitStream {
        description: String,
        stream_url: StreamUrl,
        duration_seconds: u64,
        content_rating: ContentRating,
    },
    PublishStream,
    ArchiveStream,
    SetPricing {
        pricing: StreamPricing,
    },
    GrantUserAccess {
        user_id: String,
        access_type: AccessType,
        expires_at: Option<DateTime<Utc>>,
    },
    RevokeUserAccess {
        user_id: String,
    },
    UpdateWatchProgress {
        user_id: String,
        watched_seconds: u64,
    },
    AddSubtitle {
        subtitle: Subtitle,
    },
    AddAudioTrack {
        audio_track: AudioTrack,
    },
    SetStreamQualities {
        qualities: Vec<StreamQuality>,
    },
    UpdateMetadata {
        metadata: StreamMetadata,
    },
    SetSeriesInfo {
        series_info: SeriesInfo,
    },
}