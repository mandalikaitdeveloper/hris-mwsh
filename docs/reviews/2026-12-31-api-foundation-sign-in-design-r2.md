# Review: API foundation and sign-in, DESIGN, round 2

- Reviewed commit: `9aa48d2`
- Reviewer: Codex CLI 0.180.0, `gpt-6-luna`, effort medium, sandbox read-only
- Result: REVISE. Two medium

```text
Verdict: REVISE
Summary: Two medium issues remain: background reads extend employee sessions, and ADR 0015 still calls the Company-role policy an open decision.

Round 1 findings:
- F1: fixed - ADR 0022 defines `session` as documentation-only; the own-route guard never calls `Require`.
- F2: not fixed - ADR 0022 specifies policies, but ADR 0015:45 still calls the model a separate open decision.
- F3: fixed - Link issuance voids expired open links under the Account lock.
- F4: fixed - Flow lists audit entries for successful authentication changes.
- F5: fixed - `display_name` has a personal-data row.
- F6: fixed - AC36 covers case-insensitive email sign-in and duplicate rejection.

Findings:
- id: F1
  severity: medium
  rule: BR7
  path: docs/modules/auth/flow.md:136
  evidence: Every request moves idle time, but BR7 says background reads do not count as use (`docs/modules/auth/README.md:99`). Scenario: a background poll keeps an employee session alive past 30 days without user activity.
  fix: Define qualifying use and exclude background reads from idle-time updates.
- id: F2
  severity: medium
  rule: D16
  path: docs/architecture/0015-company-of-an-employee-session.md:45
  evidence: ADR 0015 still calls the HR Company-role policy a separate open decision, while ADR 0022:34-41 specifies its policies and grants. Implementers lack one consistent decision record.
  fix: Update ADR 0015 to refer to ADR 0022 as the resolved policy decision.

Coverage: Read to end: `AGENTS.md`, Round 1 review, `/tmp/api-foundation-sign-in/design-delta-r2.diff`, `docs/modules/auth/README.md`, `data.md`, `flow.md`, `api.md`, `docs/architecture/0022-sign-in-and-rights.md`, and `docs/architecture/0015-company-of-an-employee-session.md`.
Limitations: Static document review only. No application code exists; no tests or runtime behavior checked.
```

Dispositions: both accepted.

- F1: `flow.md` → Each request, step 1 now says which read moves the idle time. BR7 and S31 already excluded background reads.
- F2: ADR 0015 points to ADR 0022 for the model of the roles.
