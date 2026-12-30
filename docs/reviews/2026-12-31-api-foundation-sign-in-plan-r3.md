# Review: API foundation and sign-in, PLAN, round 3

- Reviewed commit: `cef21c5`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. Two medium

```text
Verdict: REVISE  
Summary: R2 findings fixed. Two medium gaps remain: public-operation tests omit required 503 coverage, and N10 assigns pre-T1 script work outside plan ownership sequence.

Findings:
- id: F1
  severity: medium
  rule: S15
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:58-60
  evidence: N9 requires public operations to test success, uniform refusal, 422, and 429, but omits 503. `docs/modules/auth/api.md:6` requires every public operation to answer 503. If Redis is unavailable on a sign-in request, listed checks could pass without verifying fail-closed behavior.
  fix: Add 503 to N9’s public-operation matrix or explicitly require equivalent per-operation coverage from the shared middleware test.
- id: F2
  severity: medium
  rule: -
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:61-62
  evidence: N10 says this session fixes `scripts/` before T1. Ownership at lines 66-71 assigns script writes to the docs track after T15, and T16 is the task that includes `scripts/`. When execution begins, no assigned owner or task covers the required pre-T1 change.
  fix: Add an explicitly owned prerequisite task before T1, or revise the task ownership and sequence to authorize this change.

Coverage: Read to end: `AGENTS.md`; `docs/reviews/2026-12-31-api-foundation-sign-in-plan-r2.md`; `/tmp/api-foundation-sign-in/plan-delta-r3.diff`; `docs/plans/2026-12-31-api-foundation-sign-in.md`; `docs/modules/auth/README.md`, `api.md`, `data.md`, `flow.md`; `docs/architecture/0015-company-of-an-employee-session.md`, `0022-sign-in-and-rights.md`.

Limitations: No application code exists; runtime behavior and tests could not be checked. `.env` not read.
```

Dispositions: all accepted.

- F1: N9 asks 503 for each public operation.
- F2: T0 owns the change of the checker, before T1.
