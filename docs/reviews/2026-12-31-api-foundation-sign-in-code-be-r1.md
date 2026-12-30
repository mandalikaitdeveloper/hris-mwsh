# CODE review, round 1: API foundation and sign-in

Reviewed commit: `28479d9a759271973f2dfaf3f960ede6128fb3b5` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
Eight slices at the same time. Generated files (sqlc store, `openapi.json`, `go.sum`, the River migration) were not a target.

Verdict of the round: REVISE (one medium finding, in two slices)

## Slice a-request

Verdict: APPROVED
Summary: No high or medium findings found in slice `a-request`.

Findings:
- none

Coverage: Read all 15 slice files to end: `actor.go`, `routes.go`, `routes_test.go`, `apierror.go`, `apierror_test.go`, `codes.go`, `permission.go`, `permission_test.go`, `clientaddr.go`, `clientaddr_test.go`, `health.go`, `middleware.go`, `middleware_test.go`, `run.go`, `run_test.go`; also read `AGENTS.md`, auth module docs, ADR 0022, plan, security record, backend rules; `.agents/skills/backend-dev-flow/references/rules/owasp.md` read separately.
Limitations: Did not run tests or runtime checks, per instruction.

**Disposition:** no finding.

## Slice b-data

Verdict: APPROVED
Summary: One low-severity rate-limit race remains. It needs a reservation to outlive its 15-minute window; no high or medium findings remain open.

Findings:
- id: F1
  severity: low
  rule: S15
  path: apps/api/internal/platform/ratelimit/ratelimit.go:34
  evidence: `Refund` decrements the current counter without identifying which window accepted reservation. If request A reserves, its window expires, request B reserves in the new window, then A refunds, B’s reservation is removed. A later attempt can pass the limit. Callers refund successful attempts and reservations for failed second-key reservations; those paths can run after a delayed request.
  fix: Bind each reservation to its window generation and refund only that generation, or use a unique reservation token that Redis can remove once.

Coverage: `apps/api/internal/platform/db/db.go`, `db_test.go`, `retry_test.go`, `audit/audit.go`, `audit/audit_test.go`, `jobs/jobs.go`, `jobs/jobs_test.go`, `ratelimit/ratelimit.go`, `ratelimit/ratelimit_test.go`, `sealed/sealed.go`, `sealed/sealed_test.go`, `testkit/accounts.go`, `testkit/app.go`, `testkit/db.go`, `testkit/db_test.go`, `testkit/fixtures.go`, `testkit/statements.go` read to end.
- Idempotency: checked DB transaction retry behavior, audit writes, job insertion, and rate-limit reservations/refunds; S11 exception approved for auth operations.
- Race conditions: checked transaction retries, RLS setting scope, reservation/refund interleavings, and test lock handling; F1 is only open race finding.
- N+1: checked `RecordMany` single-statement implementation and statement-count test; no per-row query found.
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10, except items listed below.
- API6: n/a — slice has no business flow endpoint implementation.
- API7: n/a — slice performs no outbound URL fetch.
- API10: n/a — slice consumes no external API.
- `.agents/skills/backend-dev-flow/references/rules/owasp.md`: read to end.

Limitations: No tests run, per instruction. No `.env` files read.

**Disposition:** F1: rejected. A refund runs only after a right password or a fault, in the same request, which lives 30 seconds at most. When it crosses the end of the window, one more wrong attempt fits into the next window. A generation per key would cost more than it protects.

## Slice c-app

Verdict: APPROVED
Summary: One low severity finding: worker concurrency can exceed pool capacity under valid configuration. No high or medium finding.

Findings:
- id: F1
  severity: low
  rule: J08
  path: apps/api/internal/platform/jobs/jobs.go:71
  evidence: `DB_MAX_CONNS=1` passes config validation. Worker opens pool of 5 (`MaxConns + 4`) but declares 10 workers across queues (8 + 2). Scenario: this configuration starts worker with more possible concurrent jobs than DB connections, causing pool contention and violating J08. Config tests cover zero, not positive values below the worker requirement.
  fix: Derive queue limits from worker pool size, or reject `DB_MAX_CONNS` values that leave fewer connections than configured workers.

