# CODE review, T3 and the rule scan, round 1: work locations

Commit: c5d9dc66fd2ad3fb583141613a2e372ab478248d · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium · Builders: claude:sonnet (T3),
claude:opus-5-6 (the scan)

Verdict: REVISE. The migration of T3 has no finding

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| R1-1 | medium | The scan lets `latitude` and `longitude` pass without a range `CHECK`, but the type table of D07 asks for one | accepted: a column passes only with its own range on the same line |

Limitations: static review; the reviewer ran no test. The orchestrator ran the migration tests and the static gate of CI, green.
