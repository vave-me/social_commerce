# AGENTS Guide: react-nats-messaging

## Business Purpose
React + NATS messaging integration workspace.

## Key Files In This Directory
- `premier_goal/react-nats-messaging/.eslintrc.js`
- `premier_goal/react-nats-messaging/.gitignore`
- `premier_goal/react-nats-messaging/README.md`
- `premier_goal/react-nats-messaging/examples/chat-app/ChatExample.tsx`
- `premier_goal/react-nats-messaging/examples/comments-system/CommentsExample.tsx`
- `premier_goal/react-nats-messaging/examples/complete-integration/App.tsx`
- `premier_goal/react-nats-messaging/jest.config.js`
- `premier_goal/react-nats-messaging/package-lock.json`
- `premier_goal/react-nats-messaging/package.json`
- `premier_goal/react-nats-messaging/rollup.config.mjs`
- `premier_goal/react-nats-messaging/src/api/comments.ts`
- `premier_goal/react-nats-messaging/src/api/messaging.ts`
- `premier_goal/react-nats-messaging/src/api/support.ts`
- `premier_goal/react-nats-messaging/src/components/ConnectionIndicator.tsx`
- `premier_goal/react-nats-messaging/src/components/MessageDebugger.tsx`
- `premier_goal/react-nats-messaging/src/core/MessageEncoder.ts`
- `premier_goal/react-nats-messaging/src/core/NatsConnection.ts`
- `premier_goal/react-nats-messaging/src/core/NatsProvider.tsx`
- `premier_goal/react-nats-messaging/src/core/types.ts`
- `premier_goal/react-nats-messaging/src/generated_proto/comments_api_pb.d.ts`
- `premier_goal/react-nats-messaging/src/generated_proto/comments_api_pb.js`
- `premier_goal/react-nats-messaging/src/generated_proto/message_api_pb.d.ts`
- `premier_goal/react-nats-messaging/src/generated_proto/message_api_pb.js`
- `premier_goal/react-nats-messaging/src/generated_proto/message_types_pb.d.ts`
- `premier_goal/react-nats-messaging/src/generated_proto/message_types_pb.js`
- `premier_goal/react-nats-messaging/src/generated_proto/messages_api_events_pb.d.ts`
- `premier_goal/react-nats-messaging/src/generated_proto/messages_api_events_pb.js`
- `premier_goal/react-nats-messaging/src/generated_proto/messages_service_api_pb.d.ts`
- `premier_goal/react-nats-messaging/src/generated_proto/messages_service_api_pb.js`
- `premier_goal/react-nats-messaging/src/hooks/__tests__/useNats.test.tsx`
- `premier_goal/react-nats-messaging/src/hooks/useChatHistory.ts`
- `premier_goal/react-nats-messaging/src/hooks/useCommentsActions.ts`
- `premier_goal/react-nats-messaging/src/hooks/useConnectionStatus.ts`
- `premier_goal/react-nats-messaging/src/hooks/useMessageHandler.ts`
- `premier_goal/react-nats-messaging/src/hooks/useNats.ts`
- `premier_goal/react-nats-messaging/src/hooks/usePublish.ts`
- `premier_goal/react-nats-messaging/src/hooks/useSubscription.ts`
- `premier_goal/react-nats-messaging/src/index.ts`
- `premier_goal/react-nats-messaging/src/proto/comments_api.proto`
- `premier_goal/react-nats-messaging/src/proto/message_api.proto`
- `premier_goal/react-nats-messaging/src/proto/message_types.proto`
- `premier_goal/react-nats-messaging/src/proto/messages_api_events.proto`
- `premier_goal/react-nats-messaging/src/proto/messages_service_api.proto`
- `premier_goal/react-nats-messaging/src/proto/types.ts`
- `premier_goal/react-nats-messaging/src/setupTests.ts`
- `premier_goal/react-nats-messaging/src/utils/deduplication.ts`
- `premier_goal/react-nats-messaging/src/utils/retry.ts`
- `premier_goal/react-nats-messaging/tsconfig.json`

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
