# CODE review, track fe: the pages of the work locations

Base: b925f77 · Date: 2027-01-02 · Reviewer: Codex under Orca, `gpt-6-luna`, effort medium, four slices in parallel · Builder: claude:sonnet · Containment: each reviewer worktree stayed clean at its commit

| Round | Commit | Slice | Verdict |
|---|---|---|---|
| 1 | fded67a | contract, schema, server functions, queries (19 files) | APPROVED, one low |
| 1 | fded67a | form, region, searches, position, suggested address (16 files) | APPROVED, no finding |
| 1 | fded67a | list, pages, status actions, routes, menu (20 files) | REVISE, one medium |
| 1 | fded67a | shared components, start, policies, later changes of the map (18 files) | APPROVED, no finding |
| 2, delta | fd8ea20 | the fix of FC1 | APPROVED, no finding |

| ID | Severity | Rule | Finding | Disposition |
|---|---|---|---|---|
| FA1 | low | docs | `docs/modules/location/api.md` called `/places/at` planned | fixed in the merge |
| FC1 | medium | FU04 | The Group list showed the Locations of a Company while the failed lookup of its name stayed silent (`company-choice.tsx:18`) | fixed in `fd8ea20`, test first; the head of the form had the same hole and is fixed too |

Open outside this module: the filter of the people, the structure of the Group, and the copy of a structure also hide a failed lookup of a Company name. A separate `bugfix` covers them.
The unchanged part of the map has its own approved review. Limitations: static review; the orchestrator ran lint, type check, and the tests, green.
