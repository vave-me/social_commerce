# AGENTS Guide: erp

## Business Purpose
Coordinates ERP connectors, invoice and return lifecycles, and inventory synchronization with external systems.

## Service Runtime Shape
- Entry point: `premier_goal/erp/cmd/service/main.go`
- Module composition/wiring: `premier_goal/erp/module.go`
- Codegen entrypoint: `premier_goal/erp/generate.go`
- Application facade: `premier_goal/erp/internal/application/application.go`
- gRPC server implementation: `premier_goal/erp/internal/grpc/server.go`
- gRPC transaction wrapper: `premier_goal/erp/internal/grpc/server_transaction.go`
- API contract (proto): `premier_goal/erp/erppb/api.proto`
- Event contract (proto): `premier_goal/erp/erppb/events.proto`
- Message contract (proto): `(not found)`

## Concrete Files To Read First
### Proto contracts
- `premier_goal/erp/erppb/api.proto`
- `premier_goal/erp/erppb/events.proto`

### gRPC transport layer files
- `premier_goal/erp/internal/grpc/product_repository.go`
- `premier_goal/erp/internal/grpc/server.go`
- `premier_goal/erp/internal/grpc/server_transaction.go`

### Application command handlers
- `premier_goal/erp/internal/application/commands/add_connector.go`
- `premier_goal/erp/internal/application/commands/approve_invoice.go`
- `premier_goal/erp/internal/application/commands/approve_return.go`
- `premier_goal/erp/internal/application/commands/complete_return.go`
- `premier_goal/erp/internal/application/commands/create_inventory_reservation.go`
- `premier_goal/erp/internal/application/commands/create_invoice.go`
- `premier_goal/erp/internal/application/commands/create_return.go`
- `premier_goal/erp/internal/application/commands/fulfill_inventory_reservation.go`
- `premier_goal/erp/internal/application/commands/helpers.go`
- `premier_goal/erp/internal/application/commands/process_return_start.go`
- `premier_goal/erp/internal/application/commands/process_webhook.go`
- `premier_goal/erp/internal/application/commands/record_invoice_payment.go`
- `premier_goal/erp/internal/application/commands/register_connector.go`
- `premier_goal/erp/internal/application/commands/reject_return.go`
- `premier_goal/erp/internal/application/commands/release_inventory_reservation.go`
- `premier_goal/erp/internal/application/commands/remove_connector.go`
- `premier_goal/erp/internal/application/commands/restock_return_items.go`
- `premier_goal/erp/internal/application/commands/send_invoice.go`
- `premier_goal/erp/internal/application/commands/send_order.go`
- `premier_goal/erp/internal/application/commands/sync_customers.go`
- `premier_goal/erp/internal/application/commands/sync_invoice_to_erp.go`
- `premier_goal/erp/internal/application/commands/sync_prices.go`
- `premier_goal/erp/internal/application/commands/sync_products.go`
- `premier_goal/erp/internal/application/commands/sync_return_to_erp.go`
- `premier_goal/erp/internal/application/commands/sync_stock.go`
- `premier_goal/erp/internal/application/commands/toggle_connector.go`
- `premier_goal/erp/internal/application/commands/transfer_inventory_reservation.go`
- `premier_goal/erp/internal/application/commands/update_connector.go`
- `premier_goal/erp/internal/application/commands/update_inventory_reservation.go`
- `premier_goal/erp/internal/application/commands/void_invoice.go`

### Application query handlers
- `premier_goal/erp/internal/application/queries/get_connector_status.go`
- `premier_goal/erp/internal/application/queries/get_sync_history.go`
- `premier_goal/erp/internal/application/queries/list_connectors.go`

