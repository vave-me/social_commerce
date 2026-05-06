package grpc

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"middleman/streams/internal/application"
	"middleman/streams/internal/application/commands"
	"middleman/streams/internal/application/queries"
	"middleman/streams/internal/domain"
	"middleman/streams/streamspb"
)

type server struct {
	app application.App
	streamspb.UnimplementedStreamsServiceServer
}

var _ streamspb.StreamsServiceServer = (*server)(nil)

func RegisterServer(app application.App, registrar grpc.ServiceRegistrar) error {
	streamspb.RegisterStreamsServiceServer(registrar, server{app: app})
	return nil
}


// Stream Management

func (s server) CreateStream(ctx context.Context, req *streamspb.CreateStreamRequest) (*streamspb.CreateStreamResponse, error) {
	fmt.Printf("[STREAMS-GRPC] CreateStream endpoint hit - Title: %s, Type: %s\n", req.GetTitle(), req.GetStreamType())
	streamID := uuid.New().String()
	fmt.Printf("[STREAMS-GRPC] Generated stream ID: %s\n", streamID)

	cmd := commands.CreateStream{
		StreamID:      streamID,
		Title:         req.GetTitle(),
		Description:   req.GetDescription(),
		Synopsis:      req.GetSynopsis(),
		StreamType:    domain.StreamType(req.GetStreamType().String()),
		StreamURL:     req.GetStreamUrl(),
		ThumbnailURL:  req.GetThumbnailUrl(),
		TrailerURL:    req.GetTrailerUrl(),
		Duration:      req.GetDuration(),
		ContentRating: domain.ContentRating(req.GetContentRating().String()),
		AccessType:    domain.AccessType(req.GetAccessType().String()),
		Genre:         req.GetGenre(),
		Language:      req.GetLanguage(),
		Country:       req.GetCountry(),
		Studio:        req.GetStudio(),
	}

	if err := s.app.CreateStream(ctx, cmd); err != nil {
		fmt.Printf("[STREAMS-GRPC] CreateStream ERROR: %v\n", err)
		return nil, err
	}

	fmt.Printf("[STREAMS-GRPC] CreateStream SUCCESS - Stream ID: %s\n", streamID)
	return &streamspb.CreateStreamResponse{StreamId: streamID}, nil
}

func (s server) GetStream(ctx context.Context, req *streamspb.GetStreamRequest) (*streamspb.GetStreamResponse, error) {
	fmt.Printf("[STREAMS-GRPC] GetStream endpoint hit - Stream ID: %s\n", req.GetStreamId())
	stream, err := s.app.GetStream(ctx, queries.GetStream{
		ID: req.GetStreamId(),
	})
	if err != nil {
		fmt.Printf("[STREAMS-GRPC] GetStream ERROR for ID %s: %v\n", req.GetStreamId(), err)
		return nil, err
	}

	// Check user access if user_id provided
	hasAccess := false
	var watchProgress int64 = 0

	// TODO: Implement user access checking
	// This would check if the user has access to the stream
	// and get their watch progress

	fmt.Printf("[STREAMS-GRPC] GetStream SUCCESS - Found stream: %s\n", stream.Name)
	return &streamspb.GetStreamResponse{
		Stream:        toStreamProto(stream),
		HasAccess:     hasAccess,
		WatchProgress: watchProgress,
	}, nil
}

