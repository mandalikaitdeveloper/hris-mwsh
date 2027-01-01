# Testing Policy

This policy sets the TDD scope for this repository. It takes precedence over generic skill instructions that require a
test for every production change. `AGENTS.md` → "Testing policy" is the short form. The how-to lives in
`backend-testing` and `frontend-testing`.

## Scope

| Scope | Required approach |
|---|---|
| Backend services, repositories, operations, bug fixes | RED → GREEN → REFACTOR on real PostgreSQL (T04). HTTP tests with success, 401, 403 (only where a key is checked), and the main 4xx (T02) |
| Background jobs | Idempotent handler, retry and permanent failure, `InsertTx` in the transaction of the change (J01–J12, `backend-jobs`) |
| Status, balance, or money changes | Race test with at least 10 parallel calls that asserts the invariant (T07). Idempotency test for every S11 operation (T08) |
| List and detail queries | The same statement count for 1 and 20 rows (T09, D09) |
| Company data | An actor of Company B gets 404 for a record of Company A and never sees it in a list (T10, S09). The schema test finds a table without a policy (D16) |
| `/me/*` operations | The caller reaches only the own rows, also with the id of a colleague in the same Company (S05). A session of the other audience is 401 (S20) |
| Modules with an Abuse cases table | One test per row (T11). The table is in `docs/modules/<module>/README.md` |
| Calculations with approved examples | Golden fixtures (below) |
| API contract (`openapi.json`) | Regenerate and review the diff (H07). The type check of both web apps proves compatibility (H06) |
| `<feature>.server.ts` | RED → GREEN: method, path, query, body, typed result, error mapping, with a fake `fetch` (FQ01, FQ03) |
| Server functions and server routes | RED → GREEN: success, no session, no permission, 404, 422 to field errors, invalid input (FQ04) |
| Form schemas, URL schemas, key factories, pure helpers | RED → GREEN: valid input, limits, fallbacks, formatter edge cases |
| Service worker of `employee-web` | A test proves that no API answer enters a cache and that sign-out clears the client stores |
| Presentation components | No mandatory unit test for color, layout, markup, labels, prop forwarding, or standard dialog wiring. Use visual review |

The API, the worker, and the tests run as the runtime role `hris_app` (ADR 0009). A missing grant or policy then fails a
test, not a server. Only the migration step and the fixtures of a test use the owner role.

A test written after its code needs a mutation check:

1. Copy the file to `/tmp/<topic>/`.
2. Break the code once and see the test fail. When two guards cover one case, break each guard alone.
3. Restore the code from the copy. Never use `git checkout`: it drops uncommitted work.
4. Note the mutation in the ledger.

Keep business rules in the API, and data shaping in server functions, schemas, or pure helpers. Test them there. Do not
extract trivial presentation code only to create a test. Add a component test only for a behavior risk that the other
layers cannot cover: permission, submit and error states, keyboard. State that risk. No snapshot suites and no coverage
quota.

## Golden fixtures

A calculation that a person can dispute, for example a balance, needs approved examples.

- The expected values come from the business rule by hand, never from the code.
- The owner approves each value. The case records the approver, the date, and the source of the rule.
- A change of a value needs a new reason and a new date. A retired case stays in the file, marked as retired.

## k6 tiers (T12)

`docs/testing/k6.md` owns the rules: tier 1 proves integrity with no latency claim, tier 2 measures speed on a server
only, and each run needs a yes. k6 never replaces T07 and T08.

## UI verification

Inspect the affected screens: responsive layout, keyboard and focus, contrast, and the loading, error, and empty states
that the change touches. For `employee-web`, also touch, no network, and the installed app. Follow
`docs/testing/browser-ui.md`. Report unavailable browser verification honestly. A successful build does not prove visual
correctness.

A browser check uses the live Orca browser under the harness `orca`, else Playwright. Run it without asking, except an E2E write to a database without `_uat_` in its name (FQ06). The UAT phase runs
after the CODE review.

## Existing tests and gates

Do not delete a test, lower a threshold, add `t.Skip`, `.skip`, or `.only`, or relax a lint to get green (T05, FQ05).
Update an existing test when an intentional behavior change makes it wrong.

## Bounded execution

These rules schedule local verification. They do not remove a required review or gate.

- Before you run a command, confirm its folder, script, and environment. Backend tests create and drop databases named
  `hris_core_test_*` only. Check the target before any write.
- While a task runs, run only the tests of the module or feature under change. Run the full gate (`backend-verify`,
  `frontend-verify`) once on the final code, in `branch-finish` or O7. Never run the full suite per task or per commit.
- A correction reruns the affected tests and the type, lint, and build steps that its inputs touch. Rerun a full suite
  only when a failure or a changed environment made its evidence invalid. Say that reason first.
- A change in `packages/ui`, `packages/web-core`, or `packages/api-client` runs the checks of both web apps.
- Report an earlier full result and fresh partial results separately. Never label old output as a fresh pass.
- Documentation-only and skill-only changes run the checks of
  `AGENTS.md` → Definition of done (docs, skills, scripts). They run no application test.
- Before you start a runner again, confirm that the old one and its children have ended. Use one log per attempt.
- When the work and its checks pass, report completion. Do not add suites, documents, or reviews to stay busy.