### Domain model files
- `premier_goal/erp/internal/domain/attributes.go`
- `premier_goal/erp/internal/domain/connector_repository.go`
- `premier_goal/erp/internal/domain/entity_type.go`
- `premier_goal/erp/internal/domain/events.go`
- `premier_goal/erp/internal/domain/inventory_reservation.go`
- `premier_goal/erp/internal/domain/inventory_reservation_events.go`
- `premier_goal/erp/internal/domain/inventory_reservation_snapshots.go`
- `premier_goal/erp/internal/domain/invoice.go`
- `premier_goal/erp/internal/domain/invoice_action.go`
- `premier_goal/erp/internal/domain/invoice_events.go`
- `premier_goal/erp/internal/domain/invoice_snapshots.go`
- `premier_goal/erp/internal/domain/invoice_types.go`
- `premier_goal/erp/internal/domain/options.go`
- `premier_goal/erp/internal/domain/order.go`
- `premier_goal/erp/internal/domain/order_repository.go`
- `premier_goal/erp/internal/domain/payment.go`
- `premier_goal/erp/internal/domain/payment_repository.go`
- `premier_goal/erp/internal/domain/product.go`
- `premier_goal/erp/internal/domain/product_condition.go`
- `premier_goal/erp/internal/domain/product_status.go`
- `premier_goal/erp/internal/domain/repositories.go`
- `premier_goal/erp/internal/domain/return.go`
- `premier_goal/erp/internal/domain/return_events.go`
- `premier_goal/erp/internal/domain/return_snapshots.go`
- `premier_goal/erp/internal/domain/return_types.go`
- `premier_goal/erp/internal/domain/seller_type.go`
- `premier_goal/erp/internal/domain/sync_events.go`
- `premier_goal/erp/internal/domain/sync_models.go`
- `premier_goal/erp/internal/domain/types.go`
- `premier_goal/erp/internal/domain/variant.go`

### Event/integration/projection handlers
- `premier_goal/erp/internal/handlers/commands.go`
- `premier_goal/erp/internal/handlers/commands_transaction.go`
- `premier_goal/erp/internal/handlers/domain_events.go`
- `premier_goal/erp/internal/handlers/domain_events_handlers.go`
- `premier_goal/erp/internal/handlers/domain_events_transaction.go`
- `premier_goal/erp/internal/handlers/integration_events.go`
- `premier_goal/erp/internal/handlers/integration_events_transaction.go`

### Postgres/repository files
- `premier_goal/erp/internal/postgres/connector_repository.go`
- `premier_goal/erp/internal/postgres/invoice_sync_repository.go`
- `premier_goal/erp/internal/postgres/order_sync_repository.go`
- `premier_goal/erp/internal/postgres/sync_configuration_repository.go`
- `premier_goal/erp/internal/postgres/sync_log_repository.go`
- `premier_goal/erp/internal/postgres/sync_status_repository.go`
- `premier_goal/erp/internal/postgres/webhook_event_repository.go`

### SQL migrations
- `premier_goal/erp/migrations/001_create_tables.sql`

### RPC methods from api.proto
- `RegisterConnector`
- `AddConnector`
- `UpdateConnector`
- `RemoveConnector`
- `ToggleConnector`
- `SyncProducts`
- `SyncStock`
- `SyncPrices`
- `SyncCustomers`
- `SendOrder`
- `ProcessWebhook`
- `CreateInvoice`
- `ApproveInvoice`
- `SendInvoice`
- `VoidInvoice`
- `RecordInvoicePayment`
- `SyncInvoiceToERP`
- `CreateReturn`
- `ApproveReturn`
- `RejectReturn`
- `ProcessReturnStart`
- `CompleteReturn`
- `RestockReturnItems`
- `SyncReturnToERP`
- `CreateInventoryReservation`
- `ReleaseInventoryReservation`
- `FulfillInventoryReservation`
- `TransferInventoryReservation`
- `GetConnectorStatus`
- `GetSyncHistory`
- `ListConnectors`
- `UpdateInventoryReservation`

