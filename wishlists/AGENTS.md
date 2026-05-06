# AGENTS Guide: wishlists

## Business Purpose
Maintains wishlist/saved-item state and wishlist retrieval/manipulation.

## Service Runtime Shape
- Entry point: `premier_goal/wishlists/cmd/service/main.go`
- Module composition/wiring: `premier_goal/wishlists/module.go`
- Codegen entrypoint: `premier_goal/wishlists/generate.go`
- Application facade: `premier_goal/wishlists/internal/application/application.go`
- gRPC server implementation: `premier_goal/wishlists/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/wishlists/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/wishlists/wishlistspb/api.proto`
- Event contract (proto): `premier_goal/wishlists/wishlistspb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/wishlists/wishlistspb/api.proto`
- `premier_goal/wishlists/wishlistspb/events.proto`

### gRPC transport layer files
- `premier_goal/wishlists/internal/grpc/product_repository.go`
- `premier_goal/wishlists/internal/grpc/server.go`
- `premier_goal/wishlists/internal/grpc/server_transaction.go`

### Application command handlers
- `premier_goal/wishlists/internal/application/commands/add_wishlist_item.go`
- `premier_goal/wishlists/internal/application/commands/create_wishlist.go`
- `premier_goal/wishlists/internal/application/commands/remove_wishlist.go`
- `premier_goal/wishlists/internal/application/commands/remove_wishlist_item.go`

### Application query handlers
- `premier_goal/wishlists/internal/application/queries/get_metrics.go`
- `premier_goal/wishlists/internal/application/queries/get_wishlist.go`
- `premier_goal/wishlists/internal/application/queries/get_wishlist_item.go`
- `premier_goal/wishlists/internal/application/queries/get_wishlist_items.go`
- `premier_goal/wishlists/internal/application/queries/get_wishlists.go`

### Domain model files
- `premier_goal/wishlists/internal/domain/catalog_repository.go`
- `premier_goal/wishlists/internal/domain/middleman_repository.go`
- `premier_goal/wishlists/internal/domain/product.go`
- `premier_goal/wishlists/internal/domain/product_cache_repository.go`
- `premier_goal/wishlists/internal/domain/product_repository.go`
- `premier_goal/wishlists/internal/domain/wishlist.go`
- `premier_goal/wishlists/internal/domain/wishlist_events.go`
- `premier_goal/wishlists/internal/domain/wishlist_item.go`
- `premier_goal/wishlists/internal/domain/wishlist_item_events.go`
- `premier_goal/wishlists/internal/domain/wishlist_item_repository.go`
- `premier_goal/wishlists/internal/domain/wishlist_preferences.go`
- `premier_goal/wishlists/internal/domain/wishlist_repository.go`
- `premier_goal/wishlists/internal/domain/wishlist_snapshots.go`
- `premier_goal/wishlists/internal/domain/wislist_item_snapshots.go`

### Event/integration/projection handlers
- `premier_goal/wishlists/internal/handlers/catalog.go`
- `premier_goal/wishlists/internal/handlers/domain_events.go`
- `premier_goal/wishlists/internal/handlers/domain_events_transaction.go`
- `premier_goal/wishlists/internal/handlers/integration_events.go`
- `premier_goal/wishlists/internal/handlers/integration_events_transaction.go`
- `premier_goal/wishlists/internal/handlers/middleman.go`

### Postgres/repository files
- `premier_goal/wishlists/internal/postgres/catalog_repository.go`
- `premier_goal/wishlists/internal/postgres/middleman_repository.go`
- `premier_goal/wishlists/internal/postgres/product_cache_repository.go`

### SQL migrations
- `premier_goal/wishlists/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `CreateWishlist`
- `GetWishlist`
- `GetWishlists`
- `GetWishlistItems`
- `RemoveWishlist`
- `AddWishlistItem`
- `RemoveWishlistItem`
- `GetWishlistItem`

### Event/message constants (channel names + event/command keys)
- `WishlistAggregateChannel`
- `WishlistCreatedEvent`
- `WishlistRemovedEvent`
- `WishlistItemAggregateChannel`
- `WishlistItemAddedEvent`
- `WishlistItemRemovedEvent`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./wishlists/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./wishlists/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile wishlists up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/wishlists && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/wishlists && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./wishlists/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/wishlists/wishlistspb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/wishlists/wishlistspb/api.proto`.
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
   - Use `premier_goal/wishlists/wishlistspb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./wishlists/...`
   - `cd <workspace-root>/premier_goal && go run ./wishlists/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
