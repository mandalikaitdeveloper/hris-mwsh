# Plan: rule check depends on the file order

Date: 2027-01-01 · Branch: `bugfix/rule-check-file-order` (flow §2.0) · Tier: Bug · Job: bugfix
Modules: - · App: `-`

## Brief

- Goal: `ci-ok` fails on `dev` at `5d8d3c8`, but the same tree passed on the pull request.
- Expected result: the backend rule check gives one answer for one tree, on each machine.
- Non-goals: a change of the application code, and a faster `api-test`.

## Design

- Symptom: run 53167650670, job `api-static`: `H08 … get-company-role documents OrganizationRead, but its handler requires nothing`.
- Trigger: `readdir` returns the files in another order. A reversed order on the local machine gives the same line.
- Expected (rule H08): the check reads the handler. `handlers_hr.go:62` does call `Require(permission.OrganizationRead)`.
- Root cause: `.agents/skills/backend-verify/scripts/check-backend-rules.ts:159` collects every function of a module by name only.
  `repository_rights.go:20` has the query function `getCompanyRole` too. The file that is read last wins.
- The same cause can hide a fault: a handler without `Require` passes when another function with its name has one.
- Fix: collect only the methods of `*handlers`. All 105 handlers of the repository have this receiver. Go allows one method
  per name and receiver, so the order has no effect.

Coverage: N/A for the product categories (no product behavior, data, or screen changes).

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Verification | Depends |
|---|---|---|---|---|---|---|
| T1 | main | rule script | `.agents/skills/backend-verify/scripts/check-backend-rules.ts` and its test | `bug-fix` | `bun test ./.agents/skills/backend-verify` (the new test fails first); the script passes on the real code, also with a reversed file order | – |

## Execution Context

- Plan approved: user, 2027-01-02 (Plan stop, flow §5)
- Execution mode: 1 (after the Plan stop; flow §5)
- Session environment: `Env: local-dev · Harness: orca 1.4.329 · Session: claude:claude-opus-5-6`
- Main executor: claude:claude-opus-5-6 (this session)
- Code reviewer: codex:gpt-6-luna medium (read-only CLI)
- Review cap: 5
- Finish: push + ready PR into `dev`; the user approved the merge when the review is `APPROVED` and `ci-ok` is green

## Record

Bug: `ci-ok` failed on `dev` at `5d8d3c8`, and the same tree passed on the pull request.
Root cause: the rule script found a handler by name only, and the order of `readdir` chose between two functions — evidence: run
53167650670, and the same line from a reversed order on the local machine.
Fix: the script reads the methods of `*handlers` only (`dbc0cdc`).
Test: "H08 reads the handler, not another function with its name in the module" — failed 5 of 5 runs before, passes after.
Verification: `bun test ./.agents/skills/backend-verify` 38 pass, 0 fail. The script passes on the real code in both orders.

Security: none — checked: no production source changed. The fix closes a gap of the check: a handler without `Require` could pass.

UAT: n/a — no user-visible change

Review: [round 1](../reviews/2027-01-01-rule-check-file-order-code-branch-r1.md) and
[round 2](../reviews/2027-01-01-rule-check-file-order-code-branch-r2.md), both `APPROVED`, the last one at `4047f5e`.

Related risks: the two green runs of pull request 2 had a lucky file order. The fixed script finds no violation in that code.

Lessons: L005
