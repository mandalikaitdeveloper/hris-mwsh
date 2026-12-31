# DESIGN review, round 1: sign-in screens

Reviewed commit: `5f6de83c250f012d134882989c04e7e754e2e7b6` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code

Verdict: REVISE
Summary: Four medium gaps remain: clickjacking defense, 429 feedback, and recovery paths after lost one-time answers. One low accessibility issue remains.

Findings:
- id: F1
  severity: medium
  rule: FS08
  path: .agents/skills/frontend-auth/SKILL.md:33-35
  evidence: Security headers list CSP with nonce but no `frame-ancestors` or equivalent anti-framing policy. An attacker can frame `/login` or `/access` and overlay misleading controls; CSRF checks do not stop framing.
  fix: Require `frame-ancestors 'none'` (or an explicit trusted-origin policy) in both apps’ CSP; verify on all auth pages.
- id: F2
  severity: medium
  rule: FU12
  path: docs/modules/auth/ui.md:223-244
  evidence: Sign-in forms map 429 responses at lines 289-291, and OpenAPI defines 429 for HR sign-in at `apps/api/openapi.json:1116`. Copy table has no rate-limit message. After repeated attempts, user gets no clear wait instruction.
  fix: Add `rate_limited` text and state to copy table, using retry timing only when API provides it.
- id: F3
  severity: medium
  rule: DS-M07
  path: docs/modules/auth/ui.md:264-265, 292, 294-295
  evidence: If link redemption succeeds but response is lost, retry returns 404 because link is single-use. UI maps that 404 to “Tautan ini tidak dapat dipakai lagi” and asks for a new HR link, although password may already be saved. The stated recovery text, “Coba masuk dengan kata sandi baru Anda dahulu,” is absent from the copy table.
  fix: Add an uncertain-result state that directs the person to try either sign-in page first; distinguish that state from expired or otherwise unusable links.
- id: F4
  severity: medium
  rule: BR5
  path: docs/modules/auth/ui.md:124-127, 294-295
  evidence: Setup confirmation returns recovery codes only once (`apps/api/openapi.json:434-447`; `apps/api/internal/modules/auth/service_second_factor.go:164-180`). If confirmation succeeds but its answer is lost, the factor is active and codes cannot be retrieved. Design sends the person to sign in, while replacement codes belong to the explicitly out-of-scope Account page.
  fix: Provide an in-scope recovery path after sign-in to issue and display replacement codes, or define a safe API recovery mechanism for this lost-answer case.
- id: F5
  severity: low
  rule: FU05
  path: docs/modules/auth/ui.md:228
  evidence: Password visibility button lists both “Tampilkan” and “Sembunyikan” but gives fixed `aria-label` “Tampilkan kata sandi.” After showing the password, a screen reader announces the wrong action.
  fix: Make accessible name follow current action, or let visible button text provide its accessible name.

Coverage: Read to end: `AGENTS.md`, `docs/product-context.md`, `docs/modules/auth/README.md`, `ui.md`, `flow.md`, `api.md`, ADRs `0023`, `0022`, `0019`, `0010`, `0005`, `docs/DESIGN.md`, frontend rules, PWA reference, frontend-auth skill, UX-writing reference; checked relevant OpenAPI and auth-module source. `owasp.md`: absent locally; README cites OWASP Cheat Sheets.
Limitations: `RTK.md` included by `AGENTS.md` is absent. Web apps are not built, so browser behavior is unverified. Lessons: none — read-only review.

**Disposition:**

- F1: accepted. `ui.md` → States names the header and its test (AB19). The example app already sends it; the skill text gets it with the docs task.
- F2: accepted. The copy table has the text of `rate_limited` and names the shared texts.
- F3: accepted. Two texts for the lost answer: at once, and for the 404 that follows it.
- F4: accepted. A small page `/recovery-codes` makes new codes (AC58). The API operation exists.
- F5: accepted. The accessible name follows the action.
