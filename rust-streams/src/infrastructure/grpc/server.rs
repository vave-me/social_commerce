use tonic::{transport::Server, Request, Response, Status};
use std::sync::Arc;
use uuid::Uuid;
use chrono::Utc;

use crate::application::{
    StreamApplication, LiveStreamApplication,
    CreateStreamCommand, InitStreamCommand, SetStreamPricingCommand,
    GrantUserAccessCommand, UpdateWatchProgressCommand,
    CreateLiveStreamCommand, ConfigureLiveStreamCommand, AddViewerCommand,
    GetStreamsQuery,
};

// Include the generated proto code
pub mod streams_proto {
    tonic::include_proto!("streams.v1");
}

use streams_proto::{
    streams_service_server::{StreamsService, StreamsServiceServer},
    *,
};

pub struct StreamsGrpcServer {
    stream_app: Arc<dyn StreamApplication>,
    live_stream_app: Arc<dyn LiveStreamApplication>,
}

impl StreamsGrpcServer {
    pub fn new(
        stream_app: Arc<dyn StreamApplication>,
        live_stream_app: Arc<dyn LiveStreamApplication>,
    ) -> Self {
        Self {
            stream_app,
            live_stream_app,
        }
    }

    pub fn into_service(self) -> StreamsServiceServer<Self> {
        StreamsServiceServer::new(self)
    }
}

#[tonic::async_trait]
impl StreamsService for StreamsGrpcServer {
    async fn create_stream(
        &self,
        request: Request<CreateStreamRequest>,
    ) -> Result<Response<CreateStreamResponse>, Status> {
        let req = request.into_inner();
        
        let command = CreateStreamCommand {
            title: req.title,
            stream_type: convert_stream_type(req.stream_type())?,
        };

        let stream_id = self.stream_app
            .create_stream(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(CreateStreamResponse {
            stream_id: stream_id.to_string(),
        }))
    }

