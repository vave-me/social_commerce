# AGENTS Guide: services

## Business Purpose
Owns service-listing entities and service-listing lifecycle operations.

## Service Runtime Shape
- Entry point: `premier_goal/services/cmd/service/main.go`
- Module composition/wiring: `premier_goal/services/module.go`
- Codegen entrypoint: `premier_goal/services/generate.go`
- Application facade: `premier_goal/services/internal/application/application.go`
- gRPC server implementation: `premier_goal/services/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/services/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/services/servicespb/api.proto`
- Event contract (proto): `premier_goal/services/servicespb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/services/servicespb/api.proto`
- `premier_goal/services/servicespb/common.proto`
- `premier_goal/services/servicespb/events.proto`

### gRPC transport layer files
- `premier_goal/services/internal/grpc/server.go`
- `premier_goal/services/internal/grpc/server_transaction.go`

### Application command handlers
- `premier_goal/services/internal/application/commands/add_service.go`
- `premier_goal/services/internal/application/commands/archive_service.go`
- `premier_goal/services/internal/application/commands/change_service_location.go`
- `premier_goal/services/internal/application/commands/decrease_service_price.go`
- `premier_goal/services/internal/application/commands/increase_service_price.go`
- `premier_goal/services/internal/application/commands/rebrand_service.go`
- `premier_goal/services/internal/application/commands/remove_service.go`
- `premier_goal/services/internal/application/commands/toggle_service_negotiable.go`
- `premier_goal/services/internal/application/commands/update_service.go`

### Application query handlers
- `premier_goal/services/internal/application/queries/get_catalog.go`
- `premier_goal/services/internal/application/queries/get_negotiable_services.go`
- `premier_goal/services/internal/application/queries/get_public_catalog.go`
- `premier_goal/services/internal/application/queries/get_service.go`
- `premier_goal/services/internal/application/queries/get_services.go`
- `premier_goal/services/internal/application/queries/get_services_by_category.go`
- `premier_goal/services/internal/application/queries/get_services_by_category_slug.go`
- `premier_goal/services/internal/application/queries/get_services_with_filter.go`

### Domain model files
- `premier_goal/services/internal/domain/attributes.go`
- `premier_goal/services/internal/domain/catalog_cache_repository.go`
- `premier_goal/services/internal/domain/catalog_repository.go`
- `premier_goal/services/internal/domain/fake_product_repository.go`
- `premier_goal/services/internal/domain/options.go`
- `premier_goal/services/internal/domain/product_condition.go`
- `premier_goal/services/internal/domain/product_repository.go`
- `premier_goal/services/internal/domain/service.go`
- `premier_goal/services/internal/domain/service_events.go`
- `premier_goal/services/internal/domain/service_snapshots.go`
- `premier_goal/services/internal/domain/service_status.go`
- `premier_goal/services/internal/domain/user_type.go`

### Event/integration/projection handlers
- `premier_goal/services/internal/handlers/catalog.go`
- `premier_goal/services/internal/handlers/domain_events.go`
- `premier_goal/services/internal/handlers/domain_events_transaction.go`

### Postgres/repository files
- `premier_goal/services/internal/postgres/catalog_repository.go`

### SQL migrations
- `premier_goal/services/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `AddService`
- `GetService`
- `GetServices`
- `GetServicesByCategory`
- `GetServicesByCategorySlug`
- `GetServicesWithFilter`
- `GetCatalog`
- `GetPublicCatalog`
- `RemoveService`
- `UpdateServicePrice`
- `RebrandService`
- `UpdateService`
- `AdjustServiceStock`
- `ArchiveService`
- `MarkServiceSold`
- `MarkServiceLeased`
- `IncreaseServicePrice`
- `DecreaseServicePrice`

### Event/message constants (channel names + event/command keys)
- `ServiceAggregateChannel`
- `ServiceAddedEvent`
- `ServiceUpdatedEvent`
- `ServiceRebrandedEvent`
- `ServicePriceIncreasedEvent`
- `ServicePriceDecreasedEvent`
- `ServiceStockAdjustedEvent`
- `ServiceRemovedEvent`
- `ServiceArchivedEvent`
- `ServiceNegotiableToggledEvent`
- `ServiceSoldEvent`
- `ServiceLeasedEvent`
- `ServicePawnedEvent`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./services/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./services/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile services up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/services && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/services && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./services/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/services/servicespb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/services/servicespb/api.proto`.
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
   - Use `premier_goal/services/servicespb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./services/...`
   - `cd <workspace-root>/premier_goal && go run ./services/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
