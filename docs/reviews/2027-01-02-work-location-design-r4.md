# DESIGN review, round 4 (delta): work locations

Commit: dde7b79 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium · Author: Claude Code ·
Containment: the reviewer worktree stayed clean at the commit

Verdict: REVISE. D1 of round 3 is fixed

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| D2 | medium | The plan says that `be`, `fe`, and `fe-map` start together, but two machines own them | accepted as a clearer text: two machines can start from one commit, so the order was possible. The sentence now names the machine of each track and the wait of T16 and T12 |

Limitations: static review; no test ran. The shared table is not merged, so its behavior was not checked.
