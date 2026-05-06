# Streams Service Production Implementation Plan

## Executive Summary
The streams service is currently configured but has critical issues:
1. Service runs on port 8080 (HTTP) and 9000 (gRPC) 
2. HLS routes are registered at `/api/streams/hls/*` but return placeholder JSON
3. StreamingServer is initialized but not properly integrated
4. Multiple TODO/stub implementations in gRPC handlers
5. Frontend expects different ports (8091 for API)

## Critical Issues Analysis

### 1. Port & Routing Configuration
- **Current**: Service runs HTTP on 8080, gRPC on 9000
- **Problem**: Frontend expects 8091, HLS endpoints return JSON not actual content
- **Solution**: Keep 8080, fix frontend config, make HLS routes serve actual content

### 2. Stub Implementations (Must Remove)
Located in `internal/grpc/server.go`:
- GetActiveLiveStreams returns empty array (line 321-328)
- CreateLiveStream doesn't save to DB (line 278-289)
- StartLiveStream is stub (line 291-298)
- StopLiveStream is stub (line 300-308)
- GetLiveStream returns nil (line 310-319)
- ValidateStreamKey always returns false (line 345-353)
- 15+ other TODO implementations

### 3. HLS Integration Issues
- `internal/rest/hls.go` returns JSON responses instead of m3u8/ts files
- StreamingServer from `/internal/streaming` is created but not serving
- Routes are registered but don't proxy to actual streaming server

## Implementation Plan

### Phase 1: Fix Core Service Configuration

#### Task 1.1: Fix HLS Route Handlers to Serve Actual Content
**File**: `streams/internal/hls/handler.go`
```go
package hls

import (
    "fmt"
    "net/http"
    "net/http/httputil"
    "net/url"
    "path/filepath"
    "strings"
    
    "github.com/go-chi/chi/v5"
    "middleman/internal/streaming"
    "github.com/rs/zerolog"
)

type Handler struct {
    streamingServer *streaming.StreamingServer
    cdnManager      *streaming.CDNManager
    logger          zerolog.Logger
    streamProxy     *httputil.ReverseProxy
}

func NewHandler(streamingServer *streaming.StreamingServer, cdnManager *streaming.CDNManager, logger zerolog.Logger) (*Handler, error) {
    // Create reverse proxy to streaming server running on its own port
    proxyURL, _ := url.Parse("http://localhost:8081") // StreamingServer internal port
    proxy := httputil.NewSingleHostReverseProxy(proxyURL)
    
    return &Handler{
        streamingServer: streamingServer,
        cdnManager:      cdnManager,
        logger:          logger,
        streamProxy:     proxy,
    }, nil
}

// ServeMasterPlaylist serves the HLS master playlist
func (h *Handler) ServeMasterPlaylist(w http.ResponseWriter, r *http.Request) {
    streamID := chi.URLParam(r, "streamID")
    h.logger.Info().Str("stream_id", streamID).Msg("Serving master playlist")
    
    // Check if stream exists and has HLS content
    if !h.streamingServer.HasStream(streamID) {
        // Generate test content if in development
        if err := h.generateTestStream(streamID); err != nil {
            http.Error(w, "Stream not found", http.StatusNotFound)
            return
        }
    }
    
    // Set proper content type
    w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
    w.Header().Set("Cache-Control", "no-cache")
    
    // Proxy to streaming server
    h.streamProxy.ServeHTTP(w, r)
}

// ServeLiveMasterPlaylist serves live HLS playlist
func (h *Handler) ServeLiveMasterPlaylist(w http.ResponseWriter, r *http.Request) {
    streamID := chi.URLParam(r, "streamID")
    h.logger.Info().Str("stream_id", streamID).Msg("Serving live master playlist")
    
    w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
    w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
    
    // For live streams, generate dynamic playlist
    playlist := h.generateLivePlaylist(streamID)
    w.Write([]byte(playlist))
}

func (h *Handler) generateLivePlaylist(streamID string) string {
    // Generate a basic live HLS playlist
    return fmt.Sprintf(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=2800000,RESOLUTION=1280x720
/api/streams/hls/live/%s/720p/live.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=1400000,RESOLUTION=854x480
/api/streams/hls/live/%s/480p/live.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080
/api/streams/hls/live/%s/1080p/live.m3u8`, streamID, streamID, streamID)
}

