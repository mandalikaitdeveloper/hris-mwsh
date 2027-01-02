---
name: backend-testing
description: 'Write, fix, and run Go backend tests: service and HTTP tests on real PostgreSQL with testkit, jobs, fakes, integrity tests (races, idempotency, N+1, Company isolation, abuse). Use for any backend behavior change or bug (failing test first), red or flaky tests, "test gagal", "add tests".'
---

# Backend Testing

Tests prove real behavior: real SQL, real policies, real routing, real validation. The database is never mocked (T04). Rules: T01–T14
(`../backend-dev-flow/references/rules/testing.md`). Scope and bounded runs: `docs/conventions/testing-policy.md`.

| Reference | Read when |
|---|---|
| `references/http-helpers.md` | You use or change `testkit`: database, app, sessions, requests |
| `references/integrity.md` | Races, idempotency, reversal, statement count, isolation (T07–T11) |
| `references/external-io.md` | The code calls mail, storage, or another external system |
| `docs/testing/api-integration.md` | The request matrix that each operation must cover |
| `docs/testing/k6.md` | k6 scenarios (T12) |
| `../backend-module/templates/06-tests.md` | You want the complete tests of a module |

## Three layers

| Layer | File | Package | Proves |
|---|---|---|---|
| Unit | beside the code, `<file>_test.go` | same package | pure logic: calculation, parsing, cursor, schedule |
| Service | `service_test.go` | `<feature>_test` | rules, constraints, races, audit, every error, jobs |
| HTTP | `http_test.go` | `<feature>_test` | access, input, status, error body, DTO |

`internal/app` holds two tests for all modules: the contract (each operation declares its access) and the schema (each Company
table has a
policy, each foreign key an index). `internal/archtest` checks the imports.

Most tests belong to the service layer. HTTP tests cover access and the main answers.

A test that uses `testkit` must be in the external package `<feature>_test`. Inside the package it would be an import cycle.

## What to write

| Change | Tests |
|---|---|
| Service method | success, each named error, the audit entry (T01) |
| Operation | a row in the access table: 401, 401 of the other audience, 403; then success and the main 4xx (T02) |
| `/me/*` operation | both 401, the ignored header, a colleague's id → 404 (S05) |
| Logic without data | a table test with 0, negative, maximum, empty |
| Bug | a test that fails for the bug **first** (T03) |
| Status or balance change | 10 parallel calls (T07) |
| Operation with `Idempotency-Key` | repeat, other body, 10 parallel calls, failed first call (T08) |
| List | every sort over several pages with equal values; each filter; the statement count (T09) |
| Company data | isolation with both pools, and the policy alone (T10) |
| Soft delete | hidden, code free again, archive, purge, guard |
| Job | the service method; the job row after a success and after a refusal; cancel or retry |
| Calculation with approved cases | golden cases (T13) |
| Abuse case | one test per row (T11) |

- Prove that a new operation is really tested: the 401 test passes also for a path that does not exist behind the group. Assert a
  success
  too.
- When you test an order, use a fixture whose ids sort the other way than the sort column.
- In a test for one limit, keep every other limit satisfied, so that only the tested one answers.
- Seed each documented case on its own. A fixture that joins two cases hides code that handles only one.
- Before you report a missing validation, send the body through HTTP: a direct service call skips the tags of the DTO.
- Prove a layer around the request through the real app with a signed-in call. A middleware can copy the request (L012).

## A test that was written after its code

It proves nothing until it failed once. Copy the file, break the code, see the right test fail, restore the copy
(`docs/conventions/testing-policy.md`). Break two guards one at a time.

## Environment

`TEST_DATABASE_URL`, `TEST_APP_DATABASE_URL`, and `REDIS_TEST_URL` (`../backend-dev-flow/references/bootstrap.md`). The kit
creates and drops only
databases named `hris_core_test_*`. In a sandbox without access to localhost, run the same command with host access and record
both results.
Never switch to a mock to get around it.

## Run

```bash
go -C apps/api test ./internal/modules/<feature>/...                      # while you work
go -C apps/api test -run TestSuspend -v ./internal/modules/employee       # one test
go -C apps/api test -count=1 ./internal/modules/<feature>/...             # fresh, not from the cache
go -C apps/api test -race -count=20 -run Parallel ./internal/modules/<feature>/   # a race test, again and again
go -C apps/api test -fuzz=FuzzCursor -fuzztime=30s ./internal/platform/pagination
```

Go keeps a passed result until the code or a read environment variable changes. It does not see a change in PostgreSQL, so use
`-count=1`
after one. The full suite runs once, in `backend-verify`.

## Flaky tests

Find the cause before you change the test: order without `ORDER BY`, a shared Redis key, a wall clock, a goroutine that outlives the
test, a wait with a fixed sleep. Wait for a condition (`require.Eventually`, an event of River), never for a time. For code with
timers,
`testing/synctest` gives a fake clock; it does not work with network or database calls.

## Style

- `t.Helper()` in each helper. `t.Context()` for calls, `t.Cleanup` for the end.
- `require`, not `assert`: the first failure stops the test. Never call `require` in a goroutine.
- Compare whole DTOs with `require.Equal`. Compare times with `Equal`, because the zone pointer differs.
- Names and data are invented: "Contoh Satu".