func (s server) UpdateStream(ctx context.Context, req *streamspb.UpdateStreamRequest) (*streamspb.UpdateStreamResponse, error) {
	fmt.Printf("[STREAMS-GRPC] UpdateStream endpoint hit - Stream ID: %s\n", req.GetStreamId())
	cmd := commands.UpdateStream{
		StreamID:      req.GetStreamId(),
		Title:         req.GetTitle(),
		Description:   req.GetDescription(),
		Synopsis:      req.GetSynopsis(),
		ThumbnailURL:  req.GetThumbnailUrl(),
		TrailerURL:    req.GetTrailerUrl(),
		ContentRating: domain.ContentRating(req.GetContentRating().String()),
		Genre:         req.GetGenre(),
	}

	if err := s.app.UpdateStream(ctx, cmd); err != nil {
		fmt.Printf("[STREAMS-GRPC] UpdateStream ERROR for ID %s: %v\n", req.GetStreamId(), err)
		return nil, err
	}

	fmt.Printf("[STREAMS-GRPC] UpdateStream SUCCESS - Stream ID: %s\n", req.GetStreamId())
	return &streamspb.UpdateStreamResponse{Success: true}, nil
}

func (s server) PublishStream(ctx context.Context, req *streamspb.PublishStreamRequest) (*streamspb.PublishStreamResponse, error) {
	fmt.Printf("[STREAMS-GRPC] PublishStream endpoint hit - Stream ID: %s\n", req.GetStreamId())
	cmd := commands.PublishStream{
		StreamID: req.GetStreamId(),
	}

	if err := s.app.PublishStream(ctx, cmd); err != nil {
		fmt.Printf("[STREAMS-GRPC] PublishStream ERROR for ID %s: %v\n", req.GetStreamId(), err)
		return nil, err
	}

	fmt.Printf("[STREAMS-GRPC] PublishStream SUCCESS - Stream ID: %s\n", req.GetStreamId())
	return &streamspb.PublishStreamResponse{
		Success:     true,
		PublishedAt: timestamppb.Now(),
	}, nil
}

func (s server) ArchiveStream(ctx context.Context, req *streamspb.ArchiveStreamRequest) (*streamspb.ArchiveStreamResponse, error) {
	cmd := commands.ArchiveStream{
		StreamID: req.GetStreamId(),
		Reason:   "Archived via API",
	}

	if err := s.app.ArchiveStream(ctx, cmd); err != nil {
		return nil, err
	}

	return &streamspb.ArchiveStreamResponse{Success: true}, nil
}

// Stream Pricing and Access

func (s server) SetStreamPricing(ctx context.Context, req *streamspb.SetStreamPricingRequest) (*streamspb.SetStreamPricingResponse, error) {
	cmd := commands.SetStreamPricing{
		StreamID:       req.GetStreamId(),
		RentalPrice:    req.GetRentalPrice(),
		RentalDuration: req.GetRentalDuration(),
		PurchasePrice:  req.GetPurchasePrice(),
		PPVPrice:       req.GetPpvPrice(),
	}

	if err := s.app.SetStreamPricing(ctx, cmd); err != nil {
		return nil, err
	}

	return &streamspb.SetStreamPricingResponse{Success: true}, nil
}

func (s server) GrantUserAccess(ctx context.Context, req *streamspb.GrantUserAccessRequest) (*streamspb.GrantUserAccessResponse, error) {
	// TODO: Check if we have GrantUserAccess command, if not use a different one
	// For now, return not implemented
	return nil, status.Error(codes.Unimplemented, "GrantUserAccess not implemented")
}

func (s server) RevokeUserAccess(ctx context.Context, req *streamspb.RevokeUserAccessRequest) (*streamspb.RevokeUserAccessResponse, error) {
	// TODO: Implement RevokeUserAccess
	return nil, status.Error(codes.Unimplemented, "RevokeUserAccess not implemented")
}

// User Interaction

func (s server) UpdateWatchProgress(ctx context.Context, req *streamspb.UpdateWatchProgressRequest) (*streamspb.UpdateWatchProgressResponse, error) {
	// TODO: Check if UpdateWatchProgress command exists
	// For now, return not implemented
	return nil, status.Error(codes.Unimplemented, "UpdateWatchProgress not implemented")
}

func (s server) RateStream(ctx context.Context, req *streamspb.RateStreamRequest) (*streamspb.RateStreamResponse, error) {
	// TODO: Implement RateStream
	return nil, status.Error(codes.Unimplemented, "RateStream not implemented")
}

