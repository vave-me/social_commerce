# AGENTS Guide: k8s

## Business Purpose
Kubernetes manifests and deployment configurations.

## Key Files In This Directory
- `premier_goal/k8s/00-namespaces.yaml`
- `premier_goal/k8s/02-database/node-port.yaml`
- `premier_goal/k8s/02-database/postgres.yaml`
- `premier_goal/k8s/03-messaging/.allowTrafic`
- `premier_goal/k8s/03-messaging/middleware-ws.yaml`
- `premier_goal/k8s/03-messaging/nats-ws-certificate.yaml`
- `premier_goal/k8s/03-messaging/nats-ws-ingress.yaml`
- `premier_goal/k8s/03-messaging/nats.yaml`
- `premier_goal/k8s/03-messaging/node-port.yaml`
- `premier_goal/k8s/04-redis/redis.yaml`
- `premier_goal/k8s/05-minio/minio-api.yaml`
- `premier_goal/k8s/05-minio/minio.yaml`
- `premier_goal/k8s/06-common/config-common.yaml`
- `premier_goal/k8s/06-common/job-db-init.yaml`
- `premier_goal/k8s/06-common/secret-common.yaml`
- `premier_goal/k8s/07-reverse-proxy/nginx-deployment.yaml`
- `premier_goal/k8s/07-reverse-proxy/nginx-proxy.yaml`
- `premier_goal/k8s/07-reverse-proxy/reverse-proxy-configmap.yaml`
- `premier_goal/k8s/07-reverse-proxy/reverse-proxy_service.yaml`
- `premier_goal/k8s/08-middleware/middleware-cors.yaml`
- `premier_goal/k8s/08-middleware/middleware-observability.yaml`
- `premier_goal/k8s/08-middleware/observability-auth.yaml`
- `premier_goal/k8s/09-services/activity.yaml`
- `premier_goal/k8s/09-services/assistants.yaml`
- `premier_goal/k8s/09-services/baskets.yaml`
- `premier_goal/k8s/09-services/categories.yaml`
- `premier_goal/k8s/09-services/comments.yaml`
- `premier_goal/k8s/09-services/cosec.yaml`
- `premier_goal/k8s/09-services/erp.yaml`
- `premier_goal/k8s/09-services/following.yaml`
- `premier_goal/k8s/09-services/geocoding.yaml`
- `premier_goal/k8s/09-services/mailer.yaml`
- `premier_goal/k8s/09-services/managers.yaml`
- `premier_goal/k8s/09-services/media.yaml`
- `premier_goal/k8s/09-services/merchant.yaml`
- `premier_goal/k8s/09-services/messages.yaml`
- `premier_goal/k8s/09-services/metrics.yaml`
- `premier_goal/k8s/09-services/newsletters.yaml`
- `premier_goal/k8s/09-services/notifications.yaml`
- `premier_goal/k8s/09-services/offers.yaml`
- `premier_goal/k8s/09-services/ordering.yaml`
- `premier_goal/k8s/09-services/payments.yaml`
- `premier_goal/k8s/09-services/posts.yaml`
- `premier_goal/k8s/09-services/products.yaml`
- `premier_goal/k8s/09-services/reviews.yaml`
- `premier_goal/k8s/09-services/scheduler.yaml`
- `premier_goal/k8s/09-services/search.yaml`
- `premier_goal/k8s/09-services/services.yaml`
- `premier_goal/k8s/09-services/shipping.yaml`
- `premier_goal/k8s/09-services/support.yaml`
- `premier_goal/k8s/09-services/users.yaml`
- `premier_goal/k8s/09-services/vectors.yaml`
- `premier_goal/k8s/09-services/wishlists.yaml`
- `premier_goal/k8s/10-frontend/frontend.yaml`
- `premier_goal/k8s/11-jenkins/jenkins.yaml`
- `premier_goal/k8s/11-jenkins/secret.yaml`
- `premier_goal/k8s/12-nominatim/nominatim.yaml`
- `premier_goal/k8s/13-registry/k8s-registry-config.yaml`
- `premier_goal/k8s/14-vectors/qdrant.yaml`
- `premier_goal/k8s/15-jaeger/jaeger.yaml`
- `premier_goal/k8s/16-grafana/apply-fixes.sh`
- `premier_goal/k8s/16-grafana/create-dashboard-configmaps.sh`
- `premier_goal/k8s/16-grafana/create-dashboards-configmap.sh`
- `premier_goal/k8s/16-grafana/deploy-production.sh`
- `premier_goal/k8s/16-grafana/grafana.yaml`
- `premier_goal/k8s/17-otel/otel-collector-updated.yaml`
- `premier_goal/k8s/17-otel/otel-collector.yaml`
- `premier_goal/k8s/18-prometheus/prometheus-scrape-config.yaml`
- `premier_goal/k8s/18-prometheus/prometheus-updated-config.yaml`
- `premier_goal/k8s/18-prometheus/prometheus.yaml`
- `premier_goal/k8s/assistants-grpc-web-solution.yaml`
- `premier_goal/k8s/deployment-guide.md`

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
