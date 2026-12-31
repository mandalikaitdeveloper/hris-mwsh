# DESIGN review, round 2: sign-in screens

Reviewed commit: `afaab277e01605c8e97084a6ea0fdef630f1bd98` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code

Verdict: REVISE
Summary: [Certain] Four round 1 findings closed. Delta adds one medium issue: rate-limit copy promises fixed 15-minute wait, but API provides no retry time.

Findings:
- id: F1
  severity: medium
  rule: FU12
  path: docs/modules/auth/ui.md:247
  evidence: On 429, user is told to wait 15 minutes. API defines 15-minute rate-limit windows but returns no retry duration; a limit can expire sooner than 15 minutes after rejection.
  fix: Remove fixed wait time, or expose retry duration through API and use that value.

Coverage: Read to end: `AGENTS.md`, `docs/reviews/2026-12-31-sign-in-screens-design-r1.md`, `/tmp/sign-in-screens/d2.diff`, `docs/modules/auth/ui.md`, `README.md`, `docs/architecture/0023-change-between-web-apps.md`, `apps/api/openapi.json`, relevant auth module source.
Limitations: Web apps are not built; browser behavior remains unverified.

**Disposition:** F1 accepted. The text says "paling lama 15 menit": each window of the API ends 15 minutes after its first attempt at the latest
(`apps/api/internal/modules/auth/settings.go`), so the wait is never longer.
