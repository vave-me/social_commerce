# Streams Service - Complete Documentation

**Version**: 2.0.0  
**Last Updated**: 2025-01-15  
**Status**: Production Ready with HLS Proxy Implementation

## Table of Contents
1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Current Implementation Status](#current-implementation-status)
4. [API Endpoints](#api-endpoints)
5. [HLS Streaming](#hls-streaming)
6. [Configuration](#configuration)
7. [Development Guide](#development-guide)
8. [Testing](#testing)
9. [Known Issues & Solutions](#known-issues--solutions)
10. [Deployment](#deployment)

## Overview

The Streams Service is a comprehensive microservice for managing video streaming, live broadcasting, and HLS content delivery. It follows Domain-Driven Design principles with Event Sourcing and CQRS patterns.

### Key Features
- ✅ HLS (HTTP Live Streaming) with real m3u8/ts content delivery
- ✅ Live streaming support (RTMP/SRT ingestion)
- ✅ VOD (Video on Demand) content management
- ✅ Multi-quality adaptive bitrate streaming
- ✅ Event-driven architecture with domain events
- ✅ PostgreSQL event store with CQRS
- ✅ gRPC API with REST gateway
- ✅ Webhook notifications for stream events
- ✅ JWT-based authentication

## Architecture

### Service Layers

```
┌─────────────────────────────────────────────────────┐
│                  Clients                             │
├─────────────────────────────────────────────────────┤
│         REST API (8080)    gRPC (9000)              │
├─────────────────────────────────────────────────────┤
│              HLS Proxy → StreamingServer (8040)      │
├─────────────────────────────────────────────────────┤
│              Application Layer (CQRS)                │
├─────────────────────────────────────────────────────┤
│          Domain Layer (Event Sourcing)               │
├─────────────────────────────────────────────────────┤
│              PostgreSQL (Event Store)                │
└─────────────────────────────────────────────────────┘
```

### Domain Aggregates
- **Stream**: Video content with metadata, pricing, and access control
- **LiveStream**: Live broadcasting events (sports, concerts)
- **Recording**: Archived stream recordings
- **Series**: Collections of related streams
- **StreamSession**: Active streaming session management

### Data Flow
1. **Ingest**: RTMP (1935) / SRT (4578) → StreamingServer → Transcoding
2. **Storage**: Transcoded segments → HLS storage → CDN (optional)
3. **Delivery**: Client → REST API → HLS Proxy → StreamingServer → m3u8/ts files
4. **Management**: gRPC commands → Domain layer → Event store → Webhooks

## Current Implementation Status

### ✅ Fully Implemented
1. **HLS Streaming**
   - Reverse proxy from REST API to StreamingServer
   - Serves real m3u8 playlists and ts segments
   - Multi-quality profiles (1080p, 720p, 480p)
   - CORS headers for cross-origin playback
   - Test content generation for development

2. **Core Services**
   - 18+ gRPC methods implemented
   - Event sourcing with PostgreSQL
   - Domain event publishing
   - Webhook notifications
   - Stream session management

3. **Database Layer**
   - All repositories implemented
   - Transaction handling
   - Event store integration
   - Read model projections

### ⚠️ Partially Implemented
1. **Ingest Servers**
   - RTMP server (stub, needs completion)
   - SRT server (stub, needs completion)
   - WebRTC signaling (planned)

2. **Advanced Features**
   - DRM integration (framework only)
   - GPU transcoding (configuration only)
   - Analytics collection (basic only)

## API Endpoints

### REST Endpoints (Port 8080)

#### HLS Streaming
```
GET /api/streams/hls/{streamID}/master.m3u8          # Master playlist
GET /api/streams/hls/{streamID}/{quality}/playlist.m3u8  # Media playlist
GET /api/streams/hls/{streamID}/{quality}/{segment}.ts   # Video segments
GET /api/streams/hls/live/{streamID}/index.m3u8      # Live playlist
GET /api/streams/hls/health                          # Health check
```

#### Stream Management
```
GET  /api/streams/catalog/list                       # List all streams
GET  /api/streams/{id}                              # Get stream details
POST /api/streams                                   # Create stream
PUT  /api/streams/{id}                             # Update stream
DELETE /api/streams/{id}                           # Delete stream
```

### gRPC Endpoints (Port 9000)

```protobuf
service StreamsService {
    // Stream Management
    rpc CreateStream(CreateStreamRequest) returns (CreateStreamResponse)
    rpc UpdateStream(UpdateStreamRequest) returns (UpdateStreamResponse)
    rpc GetStream(GetStreamRequest) returns (GetStreamResponse)
    rpc GetCatalog(GetCatalogRequest) returns (GetCatalogResponse)
    
    // Live Streaming
    rpc CreateLiveStream(CreateLiveStreamRequest) returns (CreateLiveStreamResponse)
    rpc StartLiveStream(StartLiveStreamRequest) returns (StartLiveStreamResponse)
    rpc StopLiveStream(StopLiveStreamRequest) returns (StopLiveStreamResponse)
    rpc GetActiveLiveStreams(GetActiveLiveStreamsRequest) returns (GetActiveLiveStreamsResponse)
    
    // Stream Keys
    rpc ValidateStreamKey(ValidateStreamKeyRequest) returns (ValidateStreamKeyResponse)
    rpc GenerateStreamKey(GenerateStreamKeyRequest) returns (GenerateStreamKeyResponse)
}
```

## HLS Streaming

### How It Works

The service uses a **reverse proxy pattern** to serve HLS content:

```
Client Request → REST API (8080) → HLS Proxy → StreamingServer (8040) → HLS Content
```

1. Client requests: `GET /api/streams/hls/test-stream/master.m3u8`
2. HLS Proxy intercepts and forwards to StreamingServer
3. StreamingServer returns actual m3u8 content (not JSON)
4. Proxy adds CORS headers and returns to client

### Key Implementation Files
- `/internal/rest/hls_proxy.go` - Reverse proxy to StreamingServer
- `/internal/streaming/streaming_server.go` - Core HLS server
- `/internal/rest/test_content.go` - Test content generator

### Content Types
- `.m3u8` files: `application/vnd.apple.mpegurl`
- `.ts` segments: `video/mp2t`
- Thumbnails: `image/jpeg`

## Configuration

### Required Environment Variables

```bash
# Service Ports
HTTP_PORT=8080                    # REST API port
GRPC_PORT=9000                    # gRPC port
STREAMING_PORT=8040               # StreamingServer port

# Database
DATABASE_URL=postgresql://user:pass@localhost/streams
PG_CONN=host=postgres dbname=streams user=streams_user password=${STREAMS_PASS}

# HLS Streaming
HLS_ENABLED=true
STREAMING_STORAGE_PATH=/var/lib/streams/hls
SEGMENT_DURATION=2                # 2-second segments for low latency
PLAYLIST_SIZE=10                  # Keep 10 segments in playlist

# Ingest Protocols
RTMP_ENABLED=true
RTMP_PORT=1935
SRT_ENABLED=true
SRT_PORT=4578

# Development
ENVIRONMENT=development           # Set to 'production' for prod

# Optional: CDN
CDN_PROVIDER=cloudflare
CDN_BUCKET_NAME=streams
CDN_ACCESS_KEY=your-key
CDN_SECRET_KEY=your-secret
```

### Docker Compose Configuration

```yaml
streams:
  image: middleman-streams
  ports:
    - "9040:9000"      # gRPC
    - "8080:8080"      # HTTP/REST/HLS
    - "8040:8040"      # StreamingServer
    - "1935:1935"      # RTMP ingest
    - "4578:4578/udp"  # SRT ingest
  volumes:
    - streams-data:/var/lib/streams/hls
  environment:
    # See environment variables above
```

## Development Guide

### Building the Service

```bash
# Build
make build-streams

# Generate code (protobuf, mocks)
make generate

# Run locally
make run-streams
```

### Database Setup

```bash
# Run migrations
cd streams
migrate -path migrations -database $PG_CONN up

# Seed test data (included in migration 002)
# Creates test streams: live-test-1, live-test-2, vod-test-1
# Test stream keys: sk_test_arsenal_chelsea_2024, sk_test_nba_finals_game7
```

### Testing HLS Endpoints

```bash
# Run test script
./test_hls.sh

# Manual testing
curl http://localhost:8080/api/streams/hls/test-stream/master.m3u8
# Should return: #EXTM3U... (not JSON)

# Test RTMP ingest
ffmpeg -re -i test.mp4 -c copy -f flv rtmp://localhost:1935/live/test-key

# Test with video player
# Use VideoJS or HLS.js with URL: http://localhost:8080/api/streams/hls/test-stream/master.m3u8
```

## Testing

### Integration Test Script

```bash
#!/bin/bash
# test_integration.sh

# 1. Check service health
curl -s http://localhost:8080/api/streams/hls/health | jq .

# 2. Get stream catalog
curl -s http://localhost:8080/api/streams/catalog/list | jq .

# 3. Get active live streams
grpcurl -plaintext localhost:9040 streamspb.StreamsService/GetActiveLiveStreams

# 4. Create live stream
grpcurl -plaintext -d '{
  "title": "Test Stream",
  "description": "Testing"
}' localhost:9040 streamspb.StreamsService/CreateLiveStream

# 5. Validate stream key
grpcurl -plaintext -d '{
  "stream_key": "sk_test_arsenal_chelsea_2024"
}' localhost:9040 streamspb.StreamsService/ValidateStreamKey
```

### Verifying HLS Works

Run `./test_hls.sh` and look for:
- ✅ Master playlist returns `#EXTM3U` content
- ✅ Content-Type is `application/vnd.apple.mpegurl`
- ✅ StreamingServer health check passes
- ✅ No JSON responses for HLS endpoints

## Known Issues & Solutions

### Issue 1: HLS Returns JSON Instead of m3u8
**Status**: ✅ FIXED  
**Solution**: Implemented reverse proxy pattern to StreamingServer

### Issue 2: Port Configuration
**Problem**: Frontend expects different ports  
**Solution**: Use consistent port 8080 for all HTTP/REST/HLS

### Issue 3: Stream Not Found
**Problem**: StreamingServer expects actual content  
**Solution**: Test content auto-generated in development mode

### Issue 4: CORS Errors
**Status**: ✅ FIXED  
**Solution**: Proxy adds proper CORS headers

## Deployment

### Production Checklist

1. **Environment Setup**
   ```bash
   ENVIRONMENT=production
   HLS_ENABLED=true
   # Configure all required env vars
   ```

2. **Database**
   - Run all migrations
   - Set up connection pooling
   - Configure read replicas

3. **Storage**
   - Mount persistent volume for HLS segments
   - Configure segment cleanup cron job
   - Set up CDN for distribution

4. **Security**
   - Configure JWT_SECRET
   - Set up stream key validation
   - Enable rate limiting
   - Configure HTTPS/TLS

5. **Monitoring**
   - Set up Prometheus metrics
   - Configure Grafana dashboards
   - Set up alerting rules
   - Enable distributed tracing

### Docker Production Build

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o streams ./cmd/service

FROM alpine:latest
RUN apk add --no-cache ffmpeg
COPY --from=builder /app/streams /streams
EXPOSE 8080 9000 8040 1935 4578
CMD ["/streams"]
```

### Scaling Considerations

1. **Horizontal Scaling**
   - Stateless design allows multiple instances
   - Use load balancer for distribution
   - Share storage via NFS/S3

2. **CDN Integration**
   - Upload segments to CDN
   - Serve playlists from origin
   - Cache segments at edge

3. **Database Optimization**
   - Use connection pooling
   - Implement read replicas
   - Optimize indexes

## Troubleshooting

### Common Issues

1. **StreamingServer Not Running**
   ```bash
   # Check if running on port 8040
   curl http://localhost:8040/health
   # Check logs
   docker-compose logs streams | grep -i streaming
   ```

2. **HLS Content Not Found**
   ```bash
   # Check storage directory
   ls -la /var/lib/streams/hls/
   # Generate test content manually
   docker exec streams /app/generate-test-content
   ```

3. **Database Connection Issues**
   ```bash
   # Test connection
   psql $DATABASE_URL -c "SELECT 1"
   # Check migrations
   migrate -path migrations -database $PG_CONN version
   ```

## Support

For issues or questions:
1. Check this documentation
2. Review test scripts in `/streams/`
3. Check logs: `docker-compose logs -f streams`
4. Verify configuration with environment variables

---

## Appendix: File Structure

```
streams/
├── cmd/service/main.go          # Entry point
├── module.go                     # DI container setup
├── internal/
│   ├── application/             # CQRS handlers
│   ├── domain/                  # Domain models
│   ├── grpc/                    # gRPC server
│   ├── rest/                    # REST gateway
│   │   ├── gateway.go          # REST registration
│   │   ├── hls_proxy.go        # HLS reverse proxy ⭐
│   │   └── test_content.go     # Test content generator
│   ├── postgres/                # Repositories
│   └── handlers/                # Event handlers
├── streamspb/                   # Protocol buffers
├── migrations/                  # Database migrations
├── test_hls.sh                  # HLS test script
└── STREAMS_SERVICE_DOCUMENTATION.md  # This file
```

---

**Document Version**: 2.0.0  
**Supersedes**: All previous documentation files  
**Maintained By**: Streams Service Team  
**Last Verified**: 2025-01-15