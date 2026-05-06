# AGENTS Guide: managers

## Business Purpose
Runs manager agents, conversations, and assistant workflows across product modules.

## Service Runtime Shape
- Entry point: `premier_goal/managers/cmd/service/main.go`
- Module composition/wiring: `premier_goal/managers/module.go`
- Codegen entrypoint: `premier_goal/managers/generate.go`
- Application facade: `premier_goal/managers/internal/application/application.go`
- gRPC server implementation: `premier_goal/managers/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/managers/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/managers/managerspb/api.proto`
- Event contract (proto): `premier_goal/managers/managerspb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/managers/managerspb/api.proto`
- `premier_goal/managers/managerspb/common_manager.proto`
- `premier_goal/managers/managerspb/events.proto`

### gRPC transport layer files
- `premier_goal/managers/internal/grpc/activity_repository.go`
- `premier_goal/managers/internal/grpc/basket_repository.go`
- `premier_goal/managers/internal/grpc/category_repository.go`
- `premier_goal/managers/internal/grpc/comment_repository.go`
- `premier_goal/managers/internal/grpc/enhanced_repository_adapter.go`
- `premier_goal/managers/internal/grpc/error_interceptor.go`
- `premier_goal/managers/internal/grpc/following_repository.go`
- `premier_goal/managers/internal/grpc/geocoding_repository.go`
- `premier_goal/managers/internal/grpc/mailer_repository.go`
- `premier_goal/managers/internal/grpc/media_repository.go`
- `premier_goal/managers/internal/grpc/messages_repository.go`
- `premier_goal/managers/internal/grpc/metric_repository.go`
- `premier_goal/managers/internal/grpc/newsletter_repository.go`
- `premier_goal/managers/internal/grpc/notification_repository.go`
- `premier_goal/managers/internal/grpc/offer_repository.go`
- `premier_goal/managers/internal/grpc/order_repository.go`
- `premier_goal/managers/internal/grpc/payment_repository.go`
- `premier_goal/managers/internal/grpc/post_repository.go`
- `premier_goal/managers/internal/grpc/product_repository.go`
- `premier_goal/managers/internal/grpc/review_repository.go`
- `premier_goal/managers/internal/grpc/scheduler_repository.go`
- `premier_goal/managers/internal/grpc/server.go`
- `premier_goal/managers/internal/grpc/server_transaction.go`
- `premier_goal/managers/internal/grpc/service_repository.go`
- `premier_goal/managers/internal/grpc/shipping_repository.go`
- `premier_goal/managers/internal/grpc/support_repository.go`
- `premier_goal/managers/internal/grpc/user_repository.go`
- `premier_goal/managers/internal/grpc/variant_repository.go`
- `premier_goal/managers/internal/grpc/vector_repository.go`
- `premier_goal/managers/internal/grpc/wishlist_repository.go`

### Application command handlers
- `premier_goal/managers/internal/application/commands/activate_manager.go`
- `premier_goal/managers/internal/application/commands/add_manager_to_conversation.go`
- `premier_goal/managers/internal/application/commands/chat_with_conversation.go`
- `premier_goal/managers/internal/application/commands/create_admin_manager.go`
- `premier_goal/managers/internal/application/commands/create_business_manager.go`
- `premier_goal/managers/internal/application/commands/create_conversation.go`
- `premier_goal/managers/internal/application/commands/create_manager.go`
- `premier_goal/managers/internal/application/commands/create_scheduler_manager.go`
- `premier_goal/managers/internal/application/commands/create_support_manager.go`
- `premier_goal/managers/internal/application/commands/create_user_manager.go`
- `premier_goal/managers/internal/application/commands/deactivate_manager.go`
- `premier_goal/managers/internal/application/commands/delete_conversation.go`
- `premier_goal/managers/internal/application/commands/ensure_consciousness_manager.go`
- `premier_goal/managers/internal/application/commands/ensure_scheduler_manager.go`
- `premier_goal/managers/internal/application/commands/process_document_input.go`
- `premier_goal/managers/internal/application/commands/process_image_input.go`
- `premier_goal/managers/internal/application/commands/process_speech_input.go`
- `premier_goal/managers/internal/application/commands/process_user_input.go`
- `premier_goal/managers/internal/application/commands/update_conversation.go`
- `premier_goal/managers/internal/application/commands/update_conversation_context.go`
- `premier_goal/managers/internal/application/commands/update_manager_configuration.go`
- `premier_goal/managers/internal/application/commands/validation.go`

### Application query handlers
- `premier_goal/managers/internal/application/queries/get_conversation.go`
- `premier_goal/managers/internal/application/queries/get_conversation_messages.go`
- `premier_goal/managers/internal/application/queries/get_conversation_stats.go`
- `premier_goal/managers/internal/application/queries/get_manager.go`
- `premier_goal/managers/internal/application/queries/get_managers.go`
- `premier_goal/managers/internal/application/queries/get_or_create_user_manager.go`
- `premier_goal/managers/internal/application/queries/get_user_conversations.go`

