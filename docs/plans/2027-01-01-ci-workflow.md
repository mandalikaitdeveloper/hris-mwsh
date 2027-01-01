# Plan: CI workflow

Date: 2027-01-01 · Branch: `chore/ci-workflow` (flow §2.0) · Tier: Fast · Job: chore
Modules: - · App: `-`

## Brief

- Goal: no CI exists, so each pull request depends on a local gate that only the author sees.
- Expected result: each ready pull request into `dev` shows one check, `ci-ok`, and the
  dependencies get a check each week.
- Non-goals: a release package (the owner, Plan stop: after the server is chosen), a deploy job, k6, browser tests in CI, and branch protection on GitHub (it
  needs the admin account).

## Design

1. `ci.yml` runs on a push to `dev` and on a ready pull request. Its jobs: `changes`, `repo`, `api-static`,
   `api-test`, `web`, and `ci-ok`. The three heavy jobs run at the same time, and only when their paths changed.
2. `repo` always runs the script checks. So a docs-only change also gets `ci-ok`, and `POLICY.md` items 2a and 2b go away.
3. `scripts/ci-changes.ts` decides the jobs, with a test. An unknown path runs all of them. No third-party filter action.
4. `api-test` uses PostgreSQL 18 and Redis 8 as service containers, runs the migrations up, down to zero, and up, and
   then `go test -race`. `api-static` runs the lint, `sqlc`, `govulncheck`, the rule script, and the contract diff.
5. `audit.yml` runs `govulncheck` and `bun audit` each Monday.
6. Each action is pinned to a commit, `permissions` is `contents: read`, and no workflow reads a secret. The code is
   public, so a pull request of a stranger must find nothing to take.
7. No job starts the API or the worker, so the planned check of the config keys has no object. The rule goes away until a
   job starts one. A missing test variable already fails the tests (T05).

Coverage: N/A for the product categories (no product behavior, data, or screen changes).
Probed on 2027-01-01: the migrations go up, down to zero, and up; the contract step needs no environment.

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Verification | Depends |
|---|---|---|---|---|---|---|
| T1 | main | CI | `.github/workflows/`: the CI and the audit; `scripts/`: the path filter, its test, and a test of the workflow files; `scripts/planned-paths.json` | `backend-verify`, `frontend-verify` | `bun test scripts` (fails first): path cases, pinned actions, read-only permission, `ci-ok` needs every job. Then a green run on the pull request | – |
| T2 | main | rules | `docs/testing/ci.md`, `POLICY.md`, `AGENTS.md`, `docs/ai-development-flow.md`, `docs/conventions/operations.md`, a new ADR for CI, and the skills that name `ci-ok` or item 2a or 2b | `module-documentation` | `bun run check:refs`, `check:workflow`, `check:skills`, `check:lessons`; a grep finds no rule that names item 2a or 2b | T1 |

## Execution Context

- Plan approved: user, 2027-01-01 (Plan stop, flow §5), without the release package
- Execution mode: 1 (after the Plan stop; flow §5)
- Session environment: `Env: local-dev · Harness: orca 1.4.329 · Session: claude:claude-opus-5-6`
- Main executor: claude:claude-opus-5-6 (this session)
- Code reviewer: codex:gpt-6-luna medium (read-only CLI)
- Review cap: 2
- Finish: push + ready PR into `dev`, so that CI runs; the user approves the merge

## Record

Review: [round 1](../reviews/2027-01-01-ci-workflow-code-r1.md) `REVISE` (one medium finding, answered with evidence),
[round 2](../reviews/2027-01-01-ci-workflow-code-r2.md) `APPROVED` at `94ab373`.

Verify: run 53164160983 on `aec5ac9` is green in 9 minutes: `ci-ok`, `repo`, `api-static`, `api-test`, and `web`. The log shows
the migration round trip, each Go package with `-race`, and both web apps. The package `auth` takes 350 of the 457 seconds
of the Go tests. `actionlint` 1.7.12 reports nothing.

Security: n/a — no production source under apps/ changed

UAT: n/a — no user-visible change

Lessons: none — no mistake of this job is likely to repeat.