func (h *Handler) generateTestStream(streamID string) error {
    // Generate test HLS content for development
    return h.streamingServer.GenerateTestContent(streamID)
}
```

#### Task 1.2: Update Module to Start StreamingServer Properly
**File**: `streams/module.go` (line 433-449)
```go
// Fix StreamingServer initialization
container.AddSingleton(constants.StreamingServerKey, func(c di.Container) (any, error) {
    streamingConfig := &streaming.StreamingConfig{
        IngestPort:      1935,  // RTMP
        StreamingPort:   8081,  // Internal HLS server port
        RTMPEnabled:     true,
        SRTEnabled:      true,
        HLSEnabled:      true,
        StoragePath:     "/var/lib/streams/hls",
        SegmentDuration: 6,
        PlaylistSize:    10,
    }
    
    var cdnManager *streaming.CDNManager
    if cdnIface := c.Get(constants.CDNManagerKey); cdnIface != nil {
        cdnManager, _ = cdnIface.(*streaming.CDNManager)
    }
    
    zapLogger, _ := zap.NewProduction()
    server := streaming.NewStreamingServer(streamingConfig, cdnManager, zapLogger)
    
    // Start streaming server on its own port (8081)
    go func() {
        if err := server.Start(context.Background()); err != nil {
            svc.Logger().Error("Failed to start streaming server", 
                zerolog.String("error", err.Error()))
        }
    }()
    
    return server, nil
})
```

### Phase 2: Implement All Stub Methods

#### Task 2.1: Implement GetActiveLiveStreams
**File**: `streams/internal/grpc/server.go` (line 321)
```go
func (s server) GetActiveLiveStreams(ctx context.Context, req *streamspb.GetActiveLiveStreamsRequest) (*streamspb.GetActiveLiveStreamsResponse, error) {
    page := int(req.GetPage())
    if page < 1 {
        page = 1
    }
    pageSize := int(req.GetPageSize())
    if pageSize < 1 {
        pageSize = 20
    }
    
    // Use the actual query handler
    streams, err := s.app.GetActiveLiveStreams(ctx, queries.GetActiveLiveStreams{
        Limit:  pageSize,
        Offset: (page - 1) * pageSize,
    })
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }
    
    // Convert to protobuf
    pbStreams := make([]*streamspb.LiveStream, len(streams))
    for i, stream := range streams {
        pbStreams[i] = &streamspb.LiveStream{
            Id:           stream.ID,
            Title:        stream.Title,
            Description:  stream.Description,
            ThumbnailUrl: stream.ThumbnailURL,
            StreamUrl:    fmt.Sprintf("/api/streams/hls/live/%s/index.m3u8", stream.ID),
            IsLive:       stream.Status == domain.LiveStreamStatusLive,
            ViewerCount:  int32(stream.ViewerCount),
            StartedAt:    timestamppb.New(stream.ActualStartTime),
        }
    }
    
    return &streamspb.GetActiveLiveStreamsResponse{
        LiveStreams: pbStreams,
        TotalCount:  int32(len(pbStreams)),
    }, nil
}
```

#### Task 2.2: Implement CreateLiveStream
**File**: `streams/internal/grpc/server.go` (line 278)
```go
func (s server) CreateLiveStream(ctx context.Context, req *streamspb.CreateLiveStreamRequest) (*streamspb.CreateLiveStreamResponse, error) {
    streamID := uuid.New().String()
    streamKey := generateStreamKey()
    
    // Create the live stream using command handler
    err := s.app.CreateLiveStream(ctx, commands.CreateLiveStream{
        ID:          streamID,
        Title:       req.GetTitle(),
        Description: req.GetDescription(),
        EventType:   "LIVE",
        ScheduledStartTime: time.Now(),
        ScheduledEndTime:   time.Now().Add(4 * time.Hour),
    })
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }
    
    // Return streaming URLs
    return &streamspb.CreateLiveStreamResponse{
        LiveStreamId: streamID,
        StreamKey:    streamKey,
        RtmpUrl:      fmt.Sprintf("rtmp://localhost:1935/live/%s", streamKey),
        SrtUrl:       fmt.Sprintf("srt://localhost:4578?streamid=%s", streamKey),
        WebrtcUrl:    "wss://localhost:8042/webrtc",
    }, nil
}
```

#### Task 2.3: Implement ValidateStreamKey
**File**: `streams/internal/grpc/server.go` (line 345)
```go
func (s server) ValidateStreamKey(ctx context.Context, req *streamspb.ValidateStreamKeyRequest) (*streamspb.ValidateStreamKeyResponse, error) {
    // Query database for stream key
    query := `
        SELECT stream_id, user_id 
        FROM stream_sessions 
        WHERE stream_key = $1 AND status = 'active'
    `
    
    var streamID, userID string
    err := s.db.QueryRowContext(ctx, query, req.GetStreamKey()).Scan(&streamID, &userID)
    if err != nil {
        if err == sql.ErrNoRows {
            return &streamspb.ValidateStreamKeyResponse{
                Valid: false,
            }, nil
        }
        return nil, status.Error(codes.Internal, err.Error())
    }
    
    return &streamspb.ValidateStreamKeyResponse{
        Valid:    true,
        StreamId: streamID,
        UserId:   userID,
    }, nil
}
```

### Phase 3: Database Implementation

#### Task 3.1: Add Missing Query Methods
**File**: `streams/internal/application/application.go`
```go
// Add GetActiveLiveStreams to Application interface
type Application interface {
    // ... existing methods ...
    
    // Live streaming queries
    GetActiveLiveStreams(ctx context.Context, query queries.GetActiveLiveStreams) ([]*domain.LiveStreamCatalogItem, error)
    
    // Live streaming commands  
    CreateLiveStream(ctx context.Context, cmd commands.CreateLiveStream) error
    StartLiveStream(ctx context.Context, cmd commands.StartLiveStream) error
    StopLiveStream(ctx context.Context, cmd commands.StopLiveStream) error
}

