# CODE review, CSV import, track contract (T2 to T5, T10)

Base: bf08429 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium · Builder: claude:sonnet · Containment: each reviewer worktree stayed clean at its commit

| Round | Slice | Commit | Verdict |
|---|---|---|---|
| 1 | PA: tables, package `imports`, schedules, body limit, keys | cceee9a | REVISE, one medium |
| 1 | PB: upload, check of the rows, template, status, download | cceee9a | REVISE, one medium, rejected with evidence |
| 1 | PC: start, worker, write, right of the starter | cceee9a | APPROVED, no finding |
| 2, delta | both fixes | 2e21aa7 | APPROVED, no finding |

| ID | Severity | Finding | Disposition |
|---|---|---|---|
| PA1 | medium | `platform/imports/replace.go`: two uploads of one person at the same moment can leave two previews | fixed in `2584770`, race tests first |
| PB1 | medium | `service_import_sheet.go:54`: the unknown header names have no limit | rejected: `cutIgnored` in `platform/imports/runs.go` keeps 20 names of 60 characters, and the answer comes from the stored row. `2e21aa7` adds an HTTP test for both limits, proved by a mutant |

Coverage: all 62 files of the three slices to the last line. Limitations: static review; the orchestrator ran the tests with `-race` and the static gate, green.
