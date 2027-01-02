# DESIGN review, round 1: work schedule

Commit: 49ad73d667b0cd7501fe90ef979466c939d35b77 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium, three slices · Author: Claude Code ·
Containment: the reviewer worktree stayed clean at the commit

Verdict: REVISE (each slice)

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| 1-F1 | medium | D19: the versions have a start and no end, so an overlap is possible | accepted: `valid_to` and `WITHOUT OVERLAPS` |
| 1-F2 | medium | D13: the row checks have no names | accepted: `data.md` → Named checks |
| 2-F1 | medium | D14: the erasure and a save can wait for each other | accepted: one order for both modules, Employees first, and the race tests |
| 3-F1 | medium | The import has no Elements table | accepted |
| 3-F2 | medium | `GET /hr/work-hours/{id}` has no consumer | accepted |
| 3-F3 | medium | The operations of the Group are one row | accepted: each operation has a row in both files |
| 3-F4 | medium | DS-A02: no keyboard model of the calendar | accepted |

Coverage: every file of the module, ADR 0032, the named parts of ADR 0009 and 0014, `privacy.md`, the design of the module `employee`, and the rules A, D, H, J, S, and DS. Limitations: static review.
