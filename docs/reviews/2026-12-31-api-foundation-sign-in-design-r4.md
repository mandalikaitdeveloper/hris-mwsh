# Review: API foundation and sign-in, DESIGN, round 4

- Reviewed commit: `cef21c5`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. Three medium, all on the new system role

```text
Verdict: REVISE  
Summary: Three medium findings remain: Company access rule conflicts with AC37, lock order can deadlock, and initial system-role assignment has no defined path.

Findings:
- id: F1
  severity: medium
  rule: BR26
  path: docs/modules/auth/flow.md:143
  evidence: Flow says missing Company-role row returns 404. AC37 says Rudi has no PT B role but must get all keys there. A system holder without a Company row could be refused before system rights apply.
  fix: State that the missing-row check applies only to non-system holders; keep inactive Companies refused.
- id: F2
  severity: medium
  rule: D14
  path: docs/modules/auth/flow.md:117
  evidence: Target access and role changes lock the Account first. Closing a system holder locks the system-role row first, then the Account (lines 134–135). Concurrent role removal and closure for the same holder can each hold one lock while waiting for the other.
  fix: Define one lock order for all operations that can change holder status or access, then apply it consistently.
- id: F3
  severity: medium
  rule: BR28
  path: docs/modules/auth/README.md:109
  evidence: Only a system holder can give the system role, and at least one active holder must always exist. Initial setup starts with no holder; no bootstrap path is specified, so no actor can make the first assignment.
  fix: Specify a constrained bootstrap path that creates the first active holder and cannot be used afterward.

Coverage: `AGENTS.md`; `/tmp/api-foundation-sign-in/design-delta-r4.diff`; `docs/modules/auth/README.md`, `data.md`, `flow.md`, `api.md`; `docs/architecture/0022-sign-in-and-rights.md`, `0015-company-of-an-employee-session.md`, `0008-company-context.md` — read to the end.

Limitations: No application or database implementation exists to inspect; no runtime or database checks performed.
```

Dispositions: all accepted.

- F1: `flow.md` → Each request, step 2 separates the system role from the others.
- F2: one lock order for the module: role row, Account row, the rest.
- F3: BR29, AC41, and `cmd/bootstrap`.
