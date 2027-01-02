# CODE review, track be-geo, round 1: work locations

Commit: 872d73b4d857db2e518b3a18b8228e2100755027 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium, two slices ·
Builder: Claude Code, claude:sonnet

Verdict: slice 1 (code and the D18 exemption) APPROVED, slice 2 (tests) REVISE

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| F1 | medium | T13: `decode` in `geocode.go:165` reads bytes of another system, and no fuzz test covers it | accepted: a fuzz test with seeds for a valid answer, malformed JSON, `null`, a wrong shape, and boundary labels and coordinates |

Coverage of the reviewer: both diffs to the last line, ADR 0028, the plan notes N1 and N2, AB4 to AB6, BR7, BR9, and the security evidence.
Limitations: static review; the reviewer ran no test. The orchestrator ran the tests of both packages with `-race`, green.