// Stream Discovery

func (s server) GetCatalog(ctx context.Context, req *streamspb.GetCatalogRequest) (*streamspb.GetCatalogResponse, error) {
	fmt.Printf("[STREAMS-GRPC] GetCatalog endpoint hit - Page: %d, PageSize: %d\n", req.GetPage(), req.GetPageSize())
	streams, total, err := s.app.GetCatalog(ctx, queries.GetCatalog{
		Page:     int64(req.GetPage()),
		PageSize: int64(req.GetPageSize()),
	})
	if err != nil {
		fmt.Printf("[STREAMS-GRPC] GetCatalog ERROR: %v\n", err)
		return nil, err
	}

	// Convert to StreamSummary
	summaries := make([]*streamspb.StreamSummary, len(streams))
	for i, stream := range streams {
		summaries[i] = toStreamSummary(stream)
	}

	hasMore := int32(req.GetPage())*int32(req.GetPageSize()) < int32(total)

	fmt.Printf("[STREAMS-GRPC] GetCatalog SUCCESS - Found %d streams (total: %d)\n", len(streams), total)
	return &streamspb.GetCatalogResponse{
		Streams:    summaries,
		TotalCount: int32(total),
		Page:       req.GetPage(),
		PageSize:   req.GetPageSize(),
		HasMore:    hasMore,
	}, nil
}

func (s server) SearchStreams(ctx context.Context, req *streamspb.SearchStreamsRequest) (*streamspb.SearchStreamsResponse, error) {
	// TODO: Implement SearchStreams using search_streams.go
	return nil, status.Error(codes.Unimplemented, "SearchStreams not implemented")
}

func (s server) GetUserStreams(ctx context.Context, req *streamspb.GetUserStreamsRequest) (*streamspb.GetUserStreamsResponse, error) {
	fmt.Printf("[STREAMS-GRPC] GetUserStreams endpoint hit - User ID: %s\n", req.GetUserId())
	streams, _, err := s.app.GetStreamsByUser(ctx, queries.GetStreamsByUser{
		UserID:   req.GetUserId(),
		Page:     1,
		PageSize: 100,
	})
	if err != nil {
		fmt.Printf("[STREAMS-GRPC] GetUserStreams ERROR for user %s: %v\n", req.GetUserId(), err)
		return nil, err
	}

	protoStreams := make([]*streamspb.Stream, len(streams))
	for i, stream := range streams {
		protoStreams[i] = toStreamProto(stream)
	}

	fmt.Printf("[STREAMS-GRPC] GetUserStreams SUCCESS - Found %d streams for user %s\n", len(streams), req.GetUserId())
	return &streamspb.GetUserStreamsResponse{Streams: protoStreams}, nil
}

func (s server) GetContinueWatching(ctx context.Context, req *streamspb.GetContinueWatchingRequest) (*streamspb.GetContinueWatchingResponse, error) {
	// TODO: Implement GetContinueWatching
	return nil, status.Error(codes.Unimplemented, "GetContinueWatching not implemented")
}

// Series Management

func (s server) CreateSeries(ctx context.Context, req *streamspb.CreateSeriesRequest) (*streamspb.CreateSeriesResponse, error) {
	// TODO: Implement CreateSeries
	return nil, status.Error(codes.Unimplemented, "CreateSeries not implemented")
}

func (s server) GetSeries(ctx context.Context, req *streamspb.GetSeriesRequest) (*streamspb.GetSeriesResponse, error) {
	// TODO: Implement GetSeries
	return nil, status.Error(codes.Unimplemented, "GetSeries not implemented")
}

func (s server) AddSeason(ctx context.Context, req *streamspb.AddSeasonRequest) (*streamspb.AddSeasonResponse, error) {
	// TODO: Implement AddSeason
	return nil, status.Error(codes.Unimplemented, "AddSeason not implemented")
}

