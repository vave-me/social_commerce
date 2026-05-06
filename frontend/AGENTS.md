# AGENTS Guide: frontend

## Business Purpose
Frontend web client workspace and UI build/runtime assets.

## Key Files In This Directory
- `premier_goal/frontend/.env`
- `premier_goal/frontend/.env.development`
- `premier_goal/frontend/.env.example`
- `premier_goal/frontend/.env.local`
- `premier_goal/frontend/.env.local.streaming`
- `premier_goal/frontend/.env.production`
- `premier_goal/frontend/.local`
- `premier_goal/frontend/CSS_ARCHITECTURE.md`
- `premier_goal/frontend/CSS_BEST_PRACTICES.md`
- `premier_goal/frontend/DESIGN_CONSISTENCY_FINAL_REPORT.md`
- `premier_goal/frontend/Dockerfile`
- `premier_goal/frontend/README.md`
- `premier_goal/frontend/REMAINING_DESIGN_UPDATES.md`
- `premier_goal/frontend/STREAMING_IMPLEMENTATION_STATUS.md`
- `premier_goal/frontend/STREAMING_INTEGRATION.md`
- `premier_goal/frontend/__mocks__/api/mockFeedData.js`
- `premier_goal/frontend/__mocks__/api/searchApi.jsx`
- `premier_goal/frontend/__tests__/__mocks__/authContext.js`
- `premier_goal/frontend/__tests__/__mocks__/authContextMock.jsx`
- `premier_goal/frontend/__tests__/__mocks__/fileMock.js`
- `premier_goal/frontend/__tests__/__mocks__/nats.ws.js`
- `premier_goal/frontend/__tests__/__mocks__/styleMock.js`
- `premier_goal/frontend/__tests__/api/axiosInstance.test.js`
- `premier_goal/frontend/__tests__/api/searchApi.test.jsx`
- `premier_goal/frontend/__tests__/api/userApi.test.js`
- `premier_goal/frontend/__tests__/app/client-layout.test.js`
- `premier_goal/frontend/__tests__/app/homepage.test.js`
- `premier_goal/frontend/__tests__/app/layouts.test.js`
- `premier_goal/frontend/__tests__/app/providers-real-intl.test.js`
- `premier_goal/frontend/__tests__/app/providers.test.js`
- `premier_goal/frontend/__tests__/auth/auth.utils.test.js`
- `premier_goal/frontend/__tests__/components/ErrorBoundary.test.js`
- `premier_goal/frontend/__tests__/components/Feed/Feed.test.jsx`
- `premier_goal/frontend/__tests__/components/Feed/FeedProvider.test.jsx`
- `premier_goal/frontend/__tests__/components/Feed/LeftsideIntegration.test.jsx`
- `premier_goal/frontend/__tests__/components/Header.test.js`
- `premier_goal/frontend/__tests__/components/navigation.test.jsx`
- `premier_goal/frontend/__tests__/config/next-config.test.js`
- `premier_goal/frontend/__tests__/context/AuthContext.test.jsx`
- `premier_goal/frontend/__tests__/context/CategoryContext.test.jsx`
- `premier_goal/frontend/__tests__/context/NATSContext.test.jsx`
- `premier_goal/frontend/__tests__/context/NavBarContext.test.jsx`
- `premier_goal/frontend/__tests__/features/CreateDealModal.test.jsx`
- `premier_goal/frontend/__tests__/features/CreatePostModal.test.jsx`
- `premier_goal/frontend/__tests__/features/CreateVehicleModal.test.jsx`
- `premier_goal/frontend/__tests__/feed/Feed.test.jsx`
- `premier_goal/frontend/__tests__/feed/FeedProvider.test.jsx`
- `premier_goal/frontend/__tests__/feed/LeftsideIntegration.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useActivityApi.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useAutoSave.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useBasketActions.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useBodyLock.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useCategoryContext.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useCategoryKeyboardNav.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useChatHistory.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useCommentsActions.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useConversation.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useEntityCache.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useFeedQuery.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useFocusTrap.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useFormValidation.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useHeaderScroll.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useInteractions.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useIsMobile.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useListItems.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useMedia.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useMediaQuery.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useMobileDetection.test.jsx`
- `premier_goal/frontend/__tests__/hooks/usePerformance.test.jsx`
- `premier_goal/frontend/__tests__/hooks/usePrefetchOnHover.test.jsx`
- `premier_goal/frontend/__tests__/hooks/useWishlist.test.jsx`
- `premier_goal/frontend/__tests__/i18n/comprehensive-i18n.test.js`
- `premier_goal/frontend/__tests__/i18n/live-routing.test.js`
- `premier_goal/frontend/__tests__/integration/add-dropdown-integration.test.js`
- `premier_goal/frontend/__tests__/integration/client-layout-real.test.js`
- `premier_goal/frontend/__tests__/integration/comprehensive-integration-summary.test.js`
- `premier_goal/frontend/__tests__/integration/fixed-navigation-url-capture.test.js`
- `premier_goal/frontend/__tests__/integration/header-navigation-integration.test.js`
- `premier_goal/frontend/__tests__/integration/header-real-navigation.test.js`
- `premier_goal/frontend/__tests__/integration/header-real.test.js`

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
