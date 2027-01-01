# CODE review, whole branch, round 1: Group setup

Reviewed commit: `95179a399d15cfc191bd8da15803e6e97c11c918`, base `f14700c` · Date: 2027-01-01 · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, four slices over the seams of the tracks · Author: Claude Code

| Slice | Verdict |
|---|---|
| 1: access from the menu to the API | APPROVED |
| 2: data, migrations, locks, seed, bootstrap | APPROVED |
| 3: docs against code, a test for each BR, AC, and AB | REVISE |
| 4: shared packages, employee-web, configuration | APPROVED |

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| 3-1 | medium | BR42 of `auth` is still "planned" | rejected: BR42 (change of a username) is a rule of the next job that the owner named on 2026-12-31, not of this one. "Planned" is its true state |
| 3-2 | medium | `file-upload/references/backend.md` says that its paths are planned | accepted: it now names the built example |

Slice 3 names a test for each BR, AC, and AB of `company` and `organization`.
