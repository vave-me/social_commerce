# CLAUDE.md - Streams Service Configuration

This file provides guidance to Claude Code (claude.ai/code) when working with the streams service and HLS implementation.

## Service Overview

The **streams** service handles video streaming, live broadcasting, and content delivery using HLS (HTTP Live Streaming) protocol. It integrates with the existing streaming infrastructure in `/internal/streaming/`.

## Key Directories to Focus On

### Primary Directories (Always Include)
```
streams/
├── cmd/service/main.go          # Service entry point - mounts HLS routes
├── module.go                     # DI container setup - register streaming components
├── internal/
│   ├── constants/               # DI keys and service constants
│   ├── application/             # Business logic and commands
│   ├── domain/                  # Domain models and repositories
│   ├── handlers/                # Event and command handlers
│   ├── grpc/                    # gRPC service implementation
│   ├── postgres/                # PostgreSQL repositories
│   ├── rest/                    # REST API gateway
│   └── hls/                     # HLS streaming handlers (TO BE CREATED)
├── streamspb/                   # Protocol buffer definitions
├── streamsclient/               # Generated client code
└── migrations/                  # Database migrations
```

### Critical External Dependencies
```
internal/
├── streaming/                   # Core streaming infrastructure
│   ├── streaming_server.go     # HLS/DASH server (ALREADY IMPLEMENTED)
│   ├── cdn_manager.go          # CDN upload management
│   ├── transcoder.go           # Video transcoding pipeline
│   └── manifest_generator.go   # HLS/DASH playlist generation
├── config/
│   └── streaming_config.go     # Streaming configuration
├── auth/                        # JWT authentication
├── webhooks/                    # Webhook client for events
└── rpc/                        # Inter-service communication
```

## Implementation Status

### ✅ Already Implemented
- `StreamingServer` with HLS endpoints in `internal/streaming/streaming_server.go`
- CDN integration with Cloudflare/MinIO
- Transcoding pipeline with FFmpeg
- Manifest generation for HLS/DASH
- Database schema for streams, series, episodes
- gRPC service with 15 existing RPCs
- REST gateway with swagger documentation

### 🚧 To Be Implemented
1. **HLS Integration in streams service** (Priority 1)
   - Add streaming config to module.go
   - Start StreamingServer in background
   - Mount HLS routes in main.go

2. **New gRPC Methods** (Priority 2)
   - StartLiveStream
   - StopLiveStream
   - GetStreamingURL
   - GenerateStreamKey
   - ValidateStreamKey

3. **Database Tables** (Priority 3)
   - stream_sessions table for live streams
   - stream_analytics for metrics

## Critical Code Patterns

### 1. Dependency Injection Pattern
```go
// ALWAYS use this pattern in module.go
container.AddSingleton(constants.KeyName, func(c di.Container) (any, error) {
    // Get dependencies from container
    dep := c.Get(constants.DependencyKey).(Type)
    // Return initialized component
    return NewComponent(dep), nil
})
```

### 2. Repository Pattern
```go
// Use scoped transaction from DI
tx := postgresotel.Trace(c.Get(constants.DatabaseTransactionKey).(*sql.Tx))
```

### 3. Service Configuration
```go
// Load config using envconfig
cfg := &config.StreamingConfig{}
if err := envconfig.Process("", cfg); err != nil {
    return err
}
```

## Environment Variables

### Required for HLS Streaming
```bash
# Streaming Configuration
HLS_ENABLED=true
RTMP_ENABLED=true
SRT_ENABLED=true
SEGMENT_DURATION=6
PLAYLIST_SIZE=10
HLS_STORAGE_PATH=/var/lib/streams/hls

# RTMP Configuration
RTMP_PORT=1935
RTMP_AUTH_SECRET=REDACTED

# SRT Configuration  
SRT_PORT=4578
SRT_LATENCY=120

# CDN Configuration
CDN_PROVIDER=cloudflare
CLOUDFLARE_ACCOUNT_ID=your-account-id
CLOUDFLARE_API_TOKEN=REDACTED
CLOUDFLARE_CDN_DOMAIN=cdn.example.com

# MinIO/S3 Storage
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY_ID=minioadmin
MINIO_SECRET_ACCESS_KEY=REDACTED
MINIO_BUCKET=streams
```

## Docker Ports Configuration

