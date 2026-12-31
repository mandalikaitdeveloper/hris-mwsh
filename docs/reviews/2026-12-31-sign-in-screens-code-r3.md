# CODE review, round 3: sign-in screens

Reviewed commit: `6a058cf` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
Two slices at the same time: the change since round 2 (`7b05f8a`): the username from the words of the name, the shared sign-in error, the focus ring, the offline page.

Verdict of the round: APPROVED, no finding

## Slice 1-api

Verdict: APPROVED
Summary: No open findings. **[Certain]** Round 2 F1 fix is present in both sign-in forms: each invalid field links to shared error text through `aria-describedby`.

Findings:
- None.

Coverage: Read to end: `apps/api/cmd/bootstrap/main.go`, `apps/api/cmd/bootstrap/main_test.go`, `apps/api/cmd/seed/main.go`, `apps/api/cmd/seed/main_test.go`, `apps/api/cmd/seed/people.go`, `apps/api/cmd/seed/repository.go`, `apps/api/internal/modules/auth/service_bootstrap_test.go`, `apps/api/internal/modules/auth/service_second_factor.go`, `apps/api/internal/modules/auth/signin_hr_http_test.go`, `apps/api/internal/modules/auth/username.go`, `apps/api/internal/modules/auth/username_test.go`.
OWASP: Idempotency n/a (no qualifying mutation); race conditions not found (bootstrap serializes on system-role lock); N+1 not found (no per-row query). Checked, not found: OWASP-A01–A10, API1–API10.

Limitations: No tests or browser checks run, per instruction. Contrast, 320px reflow, and live service-worker behavior not verified.

## Slice 2-web

Verdict: APPROVED
Summary: Round-2 F1 is fixed in both sign-in forms: both invalid fields reference shared refusal text, then clear that reference when either field changes. No high or medium findings remain.

Findings:
- none

Coverage: Read to end: `AGENTS.md`; `docs/reviews/2026-12-31-sign-in-screens-code-r2.md`; `docs/modules/auth/ui.md`; `docs/DESIGN.md`; `docs/architecture/0023-change-between-web-apps.md`; `.agents/skills/frontend-dev-flow/references/rules.md`; all 19 requested slice files; `apps/employee-web/src/sw.js`. `owasp.md`: idempotency n/a (no S11 mutation); race conditions checked, none in slice; N+1 n/a (no per-row query or API call); OWASP-A01–A10 and API1–API10 checked, none found.
Limitations: No tests, browser/UAT, live screen-reader, contrast, or 320px/200% reflow checks run, per instruction.
