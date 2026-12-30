---
name: bug-fix
description: 'Bug tier, backend or frontend: root cause before any fix — reproduce with a failing test, test one hypothesis at a time, smallest fix, verify; escalate the tier when needed. Use for "bug", "tidak jalan", "kenapa 500", "test merah", "regresi", a failing CI job, or a failed Verification.'
---

# Bug Fix

No fix before the cause is known. A guess that hides the symptom usually moves the bug.

## 1. Branch

On `main`: run `start-feature` steps 0–3 before the first commit. They create
`bugfix/<short-name>`, or `hotfix/<short-name>` from `main` for a production emergency.
Inside `feature-execute`: stay on the plan's branch and run §2–§6 only. Skip §7–§8: the task's
`Verification` and the track gates cover the fix, and the ledger row holds the root cause
(flow §8). The plan is approved there, so §3 writes the failing test on the branch.

Outside an approved plan, the plan gate holds (flow §5): §3 and §4 change nothing in the
checkout. Probes run in a scratch worktree that is never committed:

```bash
git worktree add --detach /tmp/<topic>/repro HEAD
(cd /tmp/<topic>/repro && bun install --frozen-lockfile)   # frontend tests only
```

Set it up with `orchestrator/references/worktree-env.md`. Remove it after §5 has copied the failing test to the
branch: `git worktree remove --force /tmp/<topic>/repro`. `--force` is needed because the copy holds the
uncommitted test. Check the path first.

## 2. Capture

Before you read code, run `bun docs/lessons/lessons.mjs find <error or symptom words>` and read each
hit. Then write down:

- The exact symptom: error text, status code, wrong value, screenshot path.
- The trigger: request, input, user, data state.
- The expected result and its source (module docs, test, user).
- When it started, if known: a commit, a deploy, a dependency change.

When no module doc or test states the expected result, do not choose it. Ask the user in one
message: the symptom, the expected result you propose, its source or
`[Guessing]`, and one alternative. This is a material ambiguity (flow §5). Record the answer in
the plan mini's `## Design`.

## 3. Reproduce with a failing test

Write the test in the scratch worktree (§1). It moves to the branch as T1 after the Plan stop.
Pick the lowest layer that shows the bug:

| Symptom in | Test |
|---|---|
| SQL, constraint, transaction, Company isolation | Service test on real PostgreSQL (`backend-testing`) |
| Status code, auth, validation, response shape | HTTP test in the module folder (`backend-testing`) |
| Job | Worker test with the job arguments, run twice (J03) |
| Server function, schema, query options | Vitest (`frontend-testing`) |
| Installed app, offline page, or old version in `employee-web` | The browser of the harness (FQ06) against a production build with the service worker |
| Rendering or interaction only | Written repro (steps + screenshot); a component test only for a behavior risk |

Run it and keep the failing output. The failure must match the symptom. If you cannot
reproduce it, stop, report the attempts, and ask for data or steps. Do not fix an
unreproduced bug.

For a UI bug, reproduce it on every screen in scope before the Plan stop. Drop a
screen without the symptom.

## 4. Trace the cause

1. Follow the code path from the entry (route, server function, handler, job) to the failing point.
   Use CodeGraph first (`docs/conventions/discovery.md` §1): `codegraph_explore` through MCP,
   or `codegraph callers` / `codegraph impact` from the CLI when `.codegraph/` exists.
2. Gather evidence instead of reading harder:

   | Area | Evidence |
   |---|---|
   | API | The `slog` line with the same `request_id`; `go -C apps/api test -race -run <Test> -v ./internal/modules/<module>/`; the mapping in `errors.go` |
   | SQL | The query in `queries.sql`; `EXPLAIN (ANALYZE, BUFFERS)` for slow queries; constraint names in the error |
   | Empty Company data | The code ran outside `db.InCompany`, so the policy hides every row (ADR 0009) |
   | sqlc | `go tool sqlc diff` in `apps/api` shows stale generated code |
   | Jobs | The River job row: state, attempt, errors; the worker log |
   | TanStack Start | The server log of the server function, the mapped API error, the query cache and its keys, the network tab |
   | PWA | The active service worker version and its cache; repeat in a new browser profile |
   | Regression | `git log -S '<symbol>'`, `git bisect` with the failing test |

