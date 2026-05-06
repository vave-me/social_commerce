# Streams Service (Rust)

Production-ready video streaming microservice built with Rust, implementing Domain-Driven Design (DDD), Event Sourcing, and CQRS patterns.

## Features

- **Video Streaming Management**: Complete CRUD operations for video streams
- **Live Streaming**: Real-time streaming with RTMP/SRT ingest and HLS/DASH output
- **Event Sourcing**: Full event history with snapshots for performance
- **CQRS Architecture**: Separated read and write models for scalability
- **DRM Support**: Widevine, FairPlay, and PlayReady integration
- **CDN Integration**: CloudFlare and AWS CloudFront support
- **Multi-Protocol Support**: RTMP, SRT, HLS, DASH, WebRTC
- **Access Control**: User-based access management with expiration
- **Analytics**: Real-time viewer tracking and quality metrics
- **Geo-Restrictions**: Country-based content restrictions
- **Recording**: Live stream recording capabilities

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   gRPC Client   │────▶│   gRPC Server   │────▶│   Application   │
└─────────────────┘     └─────────────────┘     └─────────────────┘
                                                          │
                              ┌───────────────────────────┼───────────────────────────┐
                              │                           │                           │
                    ┌─────────▼─────────┐      ┌─────────▼─────────┐      ┌─────────▼─────────┐
                    │  Command Handlers │      │  Query Handlers   │      │  Event Handlers   │
                    └─────────┬─────────┘      └─────────┬─────────┘      └─────────┬─────────┘
                              │                           │                           │
                    ┌─────────▼─────────┐      ┌─────────▼─────────┐      ┌─────────▼─────────┐
                    │   Event Store     │      │   Read Models     │      │   Message Bus     │
                    │   (PostgreSQL)    │      │   (PostgreSQL)    │      │     (NATS)        │
                    └───────────────────┘      └───────────────────┘      └───────────────────┘
```

## Technology Stack

- **Language**: Rust 1.75+
- **Framework**: Tokio (async runtime)
- **gRPC**: Tonic
- **Database**: PostgreSQL with SQLx
- **Message Queue**: NATS JetStream
- **Event Sourcing**: Custom implementation
- **Authentication**: JWT
- **Streaming**: nginx-rtmp, Wowza
- **CDN**: CloudFlare, AWS CloudFront
- **DRM**: Widevine, FairPlay, PlayReady

## Project Structure

```
rust-streams/
├── src/
│   ├── domain/              # Domain models and business logic
│   │   ├── stream.rs        # Stream aggregate
│   │   ├── live_stream.rs   # Live stream aggregate
│   │   ├── events.rs        # Domain events
│   │   └── value_objects.rs # Value objects
│   ├── application/         # Application services
│   │   ├── commands.rs      # Command handlers
│   │   ├── queries.rs       # Query handlers
│   │   └── services.rs      # Application services
│   ├── infrastructure/      # Infrastructure layer
│   │   ├── postgres/        # PostgreSQL repositories
│   │   ├── grpc/           # gRPC server implementation
│   │   ├── nats/           # NATS messaging
│   │   └── config.rs       # Configuration
│   ├── adapters/           # External service adapters
│   │   ├── streaming_server.rs  # Streaming server integration
│   │   ├── cdn_adapter.rs      # CDN integration
│   │   └── drm_adapter.rs      # DRM integration
│   └── main.rs             # Application entry point
├── proto/                  # Protocol buffer definitions
├── migrations/             # Database migrations
├── Cargo.toml             # Rust dependencies
└── docker-compose.yml     # Local development setup
```

## Prerequisites

- Rust 1.75 or higher
- PostgreSQL 14+
- NATS 2.10+
- Docker and Docker Compose (for local development)
- Protocol Buffers compiler (protoc)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd rust-streams
```

2. Install Rust:
```bash
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
```

3. Install dependencies:
```bash
cargo build
```

4. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

