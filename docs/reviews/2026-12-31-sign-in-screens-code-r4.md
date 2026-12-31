# CODE review, round 4: sign-in screens

Reviewed commit: `d1237fe` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
The change since round 3 (`6a058cf`): stronger rules for a new password (BR16) and the meter (BR43).

Verdict of the round: REVISE (one medium finding, fixed)

## Slice 1-api

Verdict: REVISE
Summary: [Certain] BR16 name checks miss names outside ASCII. A person can set a password containing own non-Latin name.

Findings:
- id: F1
  severity: medium
  rule: BR16
  path: apps/api/internal/modules/auth/password.go:195
  evidence: `holdsName` passes names through `nameWords`, which keeps only `a`–`z`. Create an Account for an Employee named `李明`, then redeem an access link with a password containing `李明` and otherwise meeting rules; API accepts it.
  fix: Use Unicode-aware name word extraction for password checks, with accent-insensitive comparison.

Coverage: Read to end: `apps/api/cmd/seed/main_test.go`, `apps/api/cmd/seed/people.go`, `apps/api/internal/modules/auth/access_http_test.go`, `apps/api/internal/modules/auth/access_redeem_http_test.go`, `apps/api/internal/modules/auth/errors.go`, `apps/api/internal/modules/auth/http_fixtures_test.go`, `apps/api/internal/modules/auth/ownaccount_http_test.go`, `apps/api/internal/modules/auth/password.go`, `apps/api/internal/modules/auth/password_nfc_test.go`, `apps/api/internal/modules/auth/password_rules_http_test.go`, `apps/api/internal/modules/auth/password_test.go`, `apps/api/internal/modules/auth/service_access.go`, `apps/api/internal/modules/auth/service_password.go`, `apps/api/internal/platform/apierror/apierror.go`, `apps/api/internal/platform/db/db.go`, `apps/api/openapi.json`; `AGENTS.md`, `docs/reviews/2026-12-31-sign-in-screens-code-r3.md`, `docs/modules/auth/ui.md`, `docs/DESIGN.md`, `docs/architecture/0023-change-between-web-apps.md`, `.agents/skills/backend-dev-flow/references/rules.md`. OWASP: Idempotency not applicable (no S11 mutation); race conditions checked, account lock and conditional link use serialize redemption; N+1 not found (fixed single Account and Employee read). Checked, not found: OWASP-A01–A10, API1–API10.
Limitations: No tests run, per instruction. No browser, screen reader, contrast, or reflow checks; web slice excluded.

**Disposition:** F1 accepted: fixed in e9da73a, with names in Latin, Han, Hangul, and Devanagari letters in the test.

## Slice 2-web

Verdict: APPROVED
Summary: No open findings. Password meter behavior matches AC59, including conservative 8–14 character scoring when second-factor status is unknown.

Findings:
- None.

Coverage: Read to end: `AGENTS.md`; `docs/reviews/2026-12-31-sign-in-screens-code-r3.md`; `docs/modules/auth/ui.md`; `docs/DESIGN.md`; `docs/architecture/0023-change-between-web-apps.md`; `.agents/skills/frontend-dev-flow/references/rules.md`; all eight requested slice files; `apps/employee-web/src/sw.js`; relevant `PasswordField`, `BrandPage`, and `docs/modules/auth/README.md` sections. Idempotency: not found; password-link redeem has no S11 mutation and uses a one-time link. Race conditions: not found in web slice; API race behavior is outside this slice. N+1: n/a; no per-row query or API call. OWASP checked, not found: OWASP-A01 to OWASP-A10, API1 to API10.

Limitations: No tests or browser/UAT checks run, per instruction. Contrast and 320px at 200% reflow not visually verified.

**Disposition:** no finding.
