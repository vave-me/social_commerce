# Streams Service

A microservice for managing video streams and live streaming content, following Domain-Driven Design principles with Event Sourcing and CQRS.

## Architecture

This service follows the same pattern as the products service:

- **Domain Layer**: Core business logic with aggregates (Stream, LiveStream, Recording, Series)
- **Application Layer**: Commands and Queries handlers
- **Infrastructure Layer**: PostgreSQL for event store and read models
- **API Layer**: gRPC service with REST gateway

## Domain Aggregates

- **Stream**: Represents a video stream with metadata, pricing, and access control
- **LiveStream**: Represents a live streaming event (sports matches, concerts, etc.)
- **Recording**: Represents a recorded stream
- **Series**: Represents a collection of related streams (TV series, documentaries)

## Commands

### Stream Commands
- CreateStream
- UpdateStream
- PublishStream
- ArchiveStream
- RemoveStream
- SetStreamPricing

### Live Stream Commands
- CreateLiveStream
- StartLiveStream
- StopLiveStream
- AddViewer
- RemoveViewer

## Queries

### Stream Queries
- GetCatalog
- GetStream
- GetStreams
- GetStreamsByCategory
- GetStreamsByUser
- GetStreamsWithFilters

### Live Stream Queries
- GetLiveStream
- GetActiveLiveStreams

## Database Schema

The service uses PostgreSQL with the following tables:

### Event Sourcing Tables
- `events`: Event store for aggregates
- `snapshots`: Aggregate snapshots
- `inbox`: Message inbox for idempotency
- `outbox`: Message outbox for reliability
- `sagas`: Saga state storage

### Read Model Tables
- `streams`: Stream catalog
- `live_streams`: Live stream catalog

## Configuration

The service is configured through environment variables and follows the same pattern as other services in the system.

## Development

Build the service:
```bash
make build-streams
```

Run migrations:
```bash
migrate -database "postgresql://..." -path migrations up
```

Start the service:
```bash
docker-compose up streams
```