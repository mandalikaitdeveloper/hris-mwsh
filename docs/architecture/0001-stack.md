# 0001 Stack and repo shape

Status: Accepted 2026-12-30. The API is built, the web apps are not.

## Context

HRIS needs one typed contract between a backend and several client apps. The owner chose Go and TanStack Start.

## Decision

- One Turborepo monorepo. Bun runs the JavaScript side. The Go toolchain builds the backend.
- `apps/api`: Go, `net/http` with Huma v2. A modular monolith organized by feature.
- `apps/hr-web` and `apps/employee-web`: TanStack Start with React 19 (ADR 0005). Each is a BFF (backend for
  frontend): only its server code calls the API, and the browser never holds a token.
- The contract flows one way: Go DTO → `apps/api/openapi.json` → `packages/api-client` → the web apps.
- PostgreSQL is the only system of record. `pgx` is the driver, `sqlc` generates typed query code, and
  `goose` owns the migrations.
- `sqlc` and `goose` are pinned as tools in `apps/api/go.mod` and run with `go tool`.

## Consequences

- A contract change regenerates `openapi.json` and must pass the frontend type check.
- `openapi-typescript` needs the TypeScript 5 or 6 API. Only `packages/api-client` carries that version.
- No ORM. SQL stays visible in a review. A list with a dynamic sort uses `pgx` directly (D05).

## Revisit when

- Huma stops receiving releases, or a needed OpenAPI feature is missing.
- The build is slow enough to split a module into its own Go module.