Coverage: Read all 28 requested slice files to EOF: `apps/api/internal/app/{app.go,app_test.go,config.go,config_test.go,contract_test.go,jobs.go,jobs_test.go,worker_test.go}`, `apps/api/internal/archtest/{bootstrap_test.go,imports_test.go}`, `apps/api/cmd/api/main.go`, `apps/api/cmd/bootstrap/{main.go,main_test.go}`, `apps/api/cmd/migrate/{main.go,river_test.go}`, `apps/api/cmd/openapi/main.go`, `apps/api/cmd/worker/main.go`, `apps/api/{package.json,sqlc.yaml,.golangci.yml,go.mod,.env.example}`, `package.json`, `.claude/settings.json`, `scripts/{dev-sql.test.ts,dev-sql.ts,check-agent-refs.test.ts,check-agent-refs.ts}`; also read required docs and `rules/jobs.md`. OWASP (`owasp.md`): idempotency checked; race conditions checked; N+1 not applicable to slice; API4 found F1; other OWASP rows checked with no additional finding; API7/API10 not applicable.
Limitations: No tests or runtime checks run, per instruction. Did not read `.env`.

**Disposition:** F1: accepted. The pool of the worker follows the number of its job workers.

## Slice d-schema

Verdict: APPROVED
Summary: No supported findings in slice d-schema. Read every listed slice file to its last line; no tests run.

Findings:
- none

Coverage: All 24 listed slice files read to end. Idempotency: no mutation service in slice; DB uniqueness and one-use constraints checked. Races: constraints and RLS checked; no check-then-act flow in slice. N+1: Company list queries batch; Employee reads use fixed queries. OWASP: `.agents/skills/backend-dev-flow/references/rules/owasp.md` checked; no slice finding for OWASP-A01–A10 or API1–API10.

Limitations: Other seven slices not reviewed. Tests not run per instruction. No `.env` file read.

**Disposition:** no finding.

## Slice e-pure

Verdict: REVISE
Summary: HR sign-in can issue session after Account loses its role during stale-hash rehash. Recheck role while holding Account lock.

Findings:
- id: F1
  severity: medium
  rule: BR10, D14
  path: apps/api/internal/modules/auth/service_hr_signin.go:54
  evidence: `requireRole` runs before stale password rehash. `startChallenge` later locks Account and checks only active status and password hash; trusted-device path then creates HR session. If role removal commits between those steps, sign-in succeeds without a role. Existing “role taken away” test removes role after challenge creation and tests code completion; it does not cover this interleaving.
  fix: Recheck role under Account lock before starting challenge or creating trusted-device session. Add race test for stale hash and valid trusted device.

Coverage: Slice files read to end: `token.go`, `token_test.go`, `password.go`, `password_nfc_test.go`, `password_test.go`, `code.go`, `code_test.go`, `recovery.go`, `recovery_test.go`, `username.go`, `username_test.go`, `settings.go`, `module.go`, `dto.go`, `dto_handoff.go`, `dto_hr_signin.go`, `errors.go`, `common_passwords.txt`, `jobs.go`, `service_cleanup.go`, `service_cleanup_test.go`, `repository_cleanup.go`; required auth docs, ADR 0022, plan, security record, rules index; traced `queries.sql`, `service_hr_signin.go`, `service_signin.go`, `service_second_factor.go`, `service_handoff.go`, `repository_signin.go`, and `signin_hr_http_test.go`. OWASP: checked all integrity classes and OWASP-A01–A10, API1–API10; A01/API5 found in F1; API7/API10 n/a (no external calls).
Limitations: No tests or commands that write to repository run, per instruction. No database interleaving executed.

**Disposition:** F1: accepted, with the same cause in the code step and in the handoff to the HR app. The impact is limited: the keys are read on each request, so such a session reaches the own Account only.

## Slice f-session

Verdict: APPROVED
Summary: No high or medium findings remain. Checked idempotency, race conditions, and N+1; the employee sign-in rechecks Account state under lock, and `CloseAccount` ends sessions in its transaction.