```yaml
streams:
  ports:
    - "9040:9000"      # gRPC (existing)
    - "8040:8080"      # HTTP/REST/HLS (ADD THIS)
    - "1935:1935"      # RTMP ingest (ADD THIS)
    - "4578:4578/udp"  # SRT ingest (ADD THIS)
```

## Testing Commands

### Build and Generate
```bash
# Generate protobuf and mocks
make generate

# Build streams service
make build-streams

# Run streams service
make run-streams
```

### Testing HLS Streaming
```bash
# Test RTMP ingest
ffmpeg -re -i test.mp4 -c copy -f flv rtmp://localhost:1935/live/test

# Test HLS playback
curl http://localhost:8040/hls/test/master.m3u8

# Test with VLC
vlc http://localhost:8040/hls/test/master.m3u8
```

## Common Issues and Solutions

### Issue 1: StreamingServer Not Starting
**Solution**: Ensure `HLS_ENABLED=true` in environment

### Issue 2: Port 8080 Not Accessible
**Solution**: Add port mapping in docker-compose.yaml

### Issue 3: RTMP Connection Refused
**Solution**: Check firewall rules for port 1935

### Issue 4: Segments Not Generated
**Solution**: Verify FFmpeg is installed and in PATH

## Implementation Checklist

When implementing HLS streaming, follow this order:

1. [ ] Update `streams/internal/constants/constants.go` with streaming keys
2. [ ] Add streaming config loading in `streams/module.go`
3. [ ] Start StreamingServer in `module.go` after line 190
4. [ ] Update `docker-compose.yaml` with new ports
5. [ ] Add stream_sessions table to migrations
6. [ ] Update protobuf with new streaming RPCs
7. [ ] Run `make generate` to regenerate code
8. [ ] Test RTMP ingest on port 1935
9. [ ] Verify HLS playback on port 8040
10. [ ] Update nginx.conf with HLS locations

## Key Files to Modify

1. **streams/module.go** - Add streaming server initialization
2. **streams/internal/constants/constants.go** - Add DI keys
3. **streams/streamspb/api.proto** - Add streaming RPCs
4. **streams/migrations/001_create_tables.sql** - Add stream_sessions
5. **docker-compose.yaml** - Add ports 8040, 1935, 4578
6. **docker/nginx.conf** - Add HLS proxy locations

## Important Notes

- The StreamingServer in `internal/streaming/streaming_server.go` already has complete HLS implementation
- Don't create duplicate handlers - use the existing ones
- Follow the exact DI patterns from other services (payments, users)
- Always use `envconfig.Process` for configuration loading
- Use `postgresotel.Trace` for database transactions
- WebhookClient requires endpoint and payload, not just payload

## Available API Endpoints

### IMPORTANT: REST API Access
- **REST API Gateway runs on port 8080** (NOT 8040!)
- Port 8040 is for HLS streaming only
- Access REST endpoints via: `http://localhost:8080/api/streams/...`
- All endpoints require JWT token in Authorization header: `Bearer <token>`
- User ID should be passed in request body or extracted from JWT

### REST API Endpoints (via gRPC Gateway on port 8080)

#### Stream Management
- `POST /api/streams/video/create` - Create a new stream
- `GET /api/streams/video/{stream_id}` - Get stream details
- `PUT /api/streams/video/{stream_id}/update` - Update stream
- `POST /api/streams/video/{stream_id}/publish` - Publish stream
- `POST /api/streams/video/{stream_id}/archive` - Archive stream

#### Stream Pricing and Access
- `POST /api/streams/video/{stream_id}/pricing/set` - Set stream pricing
- `POST /api/streams/video/{stream_id}/access/grant` - Grant user access
- `DELETE /api/streams/video/{stream_id}/access/revoke/{user_id}` - Revoke user access

#### User Interaction
- `POST /api/streams/video/{stream_id}/watch/progress` - Update watch progress
- `POST /api/streams/video/{stream_id}/rate/submit` - Rate stream

#### Stream Discovery
- `GET /api/streams/catalog/list` - Get catalog
- `GET /api/streams/search/query` - Search streams
- `GET /api/streams/user/{user_id}/videos/list` - Get user streams
- `GET /api/streams/user/{user_id}/continue-watching/list` - Get continue watching

#### Series Management
- `POST /api/streams/series/create` - Create series
- `GET /api/streams/series/{series_id}/details` - Get series details
- `POST /api/streams/series/{series_id}/seasons/add` - Add season
- `POST /api/streams/series/{series_id}/seasons/{season_number}/episodes/add` - Add episode

