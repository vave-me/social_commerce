# AGENTS Guide: testing

## Business Purpose
Integration/e2e test harness and testing utilities.

## Key Files In This Directory
- `premier_goal/testing/e2e/baskets_feature_test.go`
- `premier_goal/testing/e2e/customers_feature_test.go`
- `premier_goal/testing/e2e/e2e_test.go`
- `premier_goal/testing/e2e/features/baskets/add_item.feature`
- `premier_goal/testing/e2e/features/baskets/checkout_basket.feature`
- `premier_goal/testing/e2e/features/baskets/start_basket.feature`
- `premier_goal/testing/e2e/features/kiosk/shopping.feature`
- `premier_goal/testing/e2e/features/orders/processing.feature`
- `premier_goal/testing/e2e/features/users/create_user.feature`
- `premier_goal/testing/e2e/suite.go`
- `premier_goal/testing/e2e/users_context.go`
- `premier_goal/testing/e2e/users_feature_test.go`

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
