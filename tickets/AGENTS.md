# AGENTS Guide: tickets

## Business Purpose
Handles event ticket inventory, sales, transfers, and validation workflows.

## Service Runtime Shape
- Entry point: `premier_goal/tickets/cmd/service/main.go`
- Module composition/wiring: `premier_goal/tickets/module.go`
- Codegen entrypoint: `premier_goal/tickets/generate.go`
- Application facade: `premier_goal/tickets/internal/application/application.go`
- gRPC server implementation: `premier_goal/tickets/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/tickets/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/tickets/ticketspb/api.proto`
- Event contract (proto): `premier_goal/tickets/ticketspb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/tickets/ticketspb/api.proto`
- `premier_goal/tickets/ticketspb/common.proto`
- `premier_goal/tickets/ticketspb/events.proto`

### gRPC transport layer files
- `premier_goal/tickets/internal/grpc/server.go`
- `premier_goal/tickets/internal/grpc/server_transaction.go`

### Application command handlers
- `premier_goal/tickets/internal/application/commands/add_sector.go`
- `premier_goal/tickets/internal/application/commands/cancel_match.go`
- `premier_goal/tickets/internal/application/commands/cancel_ticket.go`
- `premier_goal/tickets/internal/application/commands/close_match_sales.go`
- `premier_goal/tickets/internal/application/commands/create_match.go`
- `premier_goal/tickets/internal/application/commands/create_season_ticket.go`
- `premier_goal/tickets/internal/application/commands/create_stadium.go`
- `premier_goal/tickets/internal/application/commands/initialize_sector_seats.go`
- `premier_goal/tickets/internal/application/commands/open_match_sales.go`
- `premier_goal/tickets/internal/application/commands/postpone_match.go`
- `premier_goal/tickets/internal/application/commands/publish_match.go`
- `premier_goal/tickets/internal/application/commands/purchase_ticket.go`
- `premier_goal/tickets/internal/application/commands/purchase_tickets.go`
- `premier_goal/tickets/internal/application/commands/refund_ticket.go`
- `premier_goal/tickets/internal/application/commands/renew_season_ticket.go`
- `premier_goal/tickets/internal/application/commands/reserve_tickets.go`
- `premier_goal/tickets/internal/application/commands/transfer_ticket.go`
- `premier_goal/tickets/internal/application/commands/update_match.go`
- `premier_goal/tickets/internal/application/commands/update_sector_pricing.go`
- `premier_goal/tickets/internal/application/commands/validate_ticket.go`

### Application query handlers
- `premier_goal/tickets/internal/application/queries/get_match.go`
- `premier_goal/tickets/internal/application/queries/get_match_catalog.go`
- `premier_goal/tickets/internal/application/queries/get_seat_map.go`
- `premier_goal/tickets/internal/application/queries/get_sector_availability.go`
- `premier_goal/tickets/internal/application/queries/get_stadium.go`
- `premier_goal/tickets/internal/application/queries/get_ticket.go`
- `premier_goal/tickets/internal/application/queries/get_upcoming_matches.go`
- `premier_goal/tickets/internal/application/queries/get_user_tickets.go`
- `premier_goal/tickets/internal/application/queries/get_user_upcoming_matches.go`
- `premier_goal/tickets/internal/application/queries/search_matches.go`

### Domain model files
- `premier_goal/tickets/internal/domain/match.go`
- `premier_goal/tickets/internal/domain/match_domain_repository.go`
- `premier_goal/tickets/internal/domain/match_events.go`
- `premier_goal/tickets/internal/domain/match_repository.go`
- `premier_goal/tickets/internal/domain/match_snapshots.go`
- `premier_goal/tickets/internal/domain/season_ticket.go`
- `premier_goal/tickets/internal/domain/season_ticket_events.go`
- `premier_goal/tickets/internal/domain/season_ticket_snapshots.go`
- `premier_goal/tickets/internal/domain/stadium.go`
- `premier_goal/tickets/internal/domain/stadium_events.go`
- `premier_goal/tickets/internal/domain/stadium_snapshots.go`
- `premier_goal/tickets/internal/domain/ticket.go`
- `premier_goal/tickets/internal/domain/ticket_events.go`
- `premier_goal/tickets/internal/domain/ticket_repository.go`
- `premier_goal/tickets/internal/domain/ticket_snapshots.go`

### Event/integration/projection handlers
- `premier_goal/tickets/internal/handlers/commands.go`
- `premier_goal/tickets/internal/handlers/commands_transaction.go`
- `premier_goal/tickets/internal/handlers/domain_events.go`
- `premier_goal/tickets/internal/handlers/domain_events_transaction.go`
- `premier_goal/tickets/internal/handlers/match_handlers.go`
- `premier_goal/tickets/internal/handlers/ticket_handlers.go`

### Postgres/repository files
- `premier_goal/tickets/internal/postgres/match_catalog_repository.go`
- `premier_goal/tickets/internal/postgres/match_domain_repository.go`
- `premier_goal/tickets/internal/postgres/match_repository.go`
- `premier_goal/tickets/internal/postgres/season_ticket_domain_repository.go`
- `premier_goal/tickets/internal/postgres/stadium_domain_repository.go`
- `premier_goal/tickets/internal/postgres/ticket_domain_repository.go`
- `premier_goal/tickets/internal/postgres/ticket_repository.go`

### SQL migrations
- `premier_goal/tickets/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `CreateMatch`
- `GetMatch`
- `UpdateMatch`
- `OpenMatchSales`
- `CloseMatchSales`
- `CancelMatch`
- `PostponeMatch`
- `UpdateSectorPricing`
- `GetSectorAvailability`
- `PurchaseTickets`
- `ReserveTickets`
- `GetTicket`
- `TransferTicket`
- `ValidateTicket`
- `CancelTicket`
- `RefundTicket`
- `GetUserTickets`
- `GetUserUpcomingMatches`
- `GetUpcomingMatches`
- `SearchMatches`
- `CreateSeasonTicket`
- `RenewSeasonTicket`
- `CreateStadium`
- `GetStadium`

### Event/message constants (channel names + event/command keys)
- `TicketAggregateChannel`
- `MatchAggregateChannel`
- `TicketCreatedEvent`
- `TicketPurchasedEvent`
- `TicketTransferredEvent`
- `TicketCancelledEvent`
- `TicketRefundedEvent`
- `TicketValidatedEvent`
- `TicketResoldEvent`
- `TicketReservedEvent`
- `ReservationExpiredEvent`
- `MatchCreatedEvent`
- `MatchCancelledEvent`
- `MatchPostponedEvent`
- `SectorPriceUpdatedEvent`
- `CommandChannel`
- `ReserveTicketCommand`
- `ReleaseTicketCommand`
- `ReserveTicketsCommand`
- `ReleaseTicketsCommand`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./tickets/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./tickets/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile tickets up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/tickets && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/tickets && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./tickets/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/tickets/ticketspb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/tickets/ticketspb/api.proto`.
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
   - Use `premier_goal/tickets/ticketspb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./tickets/...`
   - `cd <workspace-root>/premier_goal && go run ./tickets/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
