# CODE review, round 5: sign-in screens

Reviewed commit: `508cf31` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
The change since round 4 (`d1237fe`): the own name in any script, and the meter after a refusal. This is the last round of the cap.

Verdict of the round: one finding, kept as an accepted low risk

## Slice 1-api

Verdict: REVISE
Summary: Case folding misses Greek final sigma. A password can contain own Greek name and pass BR16.

Findings:
- id: F1
  severity: medium
  rule: BR16
  path: apps/api/internal/modules/auth/password.go:220
  evidence: `strings.ToLower` does not equate Greek `σ` and `ς`. With own name `ΟΣ`, name normalizes to `οσ`; password `Kopi-ος-77a` keeps final `ς`, so `holdsName` misses it and accepts password.
  fix: Compare with Unicode case folding, including context-sensitive equivalents. Add regression case for uppercase Greek name and lowercase final-sigma password.

Coverage: Read to end: `AGENTS.md`; `docs/reviews/2026-12-31-sign-in-screens-code-r3.md`; `docs/modules/auth/ui.md`; `docs/DESIGN.md`; `docs/architecture/0023-change-between-web-apps.md`; `.agents/skills/backend-dev-flow/references/rules.md`; `apps/api/internal/modules/auth/password.go`; `apps/api/internal/modules/auth/password_test.go`. `owasp.md`: Idempotency n/a (password validation has no qualifying mutation); race conditions n/a (pure validation); N+1 n/a (no queries). Checked, not found: OWASP-A01–A06, A08–A10, API1, API3–API10. OWASP-A07 and API2: found F1.

Limitations: No tests run, per instruction. No browser or UAT checks; API slice contains no UI or service-worker changes.

**Disposition:** F1 is true, but its severity is low, not medium. It needs a name that is written in Greek letters and ends with a sigma. The password must still pass the length, the kinds of characters, the check of sequences, and the common list, and the limits of BR18 stand. The group has no such name today. The fix is `cases.Fold` of `golang.org/x/text` when one appears. The owner is told before the merge.

## Slice 2-web

Verdict: APPROVED
Summary: No high or medium findings. The refusal meter state and pending input guard match their tested behavior.

Findings:
- None.

Coverage: Read to end: `AGENTS.md`; `docs/reviews/2026-12-31-sign-in-screens-code-r3.md`; `docs/modules/auth/ui.md`; `docs/DESIGN.md`; `docs/architecture/0023-change-between-web-apps.md`; `.agents/skills/frontend-dev-flow/references/rules.md`; both requested `access-page` files; supporting form-error, password-field, and `apps/employee-web/src/sw.js`. `owasp.md`: Idempotency n/a (no S11 mutation); race conditions checked, none in slice; N+1 n/a (no per-row query or API call); OWASP-A01–A10 and API1–API10 checked, none found.

Limitations: No tests or browser checks run, per instruction. Contrast, 320px at 200% reflow, focus behavior, and live service-worker behavior not verified.

**Disposition:** no finding.
