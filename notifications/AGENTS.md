# AGENTS Guide: notifications

## Business Purpose
Creates and manages user notifications and read/unread state.

## Service Runtime Shape
- Entry point: `premier_goal/notifications/cmd/service/main.go`
- Module composition/wiring: `premier_goal/notifications/module.go`
- Codegen entrypoint: `premier_goal/notifications/generate.go`
- Application facade: `premier_goal/notifications/internal/application/application.go`
- gRPC server implementation: `premier_goal/notifications/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/notifications/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/notifications/notificationspb/api.proto`
- Event contract (proto): `(not found)`
- Message contract (proto): `premier_goal/notifications/notificationspb/messages.proto`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/notifications/notificationspb/api.proto`
- `premier_goal/notifications/notificationspb/messages.proto`

### gRPC transport layer files
- `premier_goal/notifications/internal/grpc/product_repository.go`
- `premier_goal/notifications/internal/grpc/server.go`
- `premier_goal/notifications/internal/grpc/server_transaction.go`
- `premier_goal/notifications/internal/grpc/user_repository.go`

### Application command handlers
- `premier_goal/notifications/internal/application/commands/add_basket_alert.go`
- `premier_goal/notifications/internal/application/commands/add_comment_alert.go`
- `premier_goal/notifications/internal/application/commands/add_following_alert.go`
- `premier_goal/notifications/internal/application/commands/add_interaction_alert.go`
- `premier_goal/notifications/internal/application/commands/add_message_alert.go`
- `premier_goal/notifications/internal/application/commands/add_offer_alert.go`
- `premier_goal/notifications/internal/application/commands/add_order_alert.go`
- `premier_goal/notifications/internal/application/commands/add_payment_alert.go`
- `premier_goal/notifications/internal/application/commands/add_product_alert.go`
- `premier_goal/notifications/internal/application/commands/add_review_alert.go`
- `premier_goal/notifications/internal/application/commands/add_support_alert.go`
- `premier_goal/notifications/internal/application/commands/add_wishlist_alert.go`
- `premier_goal/notifications/internal/application/commands/delete_alert.go`
- `premier_goal/notifications/internal/application/commands/read_alert.go`
- `premier_goal/notifications/internal/application/commands/update_preferences.go`

### Application query handlers
- `premier_goal/notifications/internal/application/queries/get_alerts_by_type.go`
- `premier_goal/notifications/internal/application/queries/get_preferences.go`
- `premier_goal/notifications/internal/application/queries/list_alerts.go`

### Domain model files
- `premier_goal/notifications/internal/domain/alert.go`
- `premier_goal/notifications/internal/domain/alert_events.go`
- `premier_goal/notifications/internal/domain/alert_repository.go`
- `premier_goal/notifications/internal/domain/alert_snapshots.go`
- `premier_goal/notifications/internal/domain/alert_type.go`
- `premier_goal/notifications/internal/domain/catalog_repository.go`
- `premier_goal/notifications/internal/domain/preferences.go`
- `premier_goal/notifications/internal/domain/product.go`
- `premier_goal/notifications/internal/domain/product_cache_repository.go`
- `premier_goal/notifications/internal/domain/product_repository.go`
- `premier_goal/notifications/internal/domain/registrations.go`
- `premier_goal/notifications/internal/domain/user.go`
- `premier_goal/notifications/internal/domain/user_cache_repository.go`
- `premier_goal/notifications/internal/domain/user_repository.go`

### Event/integration/projection handlers
- `premier_goal/notifications/internal/handlers/domain_events.go`
- `premier_goal/notifications/internal/handlers/domain_events_transaction.go`
- `premier_goal/notifications/internal/handlers/integration_events.go`
- `premier_goal/notifications/internal/handlers/integration_events_transaction.go`
- `premier_goal/notifications/internal/handlers/middleman.go`

### Postgres/repository files
- `premier_goal/notifications/internal/postgres/catalog_repository.go`
- `premier_goal/notifications/internal/postgres/preferences_repository.go`
- `premier_goal/notifications/internal/postgres/product_cache_repository.go`
- `premier_goal/notifications/internal/postgres/user_cache_repository.go`

### SQL migrations
- `premier_goal/notifications/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `ListAlerts`
- `GetAlertsByType`
- `MarkAlertAsRead`
- `MarkAllAlertsAsRead`
- `DeleteAlert`
- `GetUnreadCount`
- `GetNotificationStats`
- `GetNotificationPreferences`
- `UpdateNotificationPreferences`

### Event/message constants (channel names + event/command keys)
- (none found)
- `AlertAggregateChannel`
- `BasketAlertAddedEvent`
- `CommentAlertAddedEvent`
- `InteractionAlertAddedEvent`
- `MessageAlertAddedEvent`
- `OfferAlertAddedEvent`
- `ProductAlertAddedEvent`
- `SupportAlertAddedEvent`
- `UserAlertAddedEvent`
- `WishlistAlertAddedEvent`
- `OrderAlertAddedEvent`
- `ReviewAlertAddedEvent`
- `PaymentAlertAddedEvent`
- `FollowingAlertAddedEvent`
- `AlertReadEvent`

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./notifications/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./notifications/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile notifications up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/notifications && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/notifications && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./notifications/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/notifications/notificationspb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/notifications/notificationspb/api.proto`.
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
   - Use `(not found)` for event payload contract updates.
   - Use `premier_goal/notifications/notificationspb/messages.proto` for message-bus command/event envelope updates.
4. Regenerate protobuf/generated artifacts (`go generate ./...`).
5. Update producer-side event publishing in `internal/handlers/domain_events*.go`.
6. Update consumer-side subscriptions/projections in `internal/handlers/integration_events*.go` and command-message handlers.
7. If removing events, remove constants, subscriptions, switch cases, and serde registrations together.

## SQL / Postgres Change Workflow
1. Add a new numbered SQL migration in `migrations/`; do not edit historical migrations.
2. Update read/write repositories under `internal/postgres` (or equivalent repository folders) to match schema updates.
3. Verify migration startup path in service bootstrap/main wiring.
4. Run smoke and tests:
   - `cd <workspace-root>/premier_goal && go test ./notifications/...`
   - `cd <workspace-root>/premier_goal && go run ./notifications/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
