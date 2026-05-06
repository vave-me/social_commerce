# AGENTS Guide: premier_goal

## Business Purpose
Top-level project root for premier_goal. This repository follows modular service boundaries (CQRS/event-driven in many services) with shared infra and deployment/tooling directories.

## First Read
### Top-level service/support directories
- `premier_goal/activity`
- `premier_goal/assistants`
- `premier_goal/baskets`
- `premier_goal/categories`
- `premier_goal/comments`
- `premier_goal/core-api-modules-vaveme`
- `premier_goal/cosec`
- `premier_goal/docker`
- `premier_goal/erp`
- `premier_goal/following`
- `premier_goal/frontend`
- `premier_goal/geocoding`
- `premier_goal/internal`
- `premier_goal/k8s`
- `premier_goal/mailer`
- `premier_goal/managers`
- `premier_goal/media`
- `premier_goal/merchant`
- `premier_goal/messages`
- `premier_goal/metrics`
- `premier_goal/migrations`
- `premier_goal/newsletters`
- `premier_goal/notifications`
- `premier_goal/offers`
- `premier_goal/ordering`
- `premier_goal/payments`
- `premier_goal/pim`
- `premier_goal/postgres`
- `premier_goal/posts`
- `premier_goal/products`
- `premier_goal/prompts`
- `premier_goal/react-nats-messaging`
- `premier_goal/reviews`
- `premier_goal/rust-streams`
- `premier_goal/sap`
- `premier_goal/scheduler`
- `premier_goal/search`
- `premier_goal/services`
- `premier_goal/shipping`
- `premier_goal/streams`
- `premier_goal/support`
- `premier_goal/testing`
- `premier_goal/tickets`
- `premier_goal/users`
- `premier_goal/vectors`
- `premier_goal/wishlists`

### Top-level root files
- `premier_goal/.gitignore`
- `premier_goal/CLAUDE.md`
- `premier_goal/DEMO_IMMEDIATE_ACTIONS.md`
- `premier_goal/DEMO_PRODUCTION_READINESS_REPORT.md`
- `premier_goal/Jenkinsfile`
- `premier_goal/Makefile`
- `premier_goal/docker-compose.yaml`
- `premier_goal/go.mod`
- `premier_goal/go.sum`

## Project Workflow For Agents
1. Start in service directory that owns the requested business behavior (for example: `users`, `products`, `ordering`, `payments`, `search`).
2. Read that directory's local `AGENTS.md` before modifying code.
3. Keep transport contracts, application layer, handlers, and SQL/repository changes synchronized.
4. Prefer forward-only migrations and additive schema evolution.

## Proto / Command / Query / Event Workflow
- Service-local implementation lives under `premier_goal/<service>`.
- For command/query/event work, apply the per-service workflow documented in each service `AGENTS.md`.
- Regeneration baseline:
  - `cd <workspace-root>/premier_goal && go generate ./...`

## SQL / Schema Safety
- Never rewrite historical migrations already applied to environments.
- Add new migrations for every schema/data evolution step.