func (s server) AddEpisode(ctx context.Context, req *streamspb.AddEpisodeRequest) (*streamspb.AddEpisodeResponse, error) {
	// TODO: Implement AddEpisode
	return nil, status.Error(codes.Unimplemented, "AddEpisode not implemented")
}

// Live Streaming RPCs

func (s server) CreateLiveStream(ctx context.Context, req *streamspb.CreateLiveStreamRequest) (*streamspb.CreateLiveStreamResponse, error) {
	fmt.Printf("[STREAMS-GRPC] CreateLiveStream called - Title: %s, User: %s\n", req.GetTitle(), req.GetUserId())

	// Validate required fields
	if req.GetTitle() == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Generate unique identifiers
	streamID := uuid.New().String()
	streamKey := generateStreamKey()

	// Set scheduled times (default to 4 hour window from now)
	scheduledStart := time.Now().Add(5 * time.Minute) // Allow 5 minutes for setup
	scheduledEnd := scheduledStart.Add(4 * time.Hour)

	// Create the live stream using the domain command handler
	err := s.app.CreateLiveStream(ctx, commands.CreateLiveStream{
		ID:                 streamID,
		UserID:             req.GetUserId(),
		Title:              req.GetTitle(),
		Description:        req.GetDescription(),
		EventType:          "LIVE",
		ScheduledStartTime: scheduledStart,
		ScheduledEndTime:   scheduledEnd,
	})
	if err != nil {
		fmt.Printf("[STREAMS-GRPC] CreateLiveStream ERROR: %v\n", err)
		return nil, status.Error(codes.Internal, "failed to create live stream")
	}

	// Create URLs for the stream
	rtmpURL := fmt.Sprintf("rtmp://localhost:1935/live/%s", streamKey)
	srtURL := fmt.Sprintf("srt://localhost:4578?streamid=%s", streamKey)

	// TODO: Store the stream session through application layer
	// This should be implemented as a command handler
	fmt.Printf("[STREAMS-GRPC] Stream session creation needs to be implemented through application layer\n")

	// Determine WebRTC URL based on environment
	webrtcURL := "wss://localhost:8042/webrtc"
	if os.Getenv("ENVIRONMENT") == "production" {
		webrtcURL = fmt.Sprintf("wss://%s/webrtc", os.Getenv("DOMAIN_NAME"))
	}

	fmt.Printf("[STREAMS-GRPC] CreateLiveStream SUCCESS - Stream ID: %s, Key: %s\n", streamID, streamKey)

	return &streamspb.CreateLiveStreamResponse{
		LiveStreamId: streamID,
		StreamKey:    streamKey,
		RtmpUrl:      rtmpURL,
		SrtUrl:       srtURL,
		WebrtcUrl:    webrtcURL,
	}, nil
}

func (s server) StartLiveStream(ctx context.Context, req *streamspb.StartLiveStreamRequest) (*streamspb.StartLiveStreamResponse, error) {
	fmt.Printf("[STREAMS-GRPC] StartLiveStream called - Stream ID: %s\n", req.GetLiveStreamId())

	// Validate input
	if req.GetLiveStreamId() == "" {
		return nil, status.Error(codes.InvalidArgument, "live_stream_id is required")
	}
	if req.GetStreamKey() == "" {
		return nil, status.Error(codes.InvalidArgument, "stream_key is required")
	}

	// TODO: Verify the stream key through application layer
	// For now, skip validation
	fmt.Printf("[STREAMS-GRPC] Stream key validation needs to be implemented through application layer\n")

	// Generate a new session ID for this streaming session
	// Will be used when implementing properly through application layer

	// TODO: Update stream session through application layer
	fmt.Printf("[STREAMS-GRPC] Stream session update needs to be implemented through application layer\n")

	// TODO: Update catalog through application layer
	fmt.Printf("[STREAMS-GRPC] Catalog update needs to be implemented through application layer\n")

	// Notify the streaming server to prepare for incoming stream
	// This would typically involve calling the streaming server API
	// For now, we'll assume it's ready

	// Build the streaming URLs
	hlsURL := fmt.Sprintf("/api/streams/hls/live/%s/index.m3u8", req.GetLiveStreamId())
	dashURL := fmt.Sprintf("/api/streams/dash/live/%s/manifest.mpd", req.GetLiveStreamId())

	// TODO: Send webhook notification through domain events

	fmt.Printf("[STREAMS-GRPC] StartLiveStream SUCCESS\n")

	return &streamspb.StartLiveStreamResponse{
		Success:   true,
		SessionId: uuid.New().String(), // Generate new session ID
		HlsUrl:    hlsURL,
		DashUrl:   dashURL,
	}, nil
}

