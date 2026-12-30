# Review: API foundation and sign-in, PLAN, round 1

- Reviewed commit: `f94243c`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. Four medium

```text
Verdict: REVISE  
Summary: Plan reverses bootstrap dependency order, leaves own-account operations without explicit verification, and combines separate layers in T5. QA report also lacks an authorized owner.

Findings:
- id: F1
  severity: medium
  rule: -
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:28-31
  evidence: T2 request-side platform depends before T3 data-side platform and migrations. Bootstrap requires migrations first, then request-side platform (`bootstrap.md:12-15`). Executor builds against missing database foundations.
  fix: Make migration and required database setup precede request-side platform; align task dependencies with bootstrap order.
- id: F2
  severity: medium
  rule: T02
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:35-38
  evidence: API defines `POST /hr/account/recovery-codes` and `GET`/`DELETE /hr/account/trusted-devices` (`docs/modules/auth/api.md:21-23`). T9–T12 verification names no test for replacing recovery codes with a code, listing devices, or removing one. A wrong-code replacement or failed device revocation could pass listed checks.
  fix: Add named HTTP verification for all three operations, including wrong-code rejection and removal invalidating that device token.
- id: F3
  severity: medium
  rule: -
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:31
  evidence: T5 is labeled `migration` and requires only `backend-database`, but also creates `company` and `employee` module files and Auth queries/store. Plan rules separate layers and map module scaffolding to `backend-module` (`feature-plan/SKILL.md:96-104`; bootstrap order at `bootstrap.md:12-19`). Worker lacks required module-scaffold guidance, and one task spans migration, module setup, and query generation.
  fix: Split T5 by layer and add `backend-module` to module-scaffold task; keep each task’s files and verification scoped to that layer.
- id: F4
  severity: medium
  rule: -
  path: docs/plans/2026-12-31-api-foundation-sign-in.md:81
  evidence: Execution Context names `docs/qa/2026-12-31-api-foundation-sign-in.md`, but no task lists that path. Docs ownership permits only T14 paths, ledger, and review records (`:40,57-62`). No planned writer may create QA report.
  fix: Add QA report path to T14 and docs ownership, or assign it to an explicit authorized owner.

Coverage: Read to end: `AGENTS.md`; `docs/plans/2026-12-31-api-foundation-sign-in.md`; `docs/modules/auth/README.md`, `data.md`, `flow.md`, `api.md`; `docs/architecture/0022-sign-in-and-rights.md`, `0015-company-of-an-employee-session.md`; `.agents/skills/feature-plan/SKILL.md` and `references/plan-checks.md`; `.agents/skills/backend-dev-flow/SKILL.md`, `references/bootstrap.md`, `references/rules.md`, `references/app-and-state.md`; `.agents/skills/backend-auth/SKILL.md`; `docs/ai-development-flow.md` §§5–7.

Limitations: No application code exists, so runtime behavior and test commands could not be checked. Board was not rendered. `.env` not read.
```

Dispositions: all accepted.

- F1: T2 holds the role, the first migrations, and `cmd/migrate`, before each other platform part.
- F2: T11 and T12 name the tests of the recovery codes and of the trusted devices.
- F3: the tables (T6) and the module scaffold (T7) are two tasks, and T7 has `backend-module`.
- F4: T16 owns `docs/qa/`.