5. Run database migrations:
```bash
cargo install sqlx-cli
sqlx migrate run
```

## Development

### Running Locally

1. Start dependencies:
```bash
docker-compose up -d postgres nats nginx-rtmp
```

2. Run the service:
```bash
cargo run
```

3. Run tests:
```bash
cargo test
```

### Building for Production

```bash
cargo build --release
```

### Docker Build

```bash
docker build -t streams-service .
```

### Running with Docker Compose

```bash
docker-compose up
```

## API Documentation

### gRPC Endpoints

The service exposes the following gRPC endpoints:

#### Stream Management
- `CreateStream` - Create a new stream
- `InitStream` - Initialize stream with content
- `PublishStream` - Publish stream for viewing
- `ArchiveStream` - Archive a stream
- `SetStreamPricing` - Configure stream pricing
- `GrantUserAccess` - Grant user access to stream
- `RevokeUserAccess` - Revoke user access
- `UpdateWatchProgress` - Update user watch progress

#### Stream Queries
- `GetStream` - Get stream by ID
- `GetStreams` - List streams with filters
- `GetUserStreams` - Get user's accessible streams
- `GetTrendingStreams` - Get trending streams
- `SearchStreams` - Search streams by text

#### Live Streaming
- `CreateLiveStream` - Create live stream event
- `ConfigureLiveStream` - Configure streaming settings
- `StartLiveStream` - Start live broadcast
- `EndLiveStream` - End live broadcast
- `AddViewer` - Add viewer to live stream
- `RemoveViewer` - Remove viewer from stream

#### Live Stream Queries
- `GetLiveStream` - Get live stream details
- `GetActiveLiveStreams` - List active live streams
- `GetScheduledLiveStreams` - List scheduled streams

### HTTP Endpoints

- `GET /health` - Health check
- `GET /ready` - Readiness check
- `GET /metrics` - Prometheus metrics

## Configuration

Environment variables:

```bash
# Database
DATABASE_URL=postgres://user:password@localhost/streams
DATABASE_MAX_CONNECTIONS=20

# Server
GRPC_HOST=0.0.0.0
GRPC_PORT=50051
HTTP_HOST=0.0.0.0
HTTP_PORT=8081

# Message Queue
NATS_URL=nats://localhost:4222

# Streaming
RTMP_SERVER_URL=rtmp://localhost:1935/live
SRT_SERVER_URL=srt://localhost:9998

# CDN
CDN_BASE_URL=https://cdn.example.com

# DRM (optional)
DRM_LICENSE_SERVER_URL=https://license.example.com
DRM_CERTIFICATE=base64_encoded_cert

# Security
JWT_SECRET=your-secret-key

# Features
ENABLE_LIVE_STREAMING=true
ENABLE_DRM=false
ENABLE_ANALYTICS=true
```

## Testing

### Unit Tests
```bash
cargo test --lib
```

### Integration Tests
```bash
cargo test --test '*'
```

### Load Testing
```bash
# Using grpcurl
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 streams.v1.StreamsService/GetStreams
```

## Monitoring

The service exposes Prometheus metrics at `/metrics` endpoint including:
- Request counts and latencies
- Database connection pool metrics
- Stream viewer statistics
- Error rates

## Production Deployment

### Kubernetes

See `k8s/` directory for Kubernetes manifests.

### Docker Swarm

```bash
docker stack deploy -c docker-compose.prod.yml streams
```

### Performance Tuning

- Adjust `SNAPSHOT_FREQUENCY` for event sourcing performance
- Configure `DATABASE_MAX_CONNECTIONS` based on load
- Set appropriate cache TTLs for CDN
- Enable connection pooling for streaming servers

## Security

- JWT-based authentication
- TLS/SSL for all external communications
- DRM for premium content protection
- Rate limiting on API endpoints
- Input validation and sanitization
- SQL injection prevention via parameterized queries

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

MIT License - see LICENSE file for details

## Support

For issues and questions, please use the GitHub issue tracker.