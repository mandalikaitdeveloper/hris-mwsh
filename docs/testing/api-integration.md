# API Integration Verification

Full-flow HTTP tests prove that routing, input binding, authentication, permission, service, database, and error rendering
work together. They call the real `http.Handler` of the app with `testkit.NewApp(t)`, on real PostgreSQL. The helpers are
in `backend-testing` → `references/http-helpers.md`.

## Environment

```bash
pg_isready && redis-cli ping     # host services (AGENTS.md → Local setup)
go -C apps/api test ./internal/modules/<feature>/...
```

- `testkit` creates databases with the prefix `hris_core_test_`, runs the migrations, and drops them. Tests share no rows
  (T06). The code under test runs as `hris_app`, so the policies are active (ADR 0009).
- Do not replace PostgreSQL with a mock (T04). Mail and storage use the fakes of `backend-testing`.
- If a sandbox blocks localhost, run the same command with host access and record both results.

## Request matrix

| Case | Minimum assertion |
|---|---|
| Main case | Explicit status (200, 201, 202, 204), body equals the DTO, one audit entry for a mutation |
| Bad input | 422 `validation_failed` with the field in `details`, and no submitted value in the body. Malformed JSON gives the code that `backend-dev-flow` defines |
| Unknown field in the body | refused, nothing changes |
| No session, or an ended one | 401 `unauthenticated`, no side effect |
| Session of the other audience (S20) | 401 on `/hr/*` with an `employee` session, and on `/me/*` with an `hr` session |
| `/hr/*` without the key | 403 `permission_denied`, no data, no side effect |
| Company that the Account may not use | 404 `not_found` |
| Record of another Company (T10, S09) | 404 for read, change, and delete; never in a list or in an options answer |
| `/me/*` with the id of a colleague (S05) | 404 `not_found` |
| Missing record | 404 `not_found` |
| Wrong state | 409 `invalid_state`, data unchanged |
| Old `version` | 409 `stale_version`, data unchanged |
| Idempotency (T08, S11) | Same key and body: same answer, one effect. Same key, other body: 422 `idempotency_key_reused` |
| Race (T07, D12–D14) | At least 10 parallel calls that compete for the same record or balance: only as many succeed as the rule allows (one, for a state change), the others get 409, and the invariant holds in the database |
| Server-computed fields (S10) | A body with a status, an amount, an owner, or a Company is refused; the stored value comes from the server |
| Statement count (T09, D09) | Same count for 1 and 20 rows |
| Limit reached | 429 `rate_limited` |
| Bulk action (H09) | One result per id in the sent order; a refused row does not stop the others; 101 ids give 422 |
| Day edges (T14, D18) | An instant around local midnight in two zones lands on the right day |
| Specific personal data (S29) | The value is in no list, no other DTO, and no error; its own key opens it |
| Group operation (ADR 0008) | A Company key does not open it. A failure in one Company leaves the others as the design says |
| Abuse case (T11) | One test per row of the module's table |
| Job side effect | The job row exists after a commit, and does not exist after a rollback (J02) |

Give the test Account exactly the keys of the case. An Account with every key proves no permission.

## Integrity tests

`backend-testing` → `references/integrity.md` owns the code.

- **Races.** Start N goroutines, release them together, and collect the errors through a channel. Count the results, then
  read the database. Sequential calls prove no race. Do not call `t.FailNow` or a `require` function from a goroutine.
- **Isolation.** Use two Companies with similar data, so a missing filter shows. Test the policy apart from the filter.
- **Statement count.** The `testkit` counts statements with a `pgx` query tracer.

## Contract and evidence

- Assert the status and `ErrorBody.code`, not the message.
- Regenerate the contract and check that its diff shows only the intended change (H07).
- `/me/*` also serves later native apps. A test must not depend on a header or an order of calls that only the web app
  has.
- Record the command, the test names, the services, a fresh or cached result (`-count=1` forces a fresh one), and the
  cause of each failure.