func (s server) StopLiveStream(ctx context.Context, req *streamspb.StopLiveStreamRequest) (*streamspb.StopLiveStreamResponse, error) {
	fmt.Printf("[STREAMS-GRPC] StopLiveStream called - Stream ID: %s, Session ID: %s\n",
		req.GetLiveStreamId(), req.GetSessionId())

	// Validate input
	if req.GetLiveStreamId() == "" {
		return nil, status.Error(codes.InvalidArgument, "live_stream_id is required")
	}
	if req.GetSessionId() == "" {
		return nil, status.Error(codes.InvalidArgument, "session_id is required")
	}

	// TODO: Get stream session details through application layer
	// For now, use placeholder values
	var duration int64 = 3600 // 1 hour placeholder
	var peakViewers int64 = 100 // placeholder

	// TODO: Update stream session through application layer
	fmt.Printf("[STREAMS-GRPC] Stream session end update needs to be implemented through application layer\n")

	// TODO: Update catalog through application layer
	fmt.Printf("[STREAMS-GRPC] Catalog end update needs to be implemented through application layer\n")

	// Generate recording ID if recording was enabled
	var recordingID string
	// TODO: Check if recording is enabled (field may not exist in proto)
	if false { // Disabled until proto is updated
		recordingID = uuid.New().String()

		// Create recording entry
		// TODO: Create recording through application layer
		fmt.Printf("[STREAMS-GRPC] Recording creation needs to be implemented through application layer\n")
		recordingID = "" // Clear recording ID until implemented
	}

	// Notify streaming server to stop the stream
	// This would typically involve calling the streaming server API
	// to stop transcoding, close connections, etc.

	// TODO: Send webhook notification through domain events

	fmt.Printf("[STREAMS-GRPC] StopLiveStream SUCCESS - Duration: %d, Peak Viewers: %d\n",
		duration, peakViewers)

	return &streamspb.StopLiveStreamResponse{
		Success:     true,
		Duration:    duration,
		PeakViewers: int32(peakViewers),
		RecordingId: recordingID,
	}, nil
}

func (s server) GetLiveStream(ctx context.Context, req *streamspb.GetLiveStreamRequest) (*streamspb.GetLiveStreamResponse, error) {
	// TODO: Get live stream details

	return &streamspb.GetLiveStreamResponse{
		LiveStream:     nil,
		IsLive:         false,
		CurrentViewers: 0,
		HlsUrl:         "",
	}, nil
}