Findings:
- None.

Coverage: Read all 20 requested slice files to EOF: `service_authenticate.go`, `service_authenticate_test.go`, `service_rights.go`, `service_session.go`, `service_session_test.go`, `service_ownsession.go`, `service_signin.go`, `service_signout.go`, `repository.go`, `repository_signin.go`, `repository_signout.go`, `repository_ownsession.go`, `repository_test.go`, `queries.sql`, `session_own_http_test.go`, `signin_employee_http_test.go`, `signout_http_test.go`, `matrix_http_test.go`, `http_fixtures_test.go`, `ownaccount_company_test.go`. Also read required module docs, ADR 0022, plan, security record, rules index, and `owasp.md`.
Limitations: Did not run tests, per instruction. Other review slices excluded.

**Disposition:** no finding.

## Slice g-factor

Verdict: REVISE
Summary: One medium race can issue HR session after role removal. Trusted-device list lacks required 1-versus-20 statement-count coverage.

Findings:
- id: F1
  severity: medium
  rule: D14
  path: apps/api/internal/modules/auth/service_hr_signin.go:54
  evidence: `requireRole` runs before `startChallenge` locks Account at line 88. If role removal commits after that check but before lock acquisition, `startChallenge` checks only Account status and password hash. With a trusted device, it opens HR session despite Account having no role (BR10). Existing role-removal test changes role before the sign-in step; it does not cover this interleaving.
  fix: Recheck `hasAnyRole` inside `startChallenge` transaction after acquiring Account lock; add synchronized race test for role removal between initial check and lock.
- id: F2
  severity: low
  rule: T09
  path: apps/api/internal/modules/auth/device_http_test.go:241
  evidence: Trusted-device list tests check results but do not compare statement counts for 1 and 20 rows. Twenty devices → a per-device query regression could pass existing tests undetected. Current implementation uses one SQL query.
  fix: Add `testkit.CountStatements` coverage for 1 and 20 trusted devices.

Coverage: All 14 named slice files read to EOF; required module docs, ADR 0022, plan, security record, rules index, D14/security details, and relevant callers/access matrix read.
- Idempotency: not found; checked one-use guards and approved S11 exception.
- Race conditions: F1; checked lock order, slow password checks, conditional writes, and race tests.
- N+1: F2 coverage gap; current list uses one query.
- OWASP (`owasp.md`): Checked, not found OWASP-A02–A10, API1–API4, API6–API10; OWASP-A01 and API5 found in F1.

Limitations: Did not run tests or gates, per instruction; relied on supplied gate evidence. Did not read `.env` or modify files.

**Disposition:** F1: accepted, the same finding as e-pure F1. F2: accepted.

## Slice h-access

Verdict: APPROVED
Summary: One low-severity reliability finding remains. No open high or medium finding.

Findings:
- id: F1
  severity: low
  rule: C07
  path: apps/api/internal/modules/auth/service_access.go:67-79
  evidence: `changeTarget` commits link issuance before `IssueAccessLink` reads employee phone in a second transaction. If that read fails, request returns an error while new link stays active and previous link is voided; token cannot be recovered. Caller can issue another link, so impact is recoverable.
  fix: Read phone before committing link issuance, or make link creation conditional on successfully building the full response.

Coverage: Read to end: AGENTS.md; docs/modules/auth/{README.md,flow.md,api.md,data.md}; docs/architecture/0022-sign-in-and-rights.md; docs/plans/2026-12-31-api-foundation-sign-in.md; docs/reviews/2026-12-31-api-foundation-sign-in-be-security.md; .agents/skills/backend-dev-flow/references/rules.md; all 20 requested slice files. Idempotency: checked repeated and parallel operations against approved S11 exception. Races: checked lock order, slow-hash rereads, conditional updates, and concurrent cases. N+1: no per-row query in slice. OWASP: checked A01–A10 and API1–API10; only C07 reliability finding above.

Limitations: Did not run tests or commands that write to repository, per instruction.

**Disposition:** F1: accepted. A failed read of the phone is logged and gives `phone: null`, so the link is not lost.
