# AGENTS Guide: internal

## Business Purpose
Shared platform libraries and infrastructure primitives used by services.

## Key Files In This Directory
- `premier_goal/internal/ai/README_INTERFACES.md`
- `premier_goal/internal/ai/anthropic_client.go`
- `premier_goal/internal/ai/client_factory.go`
- `premier_goal/internal/ai/contstats.go`
- `premier_goal/internal/ai/deepseek_client.go`
- `premier_goal/internal/ai/interfaces.go`
- `premier_goal/internal/ai/openai_client.go`
- `premier_goal/internal/ai/reasoning_client.go`
- `premier_goal/internal/am/buf.gen.yaml`
- `premier_goal/internal/am/buf.yaml`
- `premier_goal/internal/am/command_messages.go`
- `premier_goal/internal/am/event_messages.go`
- `premier_goal/internal/am/fake_event_publisher.go`
- `premier_goal/internal/am/generate.go`
- `premier_goal/internal/am/message.go`
- `premier_goal/internal/am/message_types.pb.go`
- `premier_goal/internal/am/message_types.proto`
- `premier_goal/internal/am/middleware.go`
- `premier_goal/internal/am/mock_command_publisher.go`
- `premier_goal/internal/am/mock_event_publisher.go`
- `premier_goal/internal/am/mock_message_handler.go`
- `premier_goal/internal/am/mock_message_publisher.go`
- `premier_goal/internal/am/mock_message_subscriber.go`
- `premier_goal/internal/am/mock_reply_publisher.go`
- `premier_goal/internal/am/mock_websocket_publisher.go`
- `premier_goal/internal/am/reply_messages.go`
- `premier_goal/internal/am/subscriber_config.go`
- `premier_goal/internal/am/subscription.go`
- `premier_goal/internal/am/websocket_messages.go`
- `premier_goal/internal/amotel/extractor.go`
- `premier_goal/internal/amotel/injector.go`
- `premier_goal/internal/amotel/metadata_carrier.go`
- `premier_goal/internal/amotel/trace.go`
- `premier_goal/internal/amprom/received.go`
- `premier_goal/internal/amprom/sent.go`
- `premier_goal/internal/auth/auth.go`
- `premier_goal/internal/auth/sso/manager.go`
- `premier_goal/internal/auth/sso/oidc_provider.go`
- `premier_goal/internal/auth/sso/provider.go`
- `premier_goal/internal/config/activity_config.go`
- `premier_goal/internal/config/assistants_config.go`
- `premier_goal/internal/config/comments_config.go`
- `premier_goal/internal/config/config.go`
- `premier_goal/internal/config/geocoding_config.go`
- `premier_goal/internal/config/mailer_config.go`
- `premier_goal/internal/config/managers_config.go`
- `premier_goal/internal/config/media_config.go`
- `premier_goal/internal/config/merchant_config.go`
- `premier_goal/internal/config/messenger_config.go`
- `premier_goal/internal/config/metrics_config.go`
- `premier_goal/internal/config/payment_config.go`
- `premier_goal/internal/config/redis_config.go`
- `premier_goal/internal/config/scheduler_config.go`
- `premier_goal/internal/config/search_config.go`
- `premier_goal/internal/config/shipping_config.go`
- `premier_goal/internal/config/streaming_config.go`
- `premier_goal/internal/config/streams_config.go`
- `premier_goal/internal/config/users_config.go`
- `premier_goal/internal/config/vectors_config.go`
- `premier_goal/internal/config/webhook_config.go`
- `premier_goal/internal/ddd/aggregate.go`
- `premier_goal/internal/ddd/aggregate_build_options.go`
- `premier_goal/internal/ddd/command.go`
- `premier_goal/internal/ddd/entity.go`
- `premier_goal/internal/ddd/entity_build_options.go`
- `premier_goal/internal/ddd/event.go`
- `premier_goal/internal/ddd/event_dispatcher.go`
- `premier_goal/internal/ddd/generate.go`
- `premier_goal/internal/ddd/metadata.go`
- `premier_goal/internal/ddd/mock_aggregate.go`
- `premier_goal/internal/ddd/mock_command_handler.go`
- `premier_goal/internal/ddd/mock_entity.go`
- `premier_goal/internal/ddd/mock_event_handler.go`
- `premier_goal/internal/ddd/mock_event_publisher.go`
- `premier_goal/internal/ddd/mock_event_subscriber.go`
- `premier_goal/internal/ddd/mock_reply_handler.go`
- `premier_goal/internal/ddd/mock_websocket_handler.go`
- `premier_goal/internal/ddd/mock_websocket_publisher.go`
- `premier_goal/internal/ddd/mock_websocket_subscriber.go`
- `premier_goal/internal/ddd/reply.go`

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
