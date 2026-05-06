# AGENTS Guide: following

## Business Purpose
Maintains follow graph state and follower/following projections.

## Service Runtime Shape
- Entry point: `premier_goal/following/cmd/service/main.go`
- Module composition/wiring: `premier_goal/following/module.go`
- Codegen entrypoint: `premier_goal/following/generate.go`
- Application facade: `premier_goal/following/internal/application/application.go`
- gRPC server implementation: `premier_goal/following/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/following/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/following/followingpb/api.proto`
- Event contract (proto): `premier_goal/following/followingpb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/following/followingpb/api.proto`
- `premier_goal/following/followingpb/events.proto`

### gRPC transport layer files
- `premier_goal/following/internal/grpc/server.go`
- `premier_goal/following/internal/grpc/server_transaction.go`

### Application command handlers
- `premier_goal/following/internal/application/commands/add_follow.go`
- `premier_goal/following/internal/application/commands/approve_follow.go`
- `premier_goal/following/internal/application/commands/block_follower.go`
- `premier_goal/following/internal/application/commands/flag_comment.go`
- `premier_goal/following/internal/application/commands/reject_follower.go`
- `premier_goal/following/internal/application/commands/remove_follower.go`

### Application query handlers
- `premier_goal/following/internal/application/queries/get_approved_followers.go`
- `premier_goal/following/internal/application/queries/get_follower.go`
- `premier_goal/following/internal/application/queries/get_follower_by_user.go`
- `premier_goal/following/internal/application/queries/get_followers.go`
- `premier_goal/following/internal/application/queries/get_most_followed.go`
- `premier_goal/following/internal/application/queries/get_most_followed_by_category.go`

### Domain model files
- `premier_goal/following/internal/domain/follow.go`
- `premier_goal/following/internal/domain/follow_events.go`
- `premier_goal/following/internal/domain/follow_repostitory.go`
- `premier_goal/following/internal/domain/follow_snapshots.go`
- `premier_goal/following/internal/domain/follow_status.go`
- `premier_goal/following/internal/domain/item_type.go`
- `premier_goal/following/internal/domain/middleman_cache_repository.go`
- `premier_goal/following/internal/domain/middleman_repository.go`
- `premier_goal/following/internal/domain/registrations.go`

### Event/integration/projection handlers
- `premier_goal/following/internal/handlers/domain_events.go`
- `premier_goal/following/internal/handlers/domain_events_transaction.go`
- `premier_goal/following/internal/handlers/middleman.go`

### Postgres/repository files
- `premier_goal/following/internal/postgres/middleman_repository.go`

### SQL migrations
- `premier_goal/following/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `AddFollow`
- `ApproveFollow`
- `RejectFollow`
- `FlagFollow`
- `EditFollow`
- `RemoveFollow`
- `GetFollow`
- `GetFollowing`
- `GetMostFollowed`
- `GetMostFollowedByCategory`
- `GetFollowingBySender`
- `GetApprovedFollowing`

### Event/message constants (channel names + event/command keys)
- `FollowAggregateChannel`
- `WebSocketChannel`
- `AddFollowCommand`
- `ReplyAggregateChannel`
- `ReplyAddedEvent`
- `FollowAddedEvent`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./following/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./following/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile following up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/following && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/following && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./following/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/following/followingpb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/following/followingpb/api.proto`.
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
   - Use `premier_goal/following/followingpb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./following/...`
   - `cd <workspace-root>/premier_goal && go run ./following/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
