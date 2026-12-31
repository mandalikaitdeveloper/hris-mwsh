# Review: API foundation and sign-in, PLAN, round 4

- Reviewed commit: `f061155`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. One medium

```text
Verdict: REVISE  
Summary: Delta fixes both accepted R3 findings: N9 now includes Redis-down 503 coverage, and T0 owns checker work before T1. BR28 remains incomplete: plan excludes role operations and has no task or test for assigning or revoking the system role.

Findings:
- id: F1
  severity: medium
  rule: -
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:18
  evidence: BR28 requires system-role holders to grant and remove that role. Plan excludes role operations; T14 covers account closure and AB11/AB12 cover access boundaries and concurrent closure, while T15 bootstraps only the first holder. Scenario: after bootstrap, an owner needs to assign a second holder or revoke one, but no planned operation or test can do so; bootstrap then refuses because the role was held before.
  fix: Add an owned task and tests for system-role assignment and removal, including authorization, audit, and last-active-holder behavior.

Coverage: Read to end: `AGENTS.md` (394 lines); `docs/reviews/2026-12-31-api-foundation-sign-in-plan-r3.md` (33 lines); `/tmp/api-foundation-sign-in/plan-delta-r4.diff` (56 lines); `docs/plans/2026-12-31-api-foundation-sign-in.md` (103 lines); `docs/modules/auth/README.md` (249 lines), `api.md` (50 lines), `data.md` (91 lines), `flow.md` (177 lines).

Limitations: No application code exists; runtime behavior and tests could not be checked. `.env` not read.
```

Disposition:

- F1: accepted as a gap in the documents. The owner moved the operations to the module for roles. BR30 holds that part, and it blocks the first
  release.
