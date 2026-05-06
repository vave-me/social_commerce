# AGENTS Guide: messages

## Business Purpose
Owns messaging state and messaging-related event propagation.

## Service Runtime Shape
- Entry point: `premier_goal/messages/cmd/service/main.go`
- Module composition/wiring: `premier_goal/messages/module.go`
- Codegen entrypoint: `premier_goal/messages/generate.go`
- Application facade: `premier_goal/messages/internal/application/application.go`
- gRPC server implementation: `premier_goal/messages/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/messages/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/messages/messagespb/api.proto`
- Event contract (proto): `premier_goal/messages/messagespb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/messages/messagespb/api.proto`
- `premier_goal/messages/messagespb/events.proto`

### gRPC transport layer files
- `premier_goal/messages/internal/grpc/server.go`
- `premier_goal/messages/internal/grpc/server_transaction.go`

### Application command handlers
- `premier_goal/messages/internal/application/commands/archive_conversation.go`
- `premier_goal/messages/internal/application/commands/delete_conversation.go`
- `premier_goal/messages/internal/application/commands/delete_message.go`
- `premier_goal/messages/internal/application/commands/mark_message_as_read.go`
- `premier_goal/messages/internal/application/commands/report_conversation.go`
- `premier_goal/messages/internal/application/commands/send_message.go`
- `premier_goal/messages/internal/application/commands/start_conversation.go`

### Application query handlers
- `premier_goal/messages/internal/application/queries/get_conversation.go`
- `premier_goal/messages/internal/application/queries/get_conversation_by_recipient_and_item.go`
- `premier_goal/messages/internal/application/queries/get_conversations.go`
- `premier_goal/messages/internal/application/queries/get_message.go`
- `premier_goal/messages/internal/application/queries/get_messages.go`

### Domain model files
- `premier_goal/messages/internal/domain/conversation.go`
- `premier_goal/messages/internal/domain/conversation_events.go`
- `premier_goal/messages/internal/domain/conversation_repository.go`
- `premier_goal/messages/internal/domain/conversation_snapshots.go`
- `premier_goal/messages/internal/domain/conversation_status.go`
- `premier_goal/messages/internal/domain/message.go`
- `premier_goal/messages/internal/domain/message_events.go`
- `premier_goal/messages/internal/domain/message_repository.go`
- `premier_goal/messages/internal/domain/message_snapshots.go`
- `premier_goal/messages/internal/domain/messenger_repository.go`
- `premier_goal/messages/internal/domain/middleman_repository.go`
- `premier_goal/messages/internal/domain/registrations.go`
- `premier_goal/messages/internal/domain/user.go`

### Event/integration/projection handlers
- `premier_goal/messages/internal/handlers/domain_events.go`
- `premier_goal/messages/internal/handlers/domain_events_transaction.go`
- `premier_goal/messages/internal/handlers/messenger.go`
- `premier_goal/messages/internal/handlers/middleman.go`
- `premier_goal/messages/internal/handlers/websocket_events.go`
- `premier_goal/messages/internal/handlers/websocket_events_transaction.go`

### Postgres/repository files
- `premier_goal/messages/internal/postgres/messenger_repository.go`
- `premier_goal/messages/internal/postgres/middleman_repository.go`

### SQL migrations
- `premier_goal/messages/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `StartConversation`
- `RestoreConversation`
- `ArchiveConversation`
- `GetConversation`
- `GetConversationByRecipientAndItem`
- `GetConversations`
- `GetActiveConversations`
- `SendMessage`
- `DeleteMessage`
- `GetMessage`
- `GetMessages`

### Event/message constants (channel names + event/command keys)
- `WebSocketChannel`
- `SendMessageCommand`
- `ConversationAggregateChannel`
- `ConversationStartedEvent`
- `ConversationActiveToggledEvent`
- `ConversationRebrandedEvent`
- `MessageAggregateChannel`
- `MessageSentEvent`
- `MessageDeletedEvent`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./messages/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./messages/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile messages up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/messages && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/messages && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./messages/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/messages/messagespb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/messages/messagespb/api.proto`.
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
   - Use `premier_goal/messages/messagespb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./messages/...`
   - `cd <workspace-root>/premier_goal && go run ./messages/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
