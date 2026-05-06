# AGENTS Guide: docker

## Business Purpose
Container build/runtime assets and docker compose wiring.

## Key Files In This Directory
- `premier_goal/docker/.env`
- `premier_goal/docker/.env.local`
- `premier_goal/docker/Dockerfile`
- `premier_goal/docker/Dockerfile.Geo`
- `premier_goal/docker/Dockerfile.frontend`
- `premier_goal/docker/Dockerfile.mailer`
- `premier_goal/docker/Dockerfile.microservices`
- `premier_goal/docker/Dockerfile.nginx`
- `premier_goal/docker/Dockerfile.rust`
- `premier_goal/docker/Dockerfile.streams`
- `premier_goal/docker/database/001_create_service_dbs.sh`
- `premier_goal/docker/grafana/BUSINESS_DASHBOARDS_SUMMARY.md`
- `premier_goal/docker/grafana/PROFESSIONAL_DASHBOARDS_SUMMARY.md`
- `premier_goal/docker/grafana/grafana.ini`
- `premier_goal/docker/grafana/provisioning/dashboards/business-kpi-dashboard.json`
- `premier_goal/docker/grafana/provisioning/dashboards/default.yaml`
- `premier_goal/docker/grafana/provisioning/dashboards/executive-analytics.json`
- `premier_goal/docker/grafana/provisioning/dashboards/middleman.json`
- `premier_goal/docker/grafana/provisioning/dashboards/opentelemetry-collector.json`
- `premier_goal/docker/grafana/provisioning/dashboards/red-metrics.json`
- `premier_goal/docker/grafana/provisioning/dashboards/sla-compliance.json`
- `premier_goal/docker/grafana/provisioning/dashboards/sla-slo-monitoring.json`
- `premier_goal/docker/grafana/provisioning/dashboards/spanmetrics.json`
- `premier_goal/docker/grafana/provisioning/dashboards/technical-operations.json`
- `premier_goal/docker/grafana/provisioning/datasources/default.yaml`
- `premier_goal/docker/grafana/provisioning/datasources/jaeger.yaml`
- `premier_goal/docker/jenkins/Dockerfile`
- `premier_goal/docker/jenkins/casc_configs/jenkins.yaml`
- `premier_goal/docker/jenkins/plugins.txt`
- `premier_goal/docker/nats-allow-policy.yaml`
- `premier_goal/docker/nats-ws-middleware.yaml`
- `premier_goal/docker/nats/server.conf`
- `premier_goal/docker/nginx.conf`
- `premier_goal/docker/nginx_local.conf`
- `premier_goal/docker/nominatim/germany-latest.osm.pbf`
- `premier_goal/docker/otel/check_resources.sh`
- `premier_goal/docker/otel/otel-config.yml`
- `premier_goal/docker/otel/otel-config_back.yml`
- `premier_goal/docker/otel/test-trace.sh`
- `premier_goal/docker/otel/update-k8s-otel.sh`
- `premier_goal/docker/postgres/postgres-custom.conf`
- `premier_goal/docker/prometheus/prometheus-config.yml`
- `premier_goal/docker/redis/redis.conf`
- `premier_goal/docker/templates/account_locked.html`
- `premier_goal/docker/templates/account_locked.txt`
- `premier_goal/docker/templates/confirm_registration.html`
- `premier_goal/docker/templates/confirm_registration.txt`
- `premier_goal/docker/templates/de/account_locked.html`
- `premier_goal/docker/templates/de/account_locked.txt`
- `premier_goal/docker/templates/de/confirm_registration.html`
- `premier_goal/docker/templates/de/confirm_registration.txt`
- `premier_goal/docker/templates/de/forgot_password.html`
- `premier_goal/docker/templates/de/forgot_password.txt`
- `premier_goal/docker/templates/de/new_comment.html`
- `premier_goal/docker/templates/de/new_comment.txt`
- `premier_goal/docker/templates/de/new_message.html`
- `premier_goal/docker/templates/de/new_message.txt`
- `premier_goal/docker/templates/de/newsletter.html`
- `premier_goal/docker/templates/de/newsletter.txt`
- `premier_goal/docker/templates/de/welcome_verified.html`
- `premier_goal/docker/templates/de/welcome_verified.txt`
- `premier_goal/docker/templates/en/account_locked.html`
- `premier_goal/docker/templates/en/account_locked.txt`
- `premier_goal/docker/templates/en/confirm_registration.html`
- `premier_goal/docker/templates/en/confirm_registration.txt`
- `premier_goal/docker/templates/en/forgot_password.html`
- `premier_goal/docker/templates/en/forgot_password.txt`
- `premier_goal/docker/templates/en/new_comment.html`
- `premier_goal/docker/templates/en/new_comment.txt`
- `premier_goal/docker/templates/en/new_message.html`
- `premier_goal/docker/templates/en/new_message.txt`
- `premier_goal/docker/templates/en/newsletter.html`
- `premier_goal/docker/templates/en/newsletter.txt`
- `premier_goal/docker/templates/en/welcome_verified.html`
- `premier_goal/docker/templates/en/welcome_verified.txt`
- `premier_goal/docker/templates/forgot_password.html`
- `premier_goal/docker/templates/forgot_password.txt`
- `premier_goal/docker/templates/new_comment.html`
- `premier_goal/docker/templates/new_comment.txt`
- `premier_goal/docker/templates/new_message.html`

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
