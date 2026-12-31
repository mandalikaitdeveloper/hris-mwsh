# Review: API foundation and sign-in, DESIGN, round 5

- Reviewed commit: `f061155`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. One medium. The cap of 5 is reached; the owner allowed more rounds until `APPROVED`

```text
Verdict: REVISE  
Summary: Three R4 findings are fixed. One medium gap remains: bootstrap depends on audit history to enforce one-time use, but design does not define durable role-grant history for that check.

Findings:
- id: F1
  severity: medium
  rule: BR29
  path: docs/modules/auth/flow.md:159-161
  evidence: Bootstrap rejects any Account that ever held the system role by checking the audit log. The audit action list at `docs/modules/auth/flow.md:99-107` names no role grant or revocation event. If role changes leave no durable, queryable event, then after all holders are gone the audit check can miss prior use and bootstrap can create another holder.
  fix: Define audit events for initial, API, and bootstrap grants or revocations, and specify how bootstrap checks them atomically under the role lock. Add a test that removes all holders after prior use, then confirms bootstrap fails.

Coverage: `AGENTS.md`, `CLAUDE.md`, `docs/product-context.md`, `docs/reviews/2026-12-31-api-foundation-sign-in-design-r4.md`, `/tmp/api-foundation-sign-in/design-delta-r5.diff`, `docs/modules/auth/README.md`, `data.md`, `flow.md`, `api.md`, `docs/architecture/0022-sign-in-and-rights.md`, `0015-company-of-an-employee-session.md`, `0008-company-context.md` — read to the end.

Limitations: No application or database implementation exists to inspect; no runtime or database checks performed.
```

Disposition:

- F1: accepted, with a simpler fix. `roles.first_held_at` is the durable mark, set once under the role lock. The audit log is no longer read.
