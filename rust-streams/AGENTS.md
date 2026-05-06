# AGENTS Guide: rust-streams

## Business Purpose
Rust stream-processing workspace for asynchronous/event workloads.

## Key Files In This Directory
- `premier_goal/rust-streams/.cargo/config.toml`
- `premier_goal/rust-streams/Cargo.toml`
- `premier_goal/rust-streams/README.md`
- `premier_goal/rust-streams/RUN_GUIDE.md`
- `premier_goal/rust-streams/buf.gen.yaml`
- `premier_goal/rust-streams/buf.yaml`
- `premier_goal/rust-streams/build.rs`
- `premier_goal/rust-streams/examples/grpc_client.rs`
- `premier_goal/rust-streams/examples/test_streaming.sh`
- `premier_goal/rust-streams/generate.sh`
- `premier_goal/rust-streams/internal/rest/api.annotations.yaml`
- `premier_goal/rust-streams/internal/rest/api.openapi.yaml`
- `premier_goal/rust-streams/migrations/001_initial_schema.sql`
- `premier_goal/rust-streams/nginx.conf`
- `premier_goal/rust-streams/proto/api.proto`
- `premier_goal/rust-streams/proto/common.proto`
- `premier_goal/rust-streams/proto/events.proto`
- `premier_goal/rust-streams/proto/streams.proto`
- `premier_goal/rust-streams/quickstart.sh`
- `premier_goal/rust-streams/src/adapters/cdn_adapter.rs`
- `premier_goal/rust-streams/src/adapters/drm_adapter.rs`
- `premier_goal/rust-streams/src/adapters/mod.rs`
- `premier_goal/rust-streams/src/adapters/streaming_server.rs`
- `premier_goal/rust-streams/src/application/commands.rs`
- `premier_goal/rust-streams/src/application/mod.rs`
- `premier_goal/rust-streams/src/application/queries.rs`
- `premier_goal/rust-streams/src/application/services.rs`
- `premier_goal/rust-streams/src/constants/mod.rs`
- `premier_goal/rust-streams/src/domain/aggregate.rs`
- `premier_goal/rust-streams/src/domain/errors.rs`
- `premier_goal/rust-streams/src/domain/events.rs`
- `premier_goal/rust-streams/src/domain/live_stream.rs`
- `premier_goal/rust-streams/src/domain/mod.rs`
- `premier_goal/rust-streams/src/domain/stream.rs`
- `premier_goal/rust-streams/src/domain/validation.rs`
- `premier_goal/rust-streams/src/domain/value_objects.rs`
- `premier_goal/rust-streams/src/handlers/event_handlers.rs`
- `premier_goal/rust-streams/src/handlers/integration_events.rs`
- `premier_goal/rust-streams/src/handlers/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/cache/cache_manager.rs`
- `premier_goal/rust-streams/src/infrastructure/cache/memory_cache.rs`
- `premier_goal/rust-streams/src/infrastructure/cache/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/cache/redis_cache.rs`
- `premier_goal/rust-streams/src/infrastructure/config.rs`
- `premier_goal/rust-streams/src/infrastructure/event_store.rs`
- `premier_goal/rust-streams/src/infrastructure/grpc/converters.rs`
- `premier_goal/rust-streams/src/infrastructure/grpc/interceptors.rs`
- `premier_goal/rust-streams/src/infrastructure/grpc/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/grpc/server.rs`
- `premier_goal/rust-streams/src/infrastructure/middleware/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/middleware/rate_limiter.rs`
- `premier_goal/rust-streams/src/infrastructure/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/monitoring/health.rs`
- `premier_goal/rust-streams/src/infrastructure/monitoring/metrics.rs`
- `premier_goal/rust-streams/src/infrastructure/monitoring/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/monitoring/tracing_setup.rs`
- `premier_goal/rust-streams/src/infrastructure/nats/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/postgres/connection.rs`
- `premier_goal/rust-streams/src/infrastructure/postgres/event_repository.rs`
- `premier_goal/rust-streams/src/infrastructure/postgres/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/postgres/repositories.rs`
- `premier_goal/rust-streams/src/infrastructure/resilience/bulkhead.rs`
- `premier_goal/rust-streams/src/infrastructure/resilience/circuit_breaker.rs`
- `premier_goal/rust-streams/src/infrastructure/resilience/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/resilience/rate_limiter.rs`
- `premier_goal/rust-streams/src/infrastructure/resilience/retry.rs`
- `premier_goal/rust-streams/src/infrastructure/shutdown.rs`
- `premier_goal/rust-streams/src/infrastructure/streaming/manifest.rs`
- `premier_goal/rust-streams/src/infrastructure/streaming/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/streaming/quality_manager.rs`
- `premier_goal/rust-streams/src/infrastructure/streaming/segment_manager.rs`
- `premier_goal/rust-streams/src/infrastructure/streaming/server.rs`
- `premier_goal/rust-streams/src/infrastructure/streaming/transcoder.rs`
- `premier_goal/rust-streams/src/infrastructure/streaming/viewer_tracker.rs`
- `premier_goal/rust-streams/src/infrastructure/webhooks/mod.rs`
- `premier_goal/rust-streams/src/infrastructure/webhooks/webhook_events.rs`
- `premier_goal/rust-streams/src/infrastructure/webhooks/webhook_manager.rs`
- `premier_goal/rust-streams/src/infrastructure/webhooks/webhook_sender.rs`
- `premier_goal/rust-streams/src/lib.rs`
- `premier_goal/rust-streams/src/main.rs`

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
