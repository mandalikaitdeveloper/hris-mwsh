# PLAN review, round 1: CSV import of work locations

Commit: 177b492 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium · Author: Claude Code ·
Containment: the reviewer worktree stayed clean at the commit

Verdict: REVISE, two high findings and one medium.

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| PI-1 | high | S06: the web server refuses a body above 64 KB, and the plan names no way to open one function | accepted: N6 has an own entry of `hr-web` and a middleware that keeps 64 KB for each other request |
| PI-2 | high | S01, AB10: `organization` does not know the status of an Account, and `location` must not import `auth` | accepted: N5 passes `auth.AccountActive` through `internal/app`; T4 owns the path and the test |
| PI-3 | medium | G16: no Verification fails on a file above 500 lines | accepted in part: the rule scan of `backend-verify` already fails on it (`check-backend-rules.ts:243`); N1 now names it for each task |

Limitations: static review; no test ran.
