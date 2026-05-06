# AGENTS Guide: support

## Business Purpose
Manages support workflows (tickets/issues/messages) and support read models.

## Service Runtime Shape
- Entry point: `premier_goal/support/cmd/service/main.go`
- Module composition/wiring: `premier_goal/support/module.go`
- Codegen entrypoint: `premier_goal/support/generate.go`
- Application facade: `premier_goal/support/internal/application/application.go`
- gRPC server implementation: `premier_goal/support/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/support/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/support/supportpb/api.proto`
- Event contract (proto): `premier_goal/support/supportpb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/support/supportpb/api.proto`
- `premier_goal/support/supportpb/common.proto`
- `premier_goal/support/supportpb/events.proto`

### gRPC transport layer files
- `premier_goal/support/internal/grpc/server.go`
- `premier_goal/support/internal/grpc/server_transaction.go`

### Application command handlers
- `premier_goal/support/internal/application/commands/add_internal_note.go`
- `premier_goal/support/internal/application/commands/add_ticket_reply.go`
- `premier_goal/support/internal/application/commands/assign_ticket.go`
- `premier_goal/support/internal/application/commands/close_support_channel.go`
- `premier_goal/support/internal/application/commands/close_ticket.go`
- `premier_goal/support/internal/application/commands/create_support_channel.go`
- `premier_goal/support/internal/application/commands/create_ticket.go`
- `premier_goal/support/internal/application/commands/escalate_ticket.go`
- `premier_goal/support/internal/application/commands/link_tickets.go`
- `premier_goal/support/internal/application/commands/merge_tickets.go`
- `premier_goal/support/internal/application/commands/placeholder_commands.go`
- `premier_goal/support/internal/application/commands/reactivate_support_channel.go`
- `premier_goal/support/internal/application/commands/reopen_ticket.go`
- `premier_goal/support/internal/application/commands/resolve_ticket.go`
- `premier_goal/support/internal/application/commands/update_support_channel_settings.go`
- `premier_goal/support/internal/application/commands/update_ticket.go`
- `premier_goal/support/internal/application/commands/update_ticket_priority.go`

### Application query handlers
- `premier_goal/support/internal/application/queries/count_channel_tickets.go`
- `premier_goal/support/internal/application/queries/count_tickets.go`
- `premier_goal/support/internal/application/queries/get_support.go`
- `premier_goal/support/internal/application/queries/get_support_channel.go`
- `premier_goal/support/internal/application/queries/get_ticket.go`
- `premier_goal/support/internal/application/queries/get_tickets.go`
- `premier_goal/support/internal/application/queries/queries.go`
- `premier_goal/support/internal/application/queries/search_tickets.go`

### Domain model files
- `premier_goal/support/internal/domain/analytics_types.go`
- `premier_goal/support/internal/domain/middleman_repository.go`
- `premier_goal/support/internal/domain/support_channel.go`
- `premier_goal/support/internal/domain/support_events.go`
- `premier_goal/support/internal/domain/support_repository.go`
- `premier_goal/support/internal/domain/support_snapshots.go`
- `premier_goal/support/internal/domain/support_status.go`
- `premier_goal/support/internal/domain/ticket.go`

### Event/integration/projection handlers
- `premier_goal/support/internal/handlers/catalog.go`
- `premier_goal/support/internal/handlers/domain_events.go`
- `premier_goal/support/internal/handlers/domain_events_transaction.go`
- `premier_goal/support/internal/handlers/integration_events.go`
- `premier_goal/support/internal/handlers/integration_events_transaction.go`

### Postgres/repository files
- `premier_goal/support/internal/postgres/ai_configuration_repository.go`
- `premier_goal/support/internal/postgres/communication_repository.go`
- `premier_goal/support/internal/postgres/knowledge_article_catalog_repository.go`
- `premier_goal/support/internal/postgres/middleman_repository.go`
- `premier_goal/support/internal/postgres/support_channel_catalog_repository.go`
- `premier_goal/support/internal/postgres/ticket_catalog_repository.go`

### SQL migrations
- `premier_goal/support/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `CreateSupportChannel`
- `GetSupportChannel`
- `GetUserSupportChannels`
- `UpdateSupportChannelSettings`
- `CloseSupportChannel`
- `ReactivateSupportChannel`
- `CreateTicket`
- `GetTicket`
- `GetTickets`
- `GetChannelTickets`
- `ListTickets`
- `UpdateTicket`
- `AssignTicket`
- `UpdateTicketPriority`
- `EscalateTicket`
- `ResolveTicket`
- `ReopenTicket`
- `CloseTicket`
- `MergeTickets`
- `LinkTickets`
- `AddTicketReply`
- `AddInternalNote`
- `GetTicketCommunications`
- `EnableAISupport`
- `ConfigureAIAssistant`
- `HandoffToHuman`
- `HandoffToAI`
- `GetAISuggestions`
- `CreateKnowledgeArticle`
- `GetKnowledgeArticle`
- `SearchKnowledgeBase`
- `LinkArticleToTicket`
- `RateArticle`
- `GetSupportMetrics`
- `GetAgentPerformance`
- `GetTicketAnalytics`

### Event/message constants (channel names + event/command keys)
- `SupportChannelAggregateChannel`
- `TicketAggregateChannel`
- `CommunicationAggregateChannel`
- `SupportChannelCreatedEvent`
- `SupportChannelSettingsUpdatedEvent`
- `SupportChannelClosedEvent`
- `SupportChannelReactivatedEvent`
- `TicketCreatedEvent`
- `TicketUpdatedEvent`
- `TicketAssignedEvent`
- `TicketPriorityUpdatedEvent`
- `TicketEscalatedEvent`
- `TicketResolvedEvent`
- `TicketReopenedEvent`
- `TicketClosedEvent`
- `TicketsMergedEvent`
- `TicketsLinkedEvent`
- `TicketReplyAddedEvent`
- `InternalNoteAddedEvent`
- `AISupportEnabledEvent`
- `AIConfigurationUpdatedEvent`
- `HandoffToHumanOccurredEvent`
- `HandoffToAIOccurredEvent`
- `AIResponseGeneratedEvent`
- `KnowledgeArticleCreatedEvent`
- `ArticleLinkedToTicketEvent`
- `ArticleRatedEvent`
- `SLABreachedEvent`
- `CustomerSatisfactionRecordedEvent`
- `ResolutionTimeRecordedEvent`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./support/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./support/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile support up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/support && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/support && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./support/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/support/supportpb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/support/supportpb/api.proto`.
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
   - Use `premier_goal/support/supportpb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./support/...`
   - `cd <workspace-root>/premier_goal && go run ./support/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
