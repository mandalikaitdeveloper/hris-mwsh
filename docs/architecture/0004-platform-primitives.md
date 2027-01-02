# 0004 Platform primitives

Status: Accepted 2026-12-30. Built, except the parts without a first use.

## Context

Every module needs lists, idempotent writes, errors, and a way to trace one request through the web server
and the API. Without shared code, each module writes its own version, and the versions drift.

## Decision

`apps/api/internal/platform/` holds these parts. It knows no business module.

- **HTTP server.** `httpserver` owns the middleware, the route groups `/hr` and `/me`, the limits, and the shutdown.
- **Request id.** The API keeps an inbound `X-Request-Id` only when it matches `^[A-Za-z0-9-]{8,64}$`.
  Otherwise it makes a UUID. The id is in each log line and on every response.
- **Logs.** `log/slog`. One line per request with the route pattern, the status, and the time. JSON in
  production.
- **Health.** `/health` is liveness. `/health/ready` checks PostgreSQL and Redis with a 2 s timeout each and
  returns 503 without driver text.
- **Security headers.** `nosniff`, `Cache-Control: no-store` unless the handler sets one, a closed CSP, and
  `no-referrer`. HSTS belongs to the TLS proxy.
- **Errors.** One body for every error: `ErrorBody { code, message, details, request_id }`. The platform
  replaces Huma's default error body with it.
- **Lists.** Keyset pagination over `(sort column, id)` with an opaque cursor and
  `CursorPage { items, next_cursor }`. Default 20 rows, maximum 100. A list read runs in one
  `REPEATABLE READ, READ ONLY` transaction with a `statement_timeout` of 5 s. A timeout answers 504 `timeout`.
- **Idempotency (S11).** The claim, the effect, and the stored response share one transaction. A key is bound
  to the actor, the operation name, and the body. Rows live 24 hours.
- **Money.** Whole rupiah in `int64` with checked arithmetic. The type arrives with the first feature that
  needs it.

## Consequences

- Every sort column is `NOT NULL` and has a `(column, id)` index.
- A keyset list has no total count and no page jump. A `paged` list of `hr-web` has both: [ADR 0028](0028-numbered-lists-and-reports.md).

## Revisit when

- A screen needs a total count or page jumps.
- The product needs more than one currency.
