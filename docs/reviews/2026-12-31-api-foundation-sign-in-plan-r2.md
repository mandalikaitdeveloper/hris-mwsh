# Review: API foundation and sign-in, PLAN, round 2

- Reviewed commit: `b7be277`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. Two medium

```text
Verdict: REVISE
Summary: R1 findings fixed. T10–T14 still omit required HTTP checks for each operation, and T6 does not verify role cardinality constraints.

Findings:
- id: F1
  severity: medium
  rule: T02
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:36-40
  evidence: T02 requires every HTTP operation to test success, 401 without a session, 401 with the other audience, 403 without the key, and the main 4xx. These task verifications list selected scenarios but do not require those checks per operation. For example, a regression where `DELETE /hr/account/trusted-devices/{id}` accepts an employee session could pass the listed T12 checks.
  fix: Require T02’s applicable status and scope checks for each operation in T10–T14, including the named operation set each task covers.
- id: F2
  severity: medium
  rule: T02
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:32
  evidence: Auth data defines one role per Account per Company and one Group role per Account, enforced by primary keys in `account_company_roles` and `account_group_roles` (`docs/modules/auth/data.md:40-41`). T6 verification names AC2, AC3, AC36, policies, and grants, but no test that duplicate Company or Group role assignments fail. Duplicate assignments could therefore violate BR11 without failing listed checks.
  fix: Add schema tests for duplicate Company and Group role assignments to T6 verification.

Coverage: Read to end: `AGENTS.md`; `docs/reviews/2026-12-31-api-foundation-sign-in-plan-r1.md`; `/tmp/api-foundation-sign-in/plan-delta-r2.diff`; `docs/plans/2026-12-31-api-foundation-sign-in.md`; `docs/modules/auth/README.md`, `api.md`, `data.md`, `flow.md`; `docs/architecture/0015-company-of-an-employee-session.md`, `0022-sign-in-and-rights.md`; `.agents/skills/backend-dev-flow/references/bootstrap.md`, `rules.md`; `.agents/skills/feature-plan/references/plan-checks.md`.

Limitations: No application code exists; runtime behavior and tests could not be checked. `.env` not read.
```

Dispositions: both accepted.

- F1: note N9 asks the whole matrix of T02 for each operation of T10 to T14, and a test over the contract proves that no operation is missing.
- F2: T6 tests a second role in one Company and a second Group role.

New owner decision after this round: the system role (BR26 to BR28). It changes the design, so round 4 of the DESIGN review covers it.
