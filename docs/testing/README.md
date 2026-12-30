# Testing Playbooks

This index selects a verification recipe by the layer of the change. The TDD scope follows
[`docs/conventions/testing-policy.md`](../conventions/testing-policy.md).

The commands name `apps/` and `packages/`, which are planned. The first job of each app creates its scripts and fixes this
file when a name differs.

## Selection matrix

| Change | Must verify | Playbook or skill |
|---|---|---|
| Migration, query, transaction | Up and down, constraints, policy of a Company table, `sqlc diff`, plan of a hot query | `backend-database` |
| Service or repository | RED → GREEN → REFACTOR, every error, audit entry (T01, S02) | `backend-testing` |
| Operation | Status codes, `ErrorBody`, 401, 403, 404, 422, contract diff | [API integration](./api-integration.md) |
| API contract | The `openapi.json` diff shows only the intended change; both web apps pass their type check | `backend-verify` |
| Background job | `InsertTx`, idempotent handler, retry, permanent failure | `backend-jobs` |
| Status, balance, or money | Races (T07), idempotency (T08), Company isolation (T10), abuse cases (T11) | [API integration](./api-integration.md) |
| List or detail query | Same statement count for 1 and 20 rows (T09, D09) | [API integration](./api-integration.md) |
| Integrity over real HTTP | k6 tier 1 (T12). Ask first | [k6](./k6.md) |
| Speed | k6 tier 2, on a server only (T12). Ask first | [k6](./k6.md) |
| Server function, schema, query keys | Request and error mapping, no session, no permission, field errors, URL fallbacks | `frontend-testing` |
| Presentational UI | Visual check, responsive, focus, required states | [Browser and UI](./browser-ui.md) |
| Installed app, service worker | Cache content, no network, update, sign-out | [Browser and UI](./browser-ui.md) → PWA checks |
| User flow | UAT phase | [Browser and UI](./browser-ui.md) → UAT phase |
| CI pipeline | Planned | [CI](./ci.md) |

## Evidence minimum

Record the full command, the working directory, a fresh run or a cache hit, the fixtures and services, and the risks that
stay unverified. For UI, record the app, the route, the Account with its Company and permissions, the viewports, the
states, and a screenshot, or the reason why no browser was available.

## Command index

```bash
# host services, no Docker
pg_isready && redis-cli ping

# backend (repo root)
go -C apps/api test ./internal/modules/<feature>/...              # one module
go -C apps/api test -run '<TestName>' ./internal/modules/<feature>/...
go -C apps/api test -race ./...                                   # full suite (backend-verify)

# contract
bun turbo run openapi --filter=@hris/api
bun turbo run build --filter=@hris/api-client

# frontend: <app> is hr-web or employee-web
bun run --cwd apps/<app> test src/features/<feature>
bun run --cwd apps/<app> check

# k6 (not installed; ask before every run, T12)
k6 run tests/k6/correctness/<scenario>.ts -e K6_BASE_URL=http://127.0.0.1:3200
```

Run the commands that match the layer. Never delete a test or lower a gate to make a suite green (T05, FQ05).
