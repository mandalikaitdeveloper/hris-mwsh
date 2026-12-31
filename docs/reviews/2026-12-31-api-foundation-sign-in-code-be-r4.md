# CODE review, round 4: API foundation and sign-in

Reviewed commit: `dce49a7d3e1cae82c1b9b1ff764e263034ba972b` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only · Author: Claude Code
Target: the delta since `9825455`, documents only.

Verdict: APPROVED
Summary: Lesson L001 and D14 bullet match lock behavior in checked auth code. Caller permission keys follow request-scoped semantics in ADR 0010.

Findings:
- none

Coverage: Read to end: `/tmp/api-foundation-sign-in/code-delta-r4.diff`; `docs/reviews/2026-12-31-api-foundation-sign-in-code-be-r3.md`; `docs/lessons/L001-right-checked-before-the-lock.md`; `docs/lessons/README.md`; `.agents/skills/backend-dev-flow/references/rules/data.md`; `rules.md`; `apps/api/internal/modules/auth/service_hr_signin.go`; `service_ownsession.go`; `service_target.go`; `signin_role_race_test.go`. `owasp.md`: docs-only delta; no operation changed; integrity race guidance checked against code and test.
Limitations: Tests and runtime checks not run per instruction. `.env` not read.

**Disposition:** no finding. `check:lessons` failed at this commit for one long sentence, so round 5 reads the split.