    async fn init_stream(
        &self,
        request: Request<InitStreamRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let stream_url = req.stream_url
            .ok_or_else(|| Status::invalid_argument("stream_url is required"))?;

        let command = InitStreamCommand {
            stream_id,
            description: req.description,
            stream_url: convert_stream_url(stream_url)?,
            duration_seconds: req.duration_seconds,
            content_rating: convert_content_rating(req.content_rating())?,
        };

        self.stream_app
            .init_stream(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn publish_stream(
        &self,
        request: Request<PublishStreamRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        self.stream_app
            .publish_stream(stream_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn archive_stream(
        &self,
        request: Request<ArchiveStreamRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        self.stream_app
            .archive_stream(stream_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn set_stream_pricing(
        &self,
        request: Request<SetStreamPricingRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let pricing = req.pricing
            .ok_or_else(|| Status::invalid_argument("pricing is required"))?;

        let command = SetStreamPricingCommand {
            stream_id,
            pricing: convert_pricing(pricing)?,
        };

        self.stream_app
            .set_stream_pricing(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn grant_user_access(
        &self,
        request: Request<GrantUserAccessRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let expires_at = req.expires_at.map(|ts| {
            chrono::DateTime::from_timestamp(ts.seconds, ts.nanos as u32)
                .unwrap_or_else(|| Utc::now())
        });

        let command = GrantUserAccessCommand {
            stream_id,
            user_id: req.user_id,
            access_type: convert_access_type(req.access_type())?,
            expires_at,
        };

        self.stream_app
            .grant_user_access(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn revoke_user_access(
        &self,
        request: Request<RevokeUserAccessRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        self.stream_app
            .revoke_user_access(stream_id, req.user_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn update_watch_progress(
        &self,
        request: Request<UpdateWatchProgressRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let command = UpdateWatchProgressCommand {
            stream_id,
            user_id: req.user_id,
            watched_seconds: req.watched_seconds,
        };

        self.stream_app
            .update_watch_progress(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn get_stream(
        &self,
        request: Request<GetStreamRequest>,
    ) -> Result<Response<GetStreamResponse>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let stream_dto = self.stream_app
            .get_stream(stream_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(GetStreamResponse {
            stream: Some(convert_stream_to_proto(stream_dto)),
        }))
    }

    async fn get_streams(
        &self,
        request: Request<GetStreamsRequest>,
    ) -> Result<Response<GetStreamsResponse>, Status> {
        let req = request.into_inner();
        
        let query = GetStreamsQuery {
            stream_type: if req.stream_type() != StreamType::Unspecified {
                Some(convert_stream_type(req.stream_type())?)
            } else {
                None
            },
            limit: req.limit,
            offset: req.offset,
            sort_by: None,
            filter: None,
        };

        let streams = self.stream_app
            .get_streams(query)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        let proto_streams: Vec<Stream> = streams.into_iter()
            .map(convert_stream_to_proto)
            .collect();

        Ok(Response::new(GetStreamsResponse {
            streams: proto_streams,
            total: 0, // Would need to implement count query
            has_more: false,
        }))
    }

    async fn get_user_streams(
        &self,
        request: Request<GetUserStreamsRequest>,
    ) -> Result<Response<GetStreamsResponse>, Status> {
        let req = request.into_inner();

        let streams = self.stream_app
            .get_user_streams(req.user_id, req.limit, req.offset)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        let proto_streams: Vec<Stream> = streams.into_iter()
            .map(convert_stream_to_proto)
            .collect();

        Ok(Response::new(GetStreamsResponse {
            streams: proto_streams,
            total: 0,
            has_more: false,
        }))
    }

    async fn get_trending_streams(
        &self,
        request: Request<GetTrendingStreamsRequest>,
    ) -> Result<Response<GetStreamsResponse>, Status> {
        let req = request.into_inner();

        let streams = self.stream_app
            .get_trending_streams(req.limit)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        let proto_streams: Vec<Stream> = streams.into_iter()
            .map(convert_stream_to_proto)
            .collect();

        Ok(Response::new(GetStreamsResponse {
            streams: proto_streams,
            total: 0,
            has_more: false,
        }))
    }

    async fn search_streams(
        &self,
        request: Request<SearchStreamsRequest>,
    ) -> Result<Response<GetStreamsResponse>, Status> {
        let req = request.into_inner();

        let streams = self.stream_app
            .search_streams(req.query, req.limit, req.offset)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        let proto_streams: Vec<Stream> = streams.into_iter()
            .map(convert_stream_to_proto)
            .collect();

        Ok(Response::new(GetStreamsResponse {
            streams: proto_streams,
            total: 0,
            has_more: false,
        }))
    }

    async fn create_live_stream(
        &self,
        request: Request<CreateLiveStreamRequest>,
    ) -> Result<Response<CreateLiveStreamResponse>, Status> {
        let req = request.into_inner();

        let scheduled_start = req.scheduled_start
            .ok_or_else(|| Status::invalid_argument("scheduled_start is required"))?;
        
        let scheduled_start = chrono::DateTime::from_timestamp(scheduled_start.seconds, scheduled_start.nanos as u32)
            .ok_or_else(|| Status::invalid_argument("Invalid scheduled_start timestamp"))?;

        let scheduled_end = req.scheduled_end.map(|ts| {
            chrono::DateTime::from_timestamp(ts.seconds, ts.nanos as u32)
                .unwrap_or_else(|| Utc::now())
        });

        let command = CreateLiveStreamCommand {
            title: req.title,
            event_type: convert_live_event_type(req.event_type())?,
            scheduled_start,
            scheduled_end,
            description: if req.description.is_empty() { None } else { Some(req.description) },
        };

        let stream_id = self.live_stream_app
            .create_live_stream(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(CreateLiveStreamResponse {
            stream_id: stream_id.to_string(),
        }))
    }

    async fn configure_live_stream(
        &self,
        request: Request<ConfigureLiveStreamRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let streaming_config = req.streaming_config
            .ok_or_else(|| Status::invalid_argument("streaming_config is required"))?;
        
        let cdn_config = req.cdn_config
            .ok_or_else(|| Status::invalid_argument("cdn_config is required"))?;

        let command = ConfigureLiveStreamCommand {
            stream_id,
            streaming_config: convert_streaming_config(streaming_config)?,
            cdn_config: convert_cdn_config(cdn_config)?,
        };

        self.live_stream_app
            .configure_live_stream(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn start_live_stream(
        &self,
        request: Request<StartLiveStreamRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        self.live_stream_app
            .start_live_stream(stream_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn end_live_stream(
        &self,
        request: Request<EndLiveStreamRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        self.live_stream_app
            .end_live_stream(stream_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn add_viewer(
        &self,
        request: Request<AddViewerRequest>,
    ) -> Result<Response<AddViewerResponse>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let command = AddViewerCommand {
            stream_id,
            user_id: if req.user_id.is_empty() { None } else { Some(req.user_id) },
            ip_address: req.ip_address,
            user_agent: req.user_agent,
        };

        let session_id = self.live_stream_app
            .add_viewer(command)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(AddViewerResponse {
            session_id: session_id.to_string(),
        }))
    }

    async fn remove_viewer(
        &self,
        request: Request<RemoveViewerRequest>,
    ) -> Result<Response<()>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;
        
        let session_id = Uuid::parse_str(&req.session_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        self.live_stream_app
            .remove_viewer(stream_id, session_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(()))
    }

    async fn get_live_stream(
        &self,
        request: Request<GetLiveStreamRequest>,
    ) -> Result<Response<GetLiveStreamResponse>, Status> {
        let req = request.into_inner();
        
        let stream_id = Uuid::parse_str(&req.stream_id)
            .map_err(|e| Status::invalid_argument(e.to_string()))?;

        let stream_dto = self.live_stream_app
            .get_live_stream(stream_id)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(GetLiveStreamResponse {
            stream: Some(convert_live_stream_to_proto(stream_dto)),
        }))
    }

    async fn get_active_live_streams(
        &self,
        request: Request<GetActiveLiveStreamsRequest>,
    ) -> Result<Response<GetLiveStreamsResponse>, Status> {
        let req = request.into_inner();

        let streams = self.live_stream_app
            .get_active_live_streams(req.limit, req.offset)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        let proto_streams: Vec<LiveStream> = streams.into_iter()
            .map(convert_live_stream_to_proto)
            .collect();

        Ok(Response::new(GetLiveStreamsResponse {
            streams: proto_streams,
            total: 0,
        }))
    }

    async fn get_scheduled_live_streams(
        &self,
        request: Request<GetScheduledLiveStreamsRequest>,
    ) -> Result<Response<GetLiveStreamsResponse>, Status> {
        let req = request.into_inner();

        let from = req.from
            .ok_or_else(|| Status::invalid_argument("from is required"))?;
        let from = chrono::DateTime::from_timestamp(from.seconds, from.nanos as u32)
            .ok_or_else(|| Status::invalid_argument("Invalid from timestamp"))?;

        let to = req.to
            .ok_or_else(|| Status::invalid_argument("to is required"))?;
        let to = chrono::DateTime::from_timestamp(to.seconds, to.nanos as u32)
            .ok_or_else(|| Status::invalid_argument("Invalid to timestamp"))?;

        let streams = self.live_stream_app
            .get_scheduled_live_streams(from, to)
            .await
            .map_err(|e| Status::internal(e.to_string()))?;

        let proto_streams: Vec<LiveStream> = streams.into_iter()
            .map(convert_live_stream_to_proto)
            .collect();

        Ok(Response::new(GetLiveStreamsResponse {
            streams: proto_streams,
            total: 0,
        }))
    }
}

// Converter functions
fn convert_stream_type(proto: StreamType) -> Result<crate::domain::StreamType, Status> {
    match proto {
        StreamType::Movie => Ok(crate::domain::StreamType::Movie),
        StreamType::Series => Ok(crate::domain::StreamType::Series),
        StreamType::Episode => Ok(crate::domain::StreamType::Episode),
        StreamType::Documentary => Ok(crate::domain::StreamType::Documentary),
        StreamType::Sport => Ok(crate::domain::StreamType::Sport),
        StreamType::Event => Ok(crate::domain::StreamType::Event),
        StreamType::Course => Ok(crate::domain::StreamType::Course),
        StreamType::Podcast => Ok(crate::domain::StreamType::Podcast),
        StreamType::Music => Ok(crate::domain::StreamType::Music),
        StreamType::Other => Ok(crate::domain::StreamType::Other),
        StreamType::Unspecified => Err(Status::invalid_argument("stream_type is required")),
    }
}

fn convert_content_rating(proto: ContentRating) -> Result<crate::domain::ContentRating, Status> {
    match proto {
        ContentRating::G => Ok(crate::domain::ContentRating::G),
        ContentRating::Pg => Ok(crate::domain::ContentRating::PG),
        ContentRating::Pg13 => Ok(crate::domain::ContentRating::PG13),
        ContentRating::R => Ok(crate::domain::ContentRating::R),
        ContentRating::Nc17 => Ok(crate::domain::ContentRating::NC17),
        ContentRating::Unrated => Ok(crate::domain::ContentRating::Unrated),
        ContentRating::Unspecified => Err(Status::invalid_argument("content_rating is required")),
    }
}

fn convert_access_type(proto: AccessType) -> Result<crate::domain::AccessType, Status> {
    match proto {
        AccessType::Rental => Ok(crate::domain::AccessType::Rental),
        AccessType::Purchase => Ok(crate::domain::AccessType::Purchase),
        AccessType::Subscription => Ok(crate::domain::AccessType::Subscription),
        AccessType::PayPerView => Ok(crate::domain::AccessType::PayPerView),
        AccessType::EarlyAccess => Ok(crate::domain::AccessType::EarlyAccess),
        AccessType::Free => Ok(crate::domain::AccessType::Free),
        AccessType::Unspecified => Err(Status::invalid_argument("access_type is required")),
    }
}

fn convert_stream_protocol(proto: StreamProtocol) -> Result<crate::domain::StreamProtocol, Status> {
    match proto {
        StreamProtocol::Hls => Ok(crate::domain::StreamProtocol::HLS),
        StreamProtocol::Dash => Ok(crate::domain::StreamProtocol::DASH),
        StreamProtocol::Rtmp => Ok(crate::domain::StreamProtocol::RTMP),
        StreamProtocol::Srt => Ok(crate::domain::StreamProtocol::SRT),
        StreamProtocol::Webrtc => Ok(crate::domain::StreamProtocol::WebRTC),
        StreamProtocol::Http => Ok(crate::domain::StreamProtocol::HTTP),
        StreamProtocol::Unspecified => Err(Status::invalid_argument("protocol is required")),
    }
}

fn convert_live_event_type(proto: LiveEventType) -> Result<crate::domain::events::LiveEventType, Status> {
    match proto {
        LiveEventType::Sports => Ok(crate::domain::events::LiveEventType::Sports),
        LiveEventType::Concert => Ok(crate::domain::events::LiveEventType::Concert),
        LiveEventType::Conference => Ok(crate::domain::events::LiveEventType::Conference),
        LiveEventType::Gaming => Ok(crate::domain::events::LiveEventType::Gaming),
        LiveEventType::News => Ok(crate::domain::events::LiveEventType::News),
        LiveEventType::Educational => Ok(crate::domain::events::LiveEventType::Educational),
        LiveEventType::Other => Ok(crate::domain::events::LiveEventType::Other),
        LiveEventType::Unspecified => Err(Status::invalid_argument("event_type is required")),
    }
}

fn convert_stream_url(proto: StreamUrl) -> Result<crate::domain::StreamUrl, Status> {
    Ok(crate::domain::StreamUrl {
        url: proto.url,
        protocol: convert_stream_protocol(proto.protocol())?,
        cdn_url: if proto.cdn_url.is_empty() { None } else { Some(proto.cdn_url) },
        backup_urls: proto.backup_urls,
    })
}

fn convert_pricing(proto: StreamPricing) -> Result<crate::domain::StreamPricing, Status> {
    Ok(crate::domain::StreamPricing {
        rental_price: proto.rental_price.map(|m| crate::domain::Money {
            amount: m.amount,
            currency: m.currency,
        }),
        purchase_price: proto.purchase_price.map(|m| crate::domain::Money {
            amount: m.amount,
            currency: m.currency,
        }),
        subscription_tier: if proto.subscription_tier.is_empty() { 
            None 
        } else { 
            Some(match proto.subscription_tier.as_str() {
                "Basic" => crate::domain::SubscriptionTier::Basic,
                "Standard" => crate::domain::SubscriptionTier::Standard,
                "Premium" => crate::domain::SubscriptionTier::Premium,
                _ => crate::domain::SubscriptionTier::Free,
            })
        },
        pay_per_view_price: proto.pay_per_view_price.map(|m| crate::domain::Money {
            amount: m.amount,
            currency: m.currency,
        }),
        early_access_price: proto.early_access_price.map(|m| crate::domain::Money {
            amount: m.amount,
            currency: m.currency,
        }),
        is_free: proto.is_free,
    })
}

fn convert_streaming_config(proto: StreamingConfig) -> Result<crate::domain::events::StreamingConfig, Status> {
    Ok(crate::domain::events::StreamingConfig {
        ingest_protocol: convert_stream_protocol(proto.ingest_protocol())?,
        output_protocols: proto.output_protocols
            .into_iter()
            .map(|p| convert_stream_protocol(StreamProtocol::try_from(p).unwrap()))
            .collect::<Result<Vec<_>, _>>()?,
        bitrates: proto.bitrates,
        resolutions: proto.resolutions.into_iter().map(|r| crate::domain::Resolution {
            width: r.width,
            height: r.height,
        }).collect(),
        keyframe_interval: proto.keyframe_interval,
        segment_duration: proto.segment_duration,
        buffer_size: proto.buffer_size,
    })
}

fn convert_cdn_config(proto: CdnConfig) -> Result<crate::domain::CDNConfig, Status> {
    Ok(crate::domain::CDNConfig {
        provider: match proto.provider.as_str() {
            "Cloudflare" => crate::domain::CDNProvider::Cloudflare,
            "Akamai" => crate::domain::CDNProvider::Akamai,
            "Fastly" => crate::domain::CDNProvider::Fastly,
            "CloudFront" => crate::domain::CDNProvider::CloudFront,
            other => crate::domain::CDNProvider::Custom(other.to_string()),
        },
        edge_locations: proto.edge_locations,
        cache_ttl: proto.cache_ttl,
        failover_urls: proto.failover_urls,
        geo_restrictions: Vec::new(),
    })
}

fn convert_stream_to_proto(dto: crate::application::StreamDto) -> Stream {
    Stream {
        id: dto.id.to_string(),
        title: dto.title,
        description: dto.description.unwrap_or_default(),
        stream_type: match dto.stream_type {
            crate::domain::StreamType::Movie => StreamType::Movie.into(),
            crate::domain::StreamType::Series => StreamType::Series.into(),
            crate::domain::StreamType::Episode => StreamType::Episode.into(),
            crate::domain::StreamType::Documentary => StreamType::Documentary.into(),
            crate::domain::StreamType::Sport => StreamType::Sport.into(),
            crate::domain::StreamType::Event => StreamType::Event.into(),
            crate::domain::StreamType::Course => StreamType::Course.into(),
            crate::domain::StreamType::Podcast => StreamType::Podcast.into(),
            crate::domain::StreamType::Music => StreamType::Music.into(),
            crate::domain::StreamType::Other => StreamType::Other.into(),
        },
        status: match dto.status {
            crate::domain::StreamStatus::Draft => StreamStatus::Draft.into(),
            crate::domain::StreamStatus::Processing => StreamStatus::Processing.into(),
            crate::domain::StreamStatus::Published => StreamStatus::Published.into(),
            crate::domain::StreamStatus::Archived => StreamStatus::Archived.into(),
            crate::domain::StreamStatus::Failed => StreamStatus::Failed.into(),
        },
        stream_url: dto.stream_url.unwrap_or_default(),
        thumbnail_url: dto.thumbnail_url.unwrap_or_default(),
        duration_seconds: dto.duration_seconds.unwrap_or(0),
        content_rating: match dto.content_rating {
            crate::domain::ContentRating::G => ContentRating::G.into(),
            crate::domain::ContentRating::PG => ContentRating::Pg.into(),
            crate::domain::ContentRating::PG13 => ContentRating::Pg13.into(),
            crate::domain::ContentRating::R => ContentRating::R.into(),
            crate::domain::ContentRating::NC17 => ContentRating::Nc17.into(),
            crate::domain::ContentRating::Unrated => ContentRating::Unrated.into(),
        },
        pricing: Some(StreamPricing {
            rental_price: dto.pricing.rental_price.map(|m| Money {
                amount: m.amount,
                currency: m.currency,
            }),
            purchase_price: dto.pricing.purchase_price.map(|m| Money {
                amount: m.amount,
                currency: m.currency,
            }),
            subscription_tier: dto.pricing.subscription_tier.map(|t| format!("{:?}", t)).unwrap_or_default(),
            pay_per_view_price: dto.pricing.pay_per_view_price.map(|m| Money {
                amount: m.amount,
                currency: m.currency,
            }),
            early_access_price: dto.pricing.early_access_price.map(|m| Money {
                amount: m.amount,
                currency: m.currency,
            }),
            is_free: dto.pricing.is_free,
        }),
        is_premium: dto.is_premium,
        published_at: dto.published_at.map(|dt| prost_types::Timestamp {
            seconds: dt.timestamp(),
            nanos: dt.timestamp_subsec_nanos() as i32,
        }),
        created_at: Some(prost_types::Timestamp {
            seconds: Utc::now().timestamp(),
            nanos: 0,
        }),
        updated_at: Some(prost_types::Timestamp {
            seconds: Utc::now().timestamp(),
            nanos: 0,
        }),
    }
}

fn convert_live_stream_to_proto(dto: crate::application::LiveStreamDto) -> LiveStream {
    let mut playback_urls = std::collections::HashMap::new();
    for (protocol, url) in dto.playback_urls {
        playback_urls.insert(protocol, url);
    }

    LiveStream {
        id: dto.id.to_string(),
        title: dto.title,
        description: dto.description.unwrap_or_default(),
        event_type: match dto.event_type.as_str() {
            "Sports" => LiveEventType::Sports.into(),
            "Concert" => LiveEventType::Concert.into(),
            "Conference" => LiveEventType::Conference.into(),
            "Gaming" => LiveEventType::Gaming.into(),
            "News" => LiveEventType::News.into(),
            "Educational" => LiveEventType::Educational.into(),
            _ => LiveEventType::Other.into(),
        },
        status: dto.status,
        scheduled_start: Some(prost_types::Timestamp {
            seconds: dto.scheduled_start.timestamp(),
            nanos: dto.scheduled_start.timestamp_subsec_nanos() as i32,
        }),
        stream_key: dto.stream_key.unwrap_or_default(),
        playback_urls,
        current_viewers: dto.current_viewers,
        peak_viewers: dto.peak_viewers,
        created_at: Some(prost_types::Timestamp {
            seconds: Utc::now().timestamp(),
            nanos: 0,
        }),
    }
}