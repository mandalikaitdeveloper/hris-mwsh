# DESIGN review, round 6 (delta): work locations

Commit: 1165f32 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium · Author: Claude Code ·
Containment: the reviewer worktree stayed clean at the commit

Verdict: REVISE. Scope: the region down to the village, the postal code, and the search of a region

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| D1 | medium | `api.md` does not say what a missing or null `village_code` means | accepted: no village, for `POST` and `PUT` |
| D2 | medium | FU04: the search of a region has no loading text | accepted: a row in the Copy table |
| D3 | medium | The plan still describes the province as the chosen field | accepted: the brief, the assumption, and the label of T5 |

Limitations: static review; no test ran. The reviewer checked the examples of AC18 to AC20 in the data file, but not the licences or the measurements.