#### Live Streaming
- `POST /api/streams/live/create` - Create live stream
- `POST /api/streams/live/{live_stream_id}/start` - Start live stream
- `POST /api/streams/live/{live_stream_id}/stop` - Stop live stream
- `GET /api/streams/live/{live_stream_id}/details` - Get live stream details
- `GET /api/streams/live/active/list` - Get active live streams

#### Stream Session Management
- `POST /api/streams/video/{stream_id}/sessions/create` - Create stream session
- `POST /api/streams/session/validate-key` - Validate stream key
- `POST /api/streams/session/{session_id}/end` - End stream session

#### Recording Management
- `POST /api/streams/recordings/create` - Create recording
- `GET /api/streams/recordings/{recording_id}/details` - Get recording
- `POST /api/streams/recordings/{recording_id}/publish` - Publish recording

#### Viewer Metrics
- `POST /api/streams/video/{stream_id}/metrics/record` - Record viewer metrics

### HLS Streaming Endpoints (on port 8040 if STREAMING_ENABLED=true)

#### VOD HLS
- `GET /api/streams/hls/{streamID}/master.m3u8` - Master playlist
- `GET /api/streams/hls/{streamID}/{quality}/playlist.m3u8` - Media playlist
- `GET /api/streams/hls/{streamID}/{quality}/{segment}` - Video segment
- `GET /api/streams/hls/{streamID}/thumbnail.jpg` - Thumbnail

#### Live HLS
- `GET /api/streams/hls/live/{streamID}/index.m3u8` - Live master playlist
- `GET /api/streams/hls/live/{streamID}/{quality}/live.m3u8` - Live media playlist

#### Ingest Management
- `POST /api/streams/ingest/auth` - Authenticate ingest
- `POST /api/streams/ingest/start` - Start ingest
- `POST /api/streams/ingest/stop` - Stop ingest

#### Health Check
- `GET /api/streams/health/streaming` - Streaming health check

## Example API Requests

### Test Catalog (Working Example)
```bash
TOKEN="your-jwt-token"
curl -s -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/streams/catalog/list
# Response: {"streams":[], "totalCount":0, ...}
```

### Create Live Stream (Working Example)
```bash
TOKEN="your-jwt-token"
USER_ID="e907d37f-d305-4e70-b3ff-80878fa341dc"

curl -s -X POST -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "userId":"'$USER_ID'",
    "title":"Live Football Match",
    "homeTeam":"Real Madrid",
    "awayTeam":"Barcelona",
    "competition":"La Liga",
    "scheduledStartTime":"2024-02-15T20:00:00Z"
  }' \
  http://localhost:8080/api/streams/live/create
```

### Create Video Stream (Working Example)
```bash
TOKEN="your-jwt-token"
USER_ID="e907d37f-d305-4e70-b3ff-80878fa341dc"

curl -s -X POST -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-User-Id: $USER_ID" \
  -d '{
    "title":"Test Video Stream",
    "description":"Test description",
    "streamType":"STREAM_TYPE_MOVIE",
    "streamUrl":"https://example.com/video.mp4",
    "duration":3600
  }' \
  http://localhost:8080/api/streams/video/create
```

### Get Active Live Streams (Working Example)
```bash
TOKEN="your-jwt-token"
curl -s -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/streams/live/active/list
# Response: {"liveStreams":[], "totalCount":0}
```

## Common Mistakes to Avoid

1. **WRONG PORT**: Never use port 8040 for REST API - that's HLS streaming only!
   - ❌ `http://localhost:8040/api/streams/...` 
   - ✅ `http://localhost:8080/api/streams/...`

2. **MISSING USER_ID**: Many endpoints require user_id in request body
   - Error: `{"code":"InvalidArgument","error":"user_id is required"}`
   - Solution: Add `"userId":"<user-id>"` to request body

3. **WRONG ENDPOINT PATHS**: Always verify paths from api.annotations.yaml
   - The actual endpoints are defined in `/internal/rest/api.annotations.yaml`
   - Don't guess endpoint paths - check the annotations file

## Contact for Issues

If you encounter issues with the streaming implementation:
1. Check this CLAUDE.md for patterns and solutions
2. Review the HLS_IMPLEMENTATION_PLAN.md for detailed steps
3. Look at similar implementations in payments or users services
4. Check `/internal/streaming/` for existing functionality