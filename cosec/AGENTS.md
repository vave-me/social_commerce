# AGENTS Guide: cosec

## Business Purpose
Security/coordination support module/assets.

## Key Files In This Directory
- `premier_goal/cosec/cmd/service/main.go`
- `premier_goal/cosec/internal/constants/constants.go`
- `premier_goal/cosec/internal/handlers/integration_events.go`
- `premier_goal/cosec/internal/handlers/integration_events_transaction.go`
- `premier_goal/cosec/internal/handlers/replies.go`
- `premier_goal/cosec/internal/handlers/replies_transaction.go`
- `premier_goal/cosec/internal/models/data.go`
- `premier_goal/cosec/internal/saga.go`
- `premier_goal/cosec/migrations/001_create_tables.sql`
- `premier_goal/cosec/migrations/migrations.go`
- `premier_goal/cosec/module.go`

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
