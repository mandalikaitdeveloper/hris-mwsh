# Rules T: Tests

The helpers and the commands are in the `backend-testing` skill. `docs/conventions/testing-policy.md` owns the scope.

## T01: Service coverage

For each exported service method: the success with the returned value and the stored state, every error that its comment names, and
the audit entry of a mutation (`kit.AuditActions`).

## T02: HTTP coverage

For each operation, with exactly the keys of the case:

| Case | `/hr/*` | `/me/*` |
|---|---|---|
| No session | 401 | 401 |
| Session of the other audience (S20) | 401 | 401 |
| Session without the key | 403, also with an empty body | – |
| Company that the Account may not use | 404 | – (the header is ignored) |
| Record of a colleague | – | 404 |
| Success, and the main error | status and `code` | status and `code` |

An actor with every key proves no permission. A table test covers the first rows for all operations of a module
(`backend-module/templates/06-tests.md`).

## T03: A bug fix starts red

Write the test, see it fail for the reason of the bug, then fix. A test that was never red proves nothing.

## T04: Real database

`testkit.NewDB(t)` gives each test its own migrated database. The code under test runs as `hris_app`, so a missing grant or policy
fails here and not on a server. A mock of the database tests the mock.

## T05: Never cheat the gate

No `t.Skip`, no removed assertion, no wider limit, no `nolint` for a real problem. When the test is wrong, fix it and say why in
the commit.
A missing PostgreSQL or Redis is a failure of the environment, and the kit reports it as a failed test.

## T06: Readable and independent

- The name is a sentence: `TestSuspendNeedsItsOwnKeyAndAnActiveEmployee`.
- Arrange, act, assert, with an empty line between them.
- Assert the exact error with `require.ErrorIs`, not only that one exists.
- Each test makes its own data. No order, no wall clock, no row order without `ORDER BY`.
- `t.Context()` ends before the cleanup runs. A cleanup uses `context.WithoutCancel`.
- Do not test SQL text, log text, or an Indonesian message. Test the code and the state.

## T07: Races

**Why.** Two people use the last unit of a balance at the same moment. Every single-request test passes, and the balance goes below
zero.

Start at least 10 goroutines, wait for all, count the results, then read the invariant from the database: one success, each other call
has the exact error, one audit entry, one job. Collect errors in a slice and assert after `wg.Wait()`: `require` in a goroutine
does not
stop the test. Code: `backend-testing` → `references/integrity.md`.

When the overlap must be certain, hold the row lock in the test, start the calls, wait until `pg_stat_activity` shows them
waiting, then
release (same reference).

## T08: Idempotency

Same key and body: the same answer and one effect. Same key, other body: 422 and no new effect. 10 parallel calls with one key: one
effect. A failed first call: the key works again. Count each side effect: entry, balance, audit, job.

## T09: Statement count

A hidden query per row makes a page of 100 rows run 101 statements. `testkit.CountStatements` counts what the `pgx` tracer sees for one
context, with `BEGIN` and `COMMIT`. Compare 1 and 20 rows. Do not assert an absolute number.

## T10: Company isolation

Company B reads, changes, deletes, and lists. Each answer is "not found" or empty, and the record of Company A is unchanged.

Two guards protect each row, and one hides the failure of the other: with the policy on, a query without its filter still passes.
So the
test runs twice. With `kit.App` it proves the whole. With `kit.Owner`, which passes the policies, it proves the filter alone. A
third test
sends a query without a filter as `hris_app` and proves the policy alone. The code is in `backend-module/templates/06-tests.md`.

## T11: Abuse cases

One test per row of `docs/modules/<module>/README.md` → Abuse cases. Its name says the abuse and the refusal. Assert the unchanged
state too.

| Abuse case (example) | Test |
|---|---|
| The client sends `balance` | `TestPostOverHTTPNeedsAKeyAndRefusesTamperedInput` (S10) |
| The last unit is used twice | `TestTenParallelUsesOfTheLastUnitTakeItOnce` (D08) |
| An entry is reversed twice | `TestTenParallelReversalsRestoreTheBalanceOnce` (S13) |
| An employee reads a colleague | own-row test of the `/me/*` operation (S05) |
| A request is approved by its owner | refused with 403 (S14) |

A new abuse case from a review goes into the table first, then into a test.

## T12: k6

`docs/testing/k6.md` owns the two tiers. Go tests stay the first guard.

## T13: Random input and golden cases

- `func FuzzCursor(f *testing.F)` runs its seed cases in each normal test run. Run `go test -fuzz=FuzzCursor -fuzztime=30s
  ./internal/platform/pagination`
  after a change of the parser. Commit the input that `testdata/fuzz` keeps after a failure.
- A calculation that a person can dispute gets golden cases: values made by hand from the rule, approved by the owner, with the
  source and the date. Never copy the output of the code into the expected value.
- A pure calculation reads no clock and no database. Pass the date and the rows to it.

## T14: Edges of a day

**Why.** A test at noon in one zone passes with every wrong zone. The error appears at 22:30, or in Jayapura.

Pass the instant and the zone to the function. Cases: 23:59 and 00:01 local time in `Asia/Jakarta` and in `Asia/Jayapura`, a shift
from 22:00 to
06:00, the last day of a month, the day `valid_from`, the day before `valid_to`, and the day `valid_to` itself.