### Domain model files
- `premier_goal/managers/internal/domain/activity_repository.go`
- `premier_goal/managers/internal/domain/analysis_types.go`
- `premier_goal/managers/internal/domain/basket_repository.go`
- `premier_goal/managers/internal/domain/catalog_repository.go`
- `premier_goal/managers/internal/domain/category_repository.go`
- `premier_goal/managers/internal/domain/comment_repository.go`
- `premier_goal/managers/internal/domain/conversation.go`
- `premier_goal/managers/internal/domain/conversation_message.go`
- `premier_goal/managers/internal/domain/conversation_repository.go`
- `premier_goal/managers/internal/domain/conversation_snapshots.go`
- `premier_goal/managers/internal/domain/conversations_events.go`
- `premier_goal/managers/internal/domain/following_repository.go`
- `premier_goal/managers/internal/domain/geocoding_repository.go`
- `premier_goal/managers/internal/domain/interfaces.go`
- `premier_goal/managers/internal/domain/item_metric_repository.go`
- `premier_goal/managers/internal/domain/llm_journal.go`
- `premier_goal/managers/internal/domain/mailer_repository.go`
- `premier_goal/managers/internal/domain/manager.go`
- `premier_goal/managers/internal/domain/manager_events.go`
- `premier_goal/managers/internal/domain/manager_repository.go`
- `premier_goal/managers/internal/domain/manager_snapshots.go`
- `premier_goal/managers/internal/domain/media_repository.go`
- `premier_goal/managers/internal/domain/message_role.go`
- `premier_goal/managers/internal/domain/messages_repository.go`
- `premier_goal/managers/internal/domain/metric_repository.go`
- `premier_goal/managers/internal/domain/natural_repository_interfaces.go`
- `premier_goal/managers/internal/domain/newsletter_repository.go`
- `premier_goal/managers/internal/domain/notification_repository.go`
- `premier_goal/managers/internal/domain/offer_repository.go`
- `premier_goal/managers/internal/domain/order_repository.go`
- `premier_goal/managers/internal/domain/payment_repository.go`
- `premier_goal/managers/internal/domain/post_repository.go`
- `premier_goal/managers/internal/domain/product_repository.go`
- `premier_goal/managers/internal/domain/read_conversation_repository.go`
- `premier_goal/managers/internal/domain/read_messages_repository.go`
- `premier_goal/managers/internal/domain/review_repository.go`
- `premier_goal/managers/internal/domain/scheduler_repository.go`
- `premier_goal/managers/internal/domain/service_repository.go`
- `premier_goal/managers/internal/domain/shipping_repository.go`
- `premier_goal/managers/internal/domain/support_repository.go`
- `premier_goal/managers/internal/domain/user_repository.go`
- `premier_goal/managers/internal/domain/variant_repository.go`
- `premier_goal/managers/internal/domain/vector_repository.go`
- `premier_goal/managers/internal/domain/wishlist_repository.go`

### Event/integration/projection handlers
- `premier_goal/managers/internal/handlers/domain_events.go`
- `premier_goal/managers/internal/handlers/domain_events_transaction.go`
- `premier_goal/managers/internal/handlers/integration_events.go`
- `premier_goal/managers/internal/handlers/integration_events_transaction.go`
- `premier_goal/managers/internal/handlers/manager_catalog.go`
- `premier_goal/managers/internal/handlers/read_conversation.go`
- `premier_goal/managers/internal/handlers/read_messages.go`

### Postgres/repository files
- `premier_goal/managers/internal/postgres/catalog_repository.go`
- `premier_goal/managers/internal/postgres/llm_journal_repository.go`
- `premier_goal/managers/internal/postgres/read_conversation_repository.go`
- `premier_goal/managers/internal/postgres/read_messages_repository.go`

### SQL migrations
- `premier_goal/managers/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `CreateManager`
- `ActivateManager`
- `DeactivateManager`
- `UpdateManagerConfiguration`
- `GetManager`
- `GetManagers`
- `ProcessUserInput`
- `ProcessSpeechInput`
- `ProcessImageInput`
- `ProcessDocumentInput`
- `ProcessManagerRequest`
- `CreateConversation`
- `GetConversation`
- `GetUserConversations`
- `GetConversationMessages`
- `GetConversationStats`
- `AddMessageToConversation`
- `UpdateConversation`
- `UpdateConversationContext`
- `DeleteConversation`
- `ArchiveConversation`
- `ChatWithConversation`

### Event/message constants (channel names + event/command keys)
- `ManagerAggregateChannel`
- `ConversationAggregateChannel`
- `ManagerAuthorizedEvent`
- `ManagerCreatedEvent`
- `ManagerActivatedEvent`
- `ManagerDeactivatedEvent`
- `ManagerConfigurationUpdatedEvent`
- `ManagerRequestProcessedEvent`
- `ManagerParticipatingToggledEvent`
- `ManagerRenamedEvent`
- `ManagerLoggedInEvent`
- `ManagerLoggedOutEvent`
- `ConversationCreatedEvent`
- `MessageAddedEvent`
- `ConversationContextUpdatedEvent`
- `ConversationArchivedEvent`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./managers/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./managers/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile managers up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/managers && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/managers && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./managers/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/managers/managerspb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/managers/managerspb/api.proto`.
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
   - Use `premier_goal/managers/managerspb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./managers/...`
   - `cd <workspace-root>/premier_goal && go run ./managers/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