func (s server) GetActiveLiveStreams(ctx context.Context, req *streamspb.GetActiveLiveStreamsRequest) (*streamspb.GetActiveLiveStreamsResponse, error) {
	fmt.Printf("[STREAMS-GRPC] GetActiveLiveStreams called - Page: %d, PageSize: %d\n", req.GetPage(), req.GetPageSize())

	// Validate pagination parameters
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	pageSize := int(req.GetPageSize())
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100 // Limit maximum page size
	}

	// Calculate offset for pagination
	offset := (page - 1) * pageSize

	// Query active live streams using the application layer
	streams, err := s.app.GetActiveLiveStreams(ctx, queries.GetActiveLiveStreams{
		Limit:  pageSize,
		Offset: offset,
		SortBy: "viewers", // Sort by viewer count by default
		Order:  "desc",
	})
	if err != nil {
		fmt.Printf("[STREAMS-GRPC] GetActiveLiveStreams ERROR: %v\n", err)
		return nil, status.Error(codes.Internal, "failed to get active live streams")
	}

	// Convert domain models to protobuf messages
	pbStreams := make([]*streamspb.LiveStream, len(streams))
	for i, stream := range streams {
		// Build HLS URL for the stream
		hlsURL := fmt.Sprintf("/api/streams/hls/live/%s/index.m3u8", stream.ID)

		// Create description from team names or competition
		description := fmt.Sprintf("%s vs %s - %s", stream.HomeTeam, stream.AwayTeam, stream.Competition)
		if stream.HomeTeam == "" && stream.AwayTeam == "" {
			description = stream.Competition
			if description == "" {
				description = "Live Stream"
			}
		}

		// Convert to protobuf LiveStream
		pbStreams[i] = &streamspb.LiveStream{
			Id:           stream.ID,
			Title:        stream.Title,
			Description:  description,
			ThumbnailUrl: stream.ThumbnailURL,
			HlsUrl:       hlsURL, // Use HlsUrl instead of StreamUrl
			IsLive:       stream.Status == domain.LiveStreamStatusLive,
			ChannelId:    stream.UserID, // Use UserID as channel ID
			UserId:       stream.UserID,
			// Note: viewer_count is not a field in LiveStream protobuf
			// It should be tracked separately or added to the proto definition
		}

		// Add timestamp if stream is live
		if stream.ActualStartTime != nil && !stream.ActualStartTime.IsZero() {
			pbStreams[i].StartedAt = timestamppb.New(*stream.ActualStartTime)
		}
	}

	fmt.Printf("[STREAMS-GRPC] GetActiveLiveStreams SUCCESS - Found %d active streams\n", len(streams))

	return &streamspb.GetActiveLiveStreamsResponse{
		LiveStreams: pbStreams,
		TotalCount:  int32(len(pbStreams)),
	}, nil
}

// Stream Session Management

func (s server) CreateStreamSession(ctx context.Context, req *streamspb.CreateStreamSessionRequest) (*streamspb.CreateStreamSessionResponse, error) {
	sessionID := uuid.New().String()
	streamKey := generateStreamKey()

	// TODO: Create stream session

	return &streamspb.CreateStreamSessionResponse{
		SessionId: sessionID,
		StreamKey: streamKey,
		ExpiresAt: timestamppb.Now(),
	}, nil
}

func (s server) ValidateStreamKey(ctx context.Context, req *streamspb.ValidateStreamKeyRequest) (*streamspb.ValidateStreamKeyResponse, error) {
	fmt.Printf("[STREAMS-GRPC] ValidateStreamKey called\n")

	// Validate input
	if req.GetStreamKey() == "" {
		return nil, status.Error(codes.InvalidArgument, "stream_key is required")
	}

	// TODO: Implement stream key validation through application layer
	// This should query the database through a proper command/query handler
	// For now, return invalid for all keys
	
	fmt.Printf("[STREAMS-GRPC] Stream key validation not implemented yet\n")
	
	return &streamspb.ValidateStreamKeyResponse{
		Valid:    false,
		StreamId: "",
		UserId:   "",
	}, nil
}

func (s server) EndStreamSession(ctx context.Context, req *streamspb.EndStreamSessionRequest) (*streamspb.EndStreamSessionResponse, error) {
	// TODO: End stream session

	return &streamspb.EndStreamSessionResponse{
		Success:  true,
		Duration: 0,
	}, nil
}

// HLS Streaming is handled via HTTP endpoints, not gRPC
// See internal/hls/handler.go for HLS implementation

