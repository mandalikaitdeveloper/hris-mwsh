# CODE review, whole branch, round 3: the fixes of the QA findings

Range: `03e3aed..2ac1642` · Date: 2027-01-01 · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only, two slices · Author: Claude Code

| Slice | Verdict |
|---|---|
| 1: the parts that load later (toasts, sheets, dialogs, copy steps, skeletons) | REVISE |
| 2: the initials of a Company, the start of the route tests, docs | APPROVED |

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| T1 | medium | When the code of the toasts cannot load, a success message is lost without a word | accepted as a low risk, no change: each page loads this code right after its start and again at the next toast, the mutation before it needed the same network, and the page shows the new data. An error never uses a toast (DS-M01). It is Q6 of the QA report |
| 2-1 | low | A letter outside the basic Unicode plane gives half a character as an initial | rejected: no script of a Company name in Indonesia uses one, and the name stands beside the initials |
