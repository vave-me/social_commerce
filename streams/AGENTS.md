# AGENTS Guide: streams

## Business Purpose
Manages streaming content catalogs, access control, pricing, watch progress, and delivery webhooks.

## Service Runtime Shape
- Entry point: `premier_goal/streams/cmd/service/main.go`
- Module composition/wiring: `premier_goal/streams/module.go`
- Codegen entrypoint: `premier_goal/streams/generate.go`
- Application facade: `premier_goal/streams/internal/application/application.go`
- gRPC server implementation: `premier_goal/streams/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/streams/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/streams/streamspb/api.proto`
- Event contract (proto): `premier_goal/streams/streamspb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/streams/streamspb/api.proto`
- `premier_goal/streams/streamspb/common.proto`
- `premier_goal/streams/streamspb/events.proto`

### gRPC transport layer files
- `premier_goal/streams/internal/grpc/server.go`
- `premier_goal/streams/internal/grpc/server_transaction.go`
- `premier_goal/streams/internal/grpc/server_transaction_streaming.go`

### Application command handlers
- `premier_goal/streams/internal/application/commands/add_episode.go`
- `premier_goal/streams/internal/application/commands/add_season.go`
- `premier_goal/streams/internal/application/commands/add_viewer.go`
- `premier_goal/streams/internal/application/commands/archive_stream.go`
- `premier_goal/streams/internal/application/commands/create_live_stream.go`
- `premier_goal/streams/internal/application/commands/create_series.go`
- `premier_goal/streams/internal/application/commands/create_stream.go`
- `premier_goal/streams/internal/application/commands/grant_user_access.go`
- `premier_goal/streams/internal/application/commands/publish_recording.go`
- `premier_goal/streams/internal/application/commands/publish_stream.go`
- `premier_goal/streams/internal/application/commands/record_viewer_metrics.go`
- `premier_goal/streams/internal/application/commands/remove_stream.go`
- `premier_goal/streams/internal/application/commands/remove_viewer.go`
- `premier_goal/streams/internal/application/commands/set_stream_pricing.go`
- `premier_goal/streams/internal/application/commands/start_live_stream.go`
- `premier_goal/streams/internal/application/commands/start_stream.go`
- `premier_goal/streams/internal/application/commands/stop_live_stream.go`
- `premier_goal/streams/internal/application/commands/stop_stream.go`
- `premier_goal/streams/internal/application/commands/unpublish_recording.go`
- `premier_goal/streams/internal/application/commands/update_recording_metadata.go`
- `premier_goal/streams/internal/application/commands/update_stream.go`
- `premier_goal/streams/internal/application/commands/update_stream_status.go`
- `premier_goal/streams/internal/application/commands/update_stream_transcoding.go`
- `premier_goal/streams/internal/application/commands/update_watch_progress.go`

### Application query handlers
- `premier_goal/streams/internal/application/queries/get_active_live_streams.go`
- `premier_goal/streams/internal/application/queries/get_catalog.go`
- `premier_goal/streams/internal/application/queries/get_continue_watching.go`
- `premier_goal/streams/internal/application/queries/get_live_stream.go`
- `premier_goal/streams/internal/application/queries/get_recording.go`
- `premier_goal/streams/internal/application/queries/get_series.go`
- `premier_goal/streams/internal/application/queries/get_stream.go`
- `premier_goal/streams/internal/application/queries/get_stream_catalog.go`
- `premier_goal/streams/internal/application/queries/get_stream_metrics.go`
- `premier_goal/streams/internal/application/queries/get_stream_session.go`
- `premier_goal/streams/internal/application/queries/get_stream_viewers.go`
- `premier_goal/streams/internal/application/queries/get_streams.go`
- `premier_goal/streams/internal/application/queries/get_streams_by_category.go`
- `premier_goal/streams/internal/application/queries/get_streams_by_user.go`
- `premier_goal/streams/internal/application/queries/get_streams_with_filters.go`
- `premier_goal/streams/internal/application/queries/get_trending_streams.go`
- `premier_goal/streams/internal/application/queries/get_user_streams.go`
- `premier_goal/streams/internal/application/queries/search_recordings.go`
- `premier_goal/streams/internal/application/queries/search_streams.go`
- `premier_goal/streams/internal/application/queries/validate_stream_key.go`

### Domain model files
- `premier_goal/streams/internal/domain/catalog_cache_repository.go`
- `premier_goal/streams/internal/domain/catalog_repository.go`
- `premier_goal/streams/internal/domain/errors.go`
- `premier_goal/streams/internal/domain/events.go`
- `premier_goal/streams/internal/domain/live_stream.go`
- `premier_goal/streams/internal/domain/live_stream_fields.go`
- `premier_goal/streams/internal/domain/live_stream_repository.go`
- `premier_goal/streams/internal/domain/recording.go`
- `premier_goal/streams/internal/domain/recording_events.go`
- `premier_goal/streams/internal/domain/recording_repository.go`
- `premier_goal/streams/internal/domain/series.go`
- `premier_goal/streams/internal/domain/series_repository.go`
- `premier_goal/streams/internal/domain/stream_aggregate.go`
- `premier_goal/streams/internal/domain/stream_metrics.go`
- `premier_goal/streams/internal/domain/stream_repository.go`
- `premier_goal/streams/internal/domain/stream_session_repository.go`
- `premier_goal/streams/internal/domain/types.go`

