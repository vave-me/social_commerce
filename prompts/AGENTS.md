# AGENTS Guide: prompts

## Business Purpose
Prompt templates and prompt management resources.

## Key Files In This Directory
- `premier_goal/prompts/README.md`
- `premier_goal/prompts/assistant_types/energy_advisor.md`
- `premier_goal/prompts/assistant_types/energy_advisor_en.md`
- `premier_goal/prompts/docs/issues_fixed.md`
- `premier_goal/prompts/docs/migration_guide.md`
- `premier_goal/prompts/system/llm_iteration_awareness.md`
- `premier_goal/prompts/system/marketplace_ai.md`
- `premier_goal/prompts/system/natural_marketplace_ai.md`
- `premier_goal/prompts/system/schema_aware_fixed.md`
- `premier_goal/prompts/system/store_consciousness.md`
- `premier_goal/prompts/templates/energy_calculations.md`
- `premier_goal/prompts/templates/energy_installation_guide.md`
- `premier_goal/prompts/templates/help_generation.md`
- `premier_goal/prompts/templates/tool_execution.md`
- `premier_goal/prompts/tools/energy_advisor_tools.md`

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
