# DESIGN review, round 1: CSV import of work locations

Commit: 177b492 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium · Author: Claude Code ·
Containment: the reviewer worktree stayed clean at the commit

Verdict: REVISE, four medium findings.

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| DI-01 | medium | J11: the run has no status `running`, and the worker writes while it is `pending` | accepted: `running` in the model, the diagram, and the index |
| DI-02 | medium | S02: the upload stores a run and writes no audit entry | accepted: `location_import.uploaded` with counts only |
| DI-03 | medium | The clean-up needs the age of a run, and the model has no `created_at` | accepted: `created_at` and `updated_at` |
| DI-04 | medium | D12: a Group start with one busy Company has no defined answer, also for a second call | accepted: 202 with a state per Company; 409 only without a preview |

Limitations: static review; no test ran. The ASSUMPTION rows still wait for the user.