### Event/message constants (channel names + event/command keys)
- `ConnectorAggregateChannel`
- `OrderAggregateChannel`
- `InvoiceAggregateChannel`
- `SyncAggregateChannel`
- `WebhookAggregateChannel`
- `ConnectorRegisteredEvent`
- `ConnectorUpdatedEvent`
- `ConnectorDisabledEvent`
- `ConnectorEnabledEvent`
- `ConnectorRemovedEvent`
- `WebhookReceivedEvent`
- `WebhookProcessedEvent`
- `WebhookFailedEvent`
- `OrderSentToERPEvent`
- `OrderSyncedFromERPEvent`
- `OrderSyncFailedEvent`
- `InvoiceCreatedEvent`
- `InvoiceUpdatedEvent`
- `InvoiceApprovedEvent`
- `InvoiceVoidedEvent`
- `InvoiceSentEvent`
- `InvoicePaymentReceivedEvent`
- `ProductsSyncStartedEvent`
- `ProductsSyncCompletedEvent`
- `ProductSyncedEvent`
- `StockSyncStartedEvent`
- `StockSyncCompletedEvent`
- `StockUpdatedEvent`
- `PricesSyncStartedEvent`
- `PricesSyncCompletedEvent`
- `PriceUpdatedEvent`
- `CustomersSyncStartedEvent`
- `CustomersSyncCompletedEvent`
- `CustomerSyncedEvent`
- `InventoryReservedEvent`
- `InventoryReleasedEvent`
- `InventoryConfirmedEvent`
- `ReturnProcessedEvent`
- `ReturnFailedEvent`
- `SyncStatusUpdatedEvent`
- `SyncErrorEvent`
- `CommandChannel`
- `SyncEntityCommand`
- `ProcessERPEventCommand`
- `RetryFailedSyncCommand`
- `UpdateConnectorConfigCommand`
- (none found)

## Local Development Workflow (Service)
1. Run tests for this service:
   - `cd <workspace-root>/premier_goal && go test ./erp/...`
2. Start the service directly:
   - `cd <workspace-root>/premier_goal && go run ./erp/cmd/service`
3. Optional container run (if profile exists):
   - `cd <workspace-root>/premier_goal && docker compose --env-file ./docker/.env --profile erp up`

## Regenerate Proto / Codegen Workflow
1. Install toolchain (project root):
   - `cd <workspace-root>/premier_goal && make install-tools`
2. Regenerate this service:
   - `cd <workspace-root>/premier_goal/erp && go generate ./...`
3. If only proto files changed:
   - `cd <workspace-root>/premier_goal/erp && buf generate`
4. Re-run tests:
   - `cd <workspace-root>/premier_goal && go test ./erp/...`

## Add or Remove a Command (Detailed)
1. Update command request/response messages and RPC (if externally callable) in `premier_goal/erp/erppb/api.proto`.
2. Implement command object + handler in `internal/application/commands`.
3. Register handler in `internal/application/application.go` (interface fields + constructor wiring).
4. Map RPC request to command execution in `internal/grpc/server.go`.
5. Add transaction-wrapped counterpart in `internal/grpc/server_transaction.go` when write-path should run in a DB transaction.
6. Update domain aggregate behavior under `internal/domain` so command mutations emit correct domain events.
7. If this command is async/bus-driven, update channel/command constants in generated pb files and handler dispatch code under `internal/handlers`.
8. Validate repositories and migrations are aligned with new write/read needs.

## Add or Remove a Query (Detailed)
1. Add query request/response messages + RPC in `premier_goal/erp/erppb/api.proto`.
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
   - Use `premier_goal/erp/erppb/events.proto` for event payload contract updates.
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
   - `cd <workspace-root>/premier_goal && go test ./erp/...`
   - `cd <workspace-root>/premier_goal && go run ./erp/cmd/service`
5. For breaking schema updates, use staged additive migration sequence.

## Agent Definition of Done
1. Proto contracts and generated artifacts are synchronized.
2. gRPC server, app handlers, transaction wrapper, and domain/repository wiring are consistent.
3. Event producer/consumer mappings and channel constants are consistent.
4. SQL migrations are forward-only and repository SQL is aligned.
5. Service tests pass, or failing tests are explicitly documented.