// Add implementations
func (a app) GetActiveLiveStreams(ctx context.Context, query queries.GetActiveLiveStreams) ([]*domain.LiveStreamCatalogItem, error) {
    return a.queries.GetActiveLiveStreams.GetActiveLiveStreams(ctx, query)
}

func (a app) CreateLiveStream(ctx context.Context, cmd commands.CreateLiveStream) error {
    return a.commands.CreateLiveStream.CreateLiveStream(ctx, cmd)
}
```

#### Task 3.2: Seed Initial Test Data
**File**: `streams/migrations/002_seed_test_data.sql`
```sql
-- Create test streams for development
INSERT INTO streams (id, title, description, synopsis, stream_type, status, created_at, updated_at)
VALUES 
    ('live-test-1', 'Live Sports Match', 'Premier League: Arsenal vs Chelsea', 'Live match coverage', 4, 3, NOW(), NOW()),
    ('live-test-2', 'Championship Finals', 'NBA Finals Game 7', 'Winner takes all', 4, 3, NOW(), NOW()),
    ('vod-test-1', 'Match Highlights', 'Best moments from yesterday', 'Compilation of goals', 1, 3, NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Create live stream catalog entries
INSERT INTO live_stream_catalog (
    id, stream_id, title, status, viewer_count, 
    scheduled_start_time, actual_start_time, created_at, updated_at
)
VALUES
    ('cat-live-1', 'live-test-1', 'Live Sports Match', 'LIVE', 1250, 
     NOW() - INTERVAL '30 minutes', NOW() - INTERVAL '30 minutes', NOW(), NOW()),
    ('cat-live-2', 'live-test-2', 'Championship Finals', 'LIVE', 3400,
     NOW() - INTERVAL '1 hour', NOW() - INTERVAL '1 hour', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Create stream sessions for testing
INSERT INTO stream_sessions (
    id, stream_id, stream_key, user_id, status, 
    rtmp_url, hls_url, created_at, updated_at
)
VALUES
    (gen_random_uuid(), 'live-test-1', 'test-stream-key-1', 'test-user-1', 'active',
     'rtmp://localhost:1935/live/test-stream-key-1', 
     '/api/streams/hls/live/live-test-1/index.m3u8', NOW(), NOW()),
    (gen_random_uuid(), 'live-test-2', 'test-stream-key-2', 'test-user-2', 'active',
     'rtmp://localhost:1935/live/test-stream-key-2',
     '/api/streams/hls/live/live-test-2/index.m3u8', NOW(), NOW())
ON CONFLICT DO NOTHING;
```

### Phase 4: Fix Frontend Integration

#### Task 4.1: Update Frontend Environment
**File**: `frontend/.env.local`
```env
# Fix port to match actual service
NEXT_PUBLIC_STREAMS_API_URL=http://localhost:8080
NEXT_PUBLIC_HLS_BASE_URL=http://localhost:8080
NEXT_PUBLIC_WEBSOCKET_URL=ws://localhost:8080
```

#### Task 4.2: Update Docker Compose Ports
**File**: `docker-compose.yaml`
```yaml
streams:
  ports:
    - "9040:9000"      # gRPC
    - "8080:8080"      # HTTP/REST/HLS (unified)
    - "1935:1935"      # RTMP ingest
    - "4578:4578/udp"  # SRT ingest
  environment:
    HTTP_PORT: "8080"
    GRPC_PORT: "9000"
    HLS_ENABLED: "true"
    RTMP_ENABLED: "true"
    SRT_ENABLED: "true"
```

### Phase 5: Remove All Mock/Stub Code

#### Task 5.1: Remove Placeholder Returns
Files to fix:
1. `internal/rest/hls.go` - Replace JSON responses with actual HLS content
2. `internal/grpc/server.go` - Implement all TODO methods
3. Remove all "simplified stub implementation" comments

#### Task 5.2: Implement Proper Error Handling
Replace all `return nil, status.Error(codes.Unimplemented, "...")` with actual implementations.

### Phase 6: Testing & Validation

#### Task 6.1: Create Test Script
**File**: `streams/test_integration.sh`
```bash
#!/bin/bash

echo "=== Streams Service Integration Test ==="

# 1. Check service health
echo "Checking service health..."
curl -s http://localhost:8080/api/streams/health/streaming | jq .

# 2. Get catalog (should return test data)
echo "Getting stream catalog..."
curl -s http://localhost:8080/api/streams/catalog/list | jq .

# 3. Get active live streams
echo "Getting active live streams..."
grpcurl -plaintext localhost:9040 streamspb.StreamsService/GetActiveLiveStreams

# 4. Create a live stream
echo "Creating live stream..."
grpcurl -plaintext -d '{
  "title": "Test Stream",
  "description": "Testing"
}' localhost:9040 streamspb.StreamsService/CreateLiveStream

# 5. Test HLS endpoint
echo "Testing HLS endpoint..."
curl -I http://localhost:8080/api/streams/hls/live-test-1/master.m3u8

# 6. Simulate RTMP stream
echo "Testing RTMP ingest..."
timeout 5 ffmpeg -re -f lavfi -i testsrc=duration=5:size=1280x720:rate=30 \
    -c:v libx264 -preset ultrafast -tune zerolatency \
    -f flv rtmp://localhost:1935/live/test-stream-key-1 2>/dev/null || true

echo "=== Test Complete ==="
```

## Implementation Checklist

### Critical Path (Day 1)
- [ ] Fix HLS handler to serve actual content
- [ ] Start StreamingServer on port 8081
- [ ] Implement GetActiveLiveStreams
- [ ] Add seed data migration
- [ ] Update frontend .env.local

### Core Features (Day 2)
- [ ] Implement CreateLiveStream
- [ ] Implement StartLiveStream
- [ ] Implement StopLiveStream
- [ ] Implement ValidateStreamKey
- [ ] Fix GetCatalog to return real data

### Integration (Day 3)
- [ ] Remove all JSON placeholder responses
- [ ] Implement all TODO methods
- [ ] Add proper error handling
- [ ] Test RTMP ingest
- [ ] Test HLS playback

### Production Ready (Day 4)
- [ ] Remove all stub implementations
- [ ] Add request validation
- [ ] Implement rate limiting
- [ ] Add monitoring hooks
- [ ] Performance testing

## Success Criteria

1. **HLS Endpoints**: Return actual m3u8/ts content, not JSON
2. **Live Streams**: Frontend can discover and display active streams
3. **RTMP Ingest**: Can receive streams from OBS/FFmpeg
4. **Database**: All queries return real data from PostgreSQL
5. **No Stubs**: Zero TODO comments or stub implementations in production code

## Risk Mitigation

1. **Port Conflicts**: Ensure 8080, 8081, 1935, 4578 are available
2. **Memory**: HLS segments need cleanup cron job
3. **Security**: Validate all stream keys and user permissions
4. **Performance**: Use connection pooling for database

## Monitoring Points

- Stream creation rate
- Active stream count
- Viewer count per stream
- HLS segment generation time
- RTMP connection count
- Error rates by endpoint

## Notes

- StreamingServer from `/internal/streaming` already has complete HLS implementation
- Don't recreate functionality - integrate what exists
- Focus on connecting the pieces, not building new ones
- All database tables exist, just need data and proper queries

---

**Status**: Ready for Implementation
**Priority**: CRITICAL
**Timeline**: 4 days
**No External Dependencies**: Uses existing infrastructure