3. Write one hypothesis: "X happens because Y, shown by Z." Test it with one change or one
   probe in the scratch worktree (§1) or `/tmp/<topic>/`, never in the checkout (flow §5,
   §8.1). Record the result, then write the next hypothesis.
   When a sandbox cannot reach PostgreSQL or Redis but the host can, it is an environment problem, not the bug.
4. After three failed hypotheses, stop. Report the evidence and question the design with the
   user.
5. Write the plan mini (`feature-plan` → Plan mini, `feature-plan/templates/plan-mini.md`) on a `bugfix/` or
   `hotfix/` branch: the capture, the failing test, and the root cause in `## Design`; T1 is the
   fix with the failing test as its `Verification`. Render it on the board, then ask the Plan
   stop (`feature-plan` step 6): approval and `Main executor` as a choice. No edit in the checkout before
   the answer. Inside `feature-execute`, skip this step: the plan's ledger row holds the cause.

## 5. Fix

- First copy the failing test from the scratch worktree to the branch and see it fail there.
- Fix the cause in the layer where it lives. Do not hide it with a guard in a later layer.
- Keep the change inside one module where possible. Follow the layer skill for that file.
- The failing test passes. The neighbor tests still pass.
- When it is cheap, add a test for each sibling case the cause can also break.
- If the baseline already fails for another reason, stop. Report it as a separate problem.

## 6. Escalate

When two screens show different values, ask which rule is correct before you change either.

Stop and change the tier when the fix needs one of these:
- a migration, a new permission, or an auth change;
- a contract change for the frontend, or cross-module behavior;
- a destructive data change, or a business rule decision.

Then follow `docs/ai-development-flow.md` §2.0 rule 4 on the same
branch: `start-feature` step 4, `feature-discovery`, `feature-design`, then `feature-plan`.
The plan mini is the discovery input.

## 7. Review

First run the affected tests, the type check, and the lint of the touched track, so the reviewer sees a fix that
passes them. The full gate runs once on the final commit, in `branch-finish` §2. Then run both review gates in this
order:

1. **Security.** Run `backend-security-review` or `frontend-security-review` on the diff of the
   touched track. Write the findings and dispositions under `Security:` in the bug report.
   Zero findings is a valid result; say what was checked.
2. **CODE.** The builder never closes this gate on its own fix.
   - Send the diff to the reviewer from the `start-feature` step 0 line (another model family).
     Use `.agents/prompt-review.md`, stage CODE, with `Plan: -` and the bug report (§8 format,
     written now) as `Bug report`.
   - Launch it read-only with the reviewer row of `orchestrator/references/transports.md`.
     OpenCode is never valid. When that row has no `pass` for the installed CLI version, run its
     reviewer probe (`transports.md` §4) first. A `partial` or `fail` row is not valid.
   - Save each round in `docs/reviews/<date>-<topic>-code-branch-r<n>.md` with the dispositions.
   - After each review-fix round, add each new test's RED line and the new run to the Record first.
   - `bugfix`: the normal loop (`orchestrator/references/review-loop.md`), review cap 5.
   - `hotfix`: the same loop, review cap 2. If round 2 is not `APPROVED`, stop and report to the
     user. The user decides: ship with the open findings listed in the finish report, or continue the loop on the
     same `hotfix/` branch with review cap 5.
     Write the decision in the bug report. Never close the gate on a commit the reviewer did
     not see.
   - Reviewer `none` (the user said so): write `Review: none (user decision)` in the report.

## 8. Report

When the mistake can repeat, record a lesson (`lessons-learned`). Its rule goes to the skill or catalog
that owns the topic, or becomes a lint, a test, or a script check. The report ends with the `Lessons:`
line; `branch-finish` §3 does not repeat this step.

With the test output from §7, write the report into the plan mini's `## Record`:

```markdown
Bug: <symptom>
Root cause: <one or two sentences> — evidence: <path:line, log, test>
Fix: <what changed> (<commit>)
Test: <test name> — failed before, passes after (outputs attached)
Verification: <affected tests, type check, lint; the full gate follows in `branch-finish` §2>
Security: <findings and dispositions, or "none — checked: <what>">
Review: <docs/reviews/... file and verdict, or "none (user decision)">
Related risks: <sibling cases not covered, if any>
Lessons: <L0NN | none — reason>
```
