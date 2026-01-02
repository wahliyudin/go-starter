# Go Roadmap Starter

Production-grade Go REST API starter using Clean Architecture, Gin, GORM, Viper, JWT, Prometheus, and a DI wiring layer.

## Dev quickstart

1) `cp .env.example .env.dev`
2) `make dev-up`
3) API: `http://localhost:8080/api/v1`

## Prod quickstart

1) Update `.env.prod`
2) `make prod-up`
3) API: `http://localhost:8080/api/v1`

The production compose uses a one-shot `migrate` service that must complete before the API starts. To rerun migrations:

- `docker compose -f docker-compose.prod.yml run --rm migrate`

## Swagger

Generate/update docs:

- `make swag`

Swagger UI (when enabled): `http://localhost:8080/swagger/index.html`

## Metrics

Prometheus metrics are exposed at `/metrics` when `METRICS_ENABLED=true`.

## Health checks

- Liveness: `/api/v1/healthz`
- Readiness: `/api/v1/readyz`

## Testing

- `make test`
- `make test-race`

## Notes

- Config is loaded from `.env.<env>` and environment variables (Viper).
- JWT uses HS256 with configurable TTL.
- The dashboard endpoint demonstrates fan-out/fan-in with semaphore + retry + breaker.