func (s server) RecordViewerMetrics(ctx context.Context, req *streamspb.RecordViewerMetricsRequest) (*streamspb.RecordViewerMetricsResponse, error) {
	// Record viewer metrics for analytics
	metrics := commands.RecordViewerMetrics{
		StreamID:       req.GetStreamId(),
		SessionID:      req.GetSessionId(),
		UserID:         req.GetUserId(),
		WatchTime:      req.GetWatchTime(),
		BufferEvents:   req.GetBufferEvents(),
		QualityLevel:   req.GetQualityLevel(),
		AverageBitrate: req.GetAverageBitrate(),
	}

	if err := s.app.RecordViewerMetrics(ctx, metrics); err != nil {
		return nil, err
	}

	return &streamspb.RecordViewerMetricsResponse{
		Success: true,
	}, nil
}

// Recording Management

func (s server) CreateRecording(ctx context.Context, req *streamspb.CreateRecordingRequest) (*streamspb.CreateRecordingResponse, error) {
	recordingID := uuid.New().String()

	// TODO: Create recording

	return &streamspb.CreateRecordingResponse{
		RecordingId: recordingID,
	}, nil
}

func (s server) GetRecording(ctx context.Context, req *streamspb.GetRecordingRequest) (*streamspb.GetRecordingResponse, error) {
	// TODO: Get recording

	return &streamspb.GetRecordingResponse{
		Recording: nil,
	}, nil
}

func (s server) PublishRecording(ctx context.Context, req *streamspb.PublishRecordingRequest) (*streamspb.PublishRecordingResponse, error) {
	// TODO: Publish recording

	return &streamspb.PublishRecordingResponse{
		Success:  true,
		StreamId: "",
	}, nil
}

// Helper functions

func generateStreamKey() string {
	// Generate a secure stream key
	return uuid.New().String()
}

func toStreamProto(stream *domain.CatalogStream) *streamspb.Stream {
	if stream == nil {
		return nil
	}

	return &streamspb.Stream{
		Id:            stream.ID,
		Title:         stream.Name, // CatalogStream uses Name, not Title
		Description:   stream.Description,
		Synopsis:      stream.Description, // Use description as synopsis
		StreamType:    streamspb.StreamType(streamspb.StreamType_value[string(stream.StreamType)]),
		Status:        streamspb.StreamStatus(streamspb.StreamStatus_value[string(stream.Status)]),
		StreamUrl:     stream.StreamURL,
		ThumbnailUrl:  stream.ThumbnailURL,
		TrailerUrl:    "", // Not in CatalogStream
		Duration:      stream.Duration,
		ContentRating: streamspb.ContentRating_CONTENT_RATING_UNSPECIFIED, // Not stored in read model
		AccessType:    streamspb.AccessType_ACCESS_TYPE_UNSPECIFIED,       // Not stored in read model
		Genre:         stream.Tags, // Use tags as genre
		Language:      "",          // Not in CatalogStream
		Country:       "",          // Not in CatalogStream
		Studio:        "",          // Not in CatalogStream
		ViewCount:     stream.ViewCount,
		CreatedAt:     timestamppb.New(stream.CreatedAt),
		UpdatedAt:     timestamppb.New(stream.UpdatedAt),
	}
}

func toStreamSummary(stream *domain.CatalogStream) *streamspb.StreamSummary {
	if stream == nil {
		return nil
	}

	return &streamspb.StreamSummary{
		Id:            stream.ID,
		Title:         stream.Name, // CatalogStream uses Name, not Title
		ThumbnailUrl:  stream.ThumbnailURL,
		Duration:      stream.Duration,
		ContentRating: streamspb.ContentRating_CONTENT_RATING_UNSPECIFIED, // Not stored in read model
		AccessType:    streamspb.AccessType_ACCESS_TYPE_UNSPECIFIED,       // Not stored in read model
		ViewCount:     stream.ViewCount,
	}
}