### Event/integration/projection handlers
- `premier_goal/streams/internal/handlers/catalog.go`
- `premier_goal/streams/internal/handlers/commands.go`
- `premier_goal/streams/internal/handlers/commands_transaction.go`
- `premier_goal/streams/internal/handlers/domain_events.go`
- `premier_goal/streams/internal/handlers/domain_events_transaction.go`

### Postgres/repository files
- `premier_goal/streams/internal/postgres/catalog_repository.go`
- `premier_goal/streams/internal/postgres/live_stream_catalog_repository.go`
- `premier_goal/streams/internal/postgres/live_stream_repository.go`
- `premier_goal/streams/internal/postgres/recording_catalog_repository.go`
- `premier_goal/streams/internal/postgres/recording_repository.go`
- `premier_goal/streams/internal/postgres/series_catalog_repository.go`
- `premier_goal/streams/internal/postgres/series_repository.go`
- `premier_goal/streams/internal/postgres/stream_repository.go`
- `premier_goal/streams/internal/postgres/stream_session_repository.go`
- `premier_goal/streams/internal/postgres/user_access_repository.go`
- `premier_goal/streams/internal/postgres/watch_progress_repository.go`

### SQL migrations
- `premier_goal/streams/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `CreateStream`
- `GetStream`
- `UpdateStream`
- `PublishStream`
- `ArchiveStream`
- `SetStreamPricing`
- `GrantUserAccess`
- `RevokeUserAccess`
- `UpdateWatchProgress`
- `RateStream`
- `GetCatalog`
- `SearchStreams`
- `GetUserStreams`
- `GetContinueWatching`
- `CreateSeries`
- `GetSeries`
- `AddSeason`
- `AddEpisode`
- `CreateLiveStream`
- `StartLiveStream`
- `StopLiveStream`
- `GetLiveStream`
- `GetActiveLiveStreams`
- `CreateStreamSession`
- `ValidateStreamKey`
- `EndStreamSession`
- `RecordViewerMetrics`
- `CreateRecording`
- `GetRecording`
- `PublishRecording`

### Event/message constants (channel names + event/command keys)
- `StreamAggregateChannel`
- `LiveStreamAggregateChannel`
- `StreamCreatedEvent`
- `StreamUpdatedEvent`
- `StreamPublishedEvent`
- `StreamArchivedEvent`
- `StreamDeletedEvent`
- `StreamPriceSetEvent`
- `StreamViewedEvent`
- `StreamRatedEvent`
- `UserAccessGrantedEvent`
- `UserAccessRevokedEvent`
- `WatchProgressUpdatedEvent`
- `LiveStreamCreatedEvent`
- `LiveStreamStartedEvent`
- `LiveStreamStoppedEvent`
- `LiveStreamConfiguredEvent`
- `ViewerJoinedEvent`
- `ViewerLeftEvent`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./streams/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./streams/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile streams up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/streams && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/streams && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./streams/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/streams/streamspb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/streams/streamspb/api.proto`.
2. Implement query handler in `internal/application/queries`.
3. Wire query handler into `internal/application/application.go`.
4. Map RPC to application query in `internal/grpc/server.go`.
5. Ensure transaction wrapper delegates query correctly in `internal/grpc/server_transaction.go` if this service wraps read paths.
6. Extend postgres/read-model repositories to fetch required fields and pagination/sorting behavior.
7. Add/adjust tests for handler + repository query behavior.

## Add or Remove Events (Detailed)
1. Define or remove event structs in `internal/domain` where aggregate state changes occur.
2. Update event registration/serde wiring in `module.go` (registrations and snapshot registrations).
3. Update wire contracts:
   - Use `premier_goal/streams/streamspb/events.proto` for event payload contract updates.
   - Use `(not found)` for message-bus command/event envelope updates.
4. Regenerate protobuf/generated artifacts (`go generate ./...`).
5. Update producer-side event publishing in `internal/handlers/domain_events*.go`.
6. Update consumer-side subscriptions/projections in `internal/handlers/integration_events*.go` and command-message handlers.
7. If removing events, remove constants, subscriptions, switch cases, and serde registrations together.

## SQL / Postgres Change Workflow
1. Add a new numbered SQL migration in `migrations/`; do not edit historical migrations.
2. Update read/write repositories under `internal/postgres` (or equivalent repository folders) to match schema updates.
3. Verify migration startup path in service bootstrap/main wiring.
4. Run smoke and tests:
   - `cd <workspace-root>/premier_goal && go test ./streams/...`
   - `cd <workspace-root>/premier_goal && go run ./streams/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
