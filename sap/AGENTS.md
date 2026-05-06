# AGENTS Guide: sap

## Business Purpose
SAP integration module/assets and related adapters.

## Key Files In This Directory
- `premier_goal/sap/SAP_CONNECTOR_DOCUMENTATION.md`
- `premier_goal/sap/SAP_CONNECTOR_IMPLEMENTATION_PLAN.md`
- `premier_goal/sap/TO_DO_IMPORTANT.MD`
- `premier_goal/sap/buf.gen.yaml`
- `premier_goal/sap/buf.yaml`
- `premier_goal/sap/cmd/service/main.go`
- `premier_goal/sap/generate.txt`
- `premier_goal/sap/internal/application/application.go`
- `premier_goal/sap/internal/application/application_impl.go`
- `premier_goal/sap/internal/application/commands/process_webhook.go`
- `premier_goal/sap/internal/application/commands/sync_from_sap.go`
- `premier_goal/sap/internal/application/mock_app.go`
- `premier_goal/sap/internal/application/mock_commands.go`
- `premier_goal/sap/internal/application/mock_queries.go`
- `premier_goal/sap/internal/constants/constants.go`
- `premier_goal/sap/internal/domain/sync_repository.go`
- `premier_goal/sap/internal/domain/sync_status.go`
- `premier_goal/sap/internal/grpc/server.go`
- `premier_goal/sap/internal/grpc/server_transaction.go`
- `premier_goal/sap/internal/handlers/catalog.go`
- `premier_goal/sap/internal/handlers/catalog_variants.go`
- `premier_goal/sap/internal/handlers/commands.go`
- `premier_goal/sap/internal/handlers/commands_transaction.go`
- `premier_goal/sap/internal/handlers/domain_events.go`
- `premier_goal/sap/internal/handlers/domain_events_contract_test.go`
- `premier_goal/sap/internal/handlers/domain_events_transaction.go`
- `premier_goal/sap/internal/postgres/catalog_repository.go`
- `premier_goal/sap/internal/postgres/catalog_variant_repository.go`
- `premier_goal/sap/internal/rest/api.annotations.yaml`
- `premier_goal/sap/internal/rest/api.openapi.yaml`
- `premier_goal/sap/internal/rest/api.swagger.json`
- `premier_goal/sap/internal/rest/gateway.go`
- `premier_goal/sap/internal/rest/index.html`
- `premier_goal/sap/internal/rest/swagger.go`
- `premier_goal/sap/internal/rest/webhook.go`
- `premier_goal/sap/internal/sap/client.go`
- `premier_goal/sap/internal/sap/enhanced_client.go`
- `premier_goal/sap/internal/sap/events.go`
- `premier_goal/sap/internal/sap/hana_client.go`
- `premier_goal/sap/internal/sap/idoc_parser.go`
- `premier_goal/sap/internal/sap/security_client.go`
- `premier_goal/sap/internal/sap/transformer/transformer.go`
- `premier_goal/sap/migrations/001_create_tables.sql`
- `premier_goal/sap/migrations/migrations.go`
- `premier_goal/sap/module.go`
- `premier_goal/sap/sappb/api.pb.go`
- `premier_goal/sap/sappb/api.pb.gw.go`
- `premier_goal/sap/sappb/api.proto`
- `premier_goal/sap/sappb/api_grpc.pb.go`
- `premier_goal/sap/sappb/asyncapi.go`
- `premier_goal/sap/sappb/asyncapi.yaml`
- `premier_goal/sap/sappb/common.pb.go`
- `premier_goal/sap/sappb/common.proto`
- `premier_goal/sap/sappb/css/asyncapi.min.css`
- `premier_goal/sap/sappb/css/global.min.css`
- `premier_goal/sap/sappb/events.go`
- `premier_goal/sap/sappb/events.pb.go`
- `premier_goal/sap/sappb/events.proto`
- `premier_goal/sap/sappb/index.html`
- `premier_goal/sap/sappb/js/asyncapi-ui.min.js`
- `premier_goal/sap/sappb/mock_products_service_client.go`
- `premier_goal/sap/sappb/mock_products_service_server.go`
- `premier_goal/sap/sappb/mock_unsafe_products_service_server.go`

## How To Work In This Directory
1. Keep changes aligned with the owning service/business module contracts.
2. Do not edit generated/build/vendor artifacts directly.
3. Validate with targeted build/test/deploy commands relevant to affected modules.

## Relationship To Commands / Queries / Proto / Events
- This directory is support/infrastructure/integration-oriented unless it contains a dedicated service module pattern.
- For adding/removing commands, queries, RPCs, domain events, and SQL read models, edit the owning service directory (for example `premier_goal/users`, `premier_goal/products`, `premier_goal/ordering`, `premier_goal/payments`, `premier_goal/search`).
- Regeneration baseline when shared contracts change:
  - `cd <workspace-root>/premier_goal && go generate ./...`

## SQL / Data Safety
- Prefer additive, forward-only schema/data changes.
- Never rewrite historical migrations or previously applied seed files.
