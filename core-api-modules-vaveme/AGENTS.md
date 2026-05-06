# AGENTS Guide: core-api-modules-vaveme

## Business Purpose
Shared core API modules reused across services.

## Key Files In This Directory
- `premier_goal/core-api-modules-vaveme/.gitignore`
- `premier_goal/core-api-modules-vaveme/MIGRATION.md`
- `premier_goal/core-api-modules-vaveme/README.md`
- `premier_goal/core-api-modules-vaveme/__tests__/auth.service.test.ts`
- `premier_goal/core-api-modules-vaveme/examples/migration-example.js`
- `premier_goal/core-api-modules-vaveme/examples/quick-start.ts`
- `premier_goal/core-api-modules-vaveme/jest.config.js`
- `premier_goal/core-api-modules-vaveme/package.json`
- `premier_goal/core-api-modules-vaveme/rollup.config.mjs`
- `premier_goal/core-api-modules-vaveme/src/clients/base-client.ts`
- `premier_goal/core-api-modules-vaveme/src/core/axios-client.ts`
- `premier_goal/core-api-modules-vaveme/src/core/config.ts`
- `premier_goal/core-api-modules-vaveme/src/core/error-handler.ts`
- `premier_goal/core-api-modules-vaveme/src/core/token-manager.ts`
- `premier_goal/core-api-modules-vaveme/src/index.ts`
- `premier_goal/core-api-modules-vaveme/src/services/auth/auth.service.ts`
- `premier_goal/core-api-modules-vaveme/src/services/search/search.service.ts`
- `premier_goal/core-api-modules-vaveme/src/services/user/user.service.ts`
- `premier_goal/core-api-modules-vaveme/src/utils/encoders.ts`
- `premier_goal/core-api-modules-vaveme/src/utils/mappers.ts`
- `premier_goal/core-api-modules-vaveme/src/utils/validators.ts`
- `premier_goal/core-api-modules-vaveme/tsconfig.json`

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
