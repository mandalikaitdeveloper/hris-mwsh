# CODE review, round 1: the shared data table

Commit: `2ca17a2063c1b1f9f87666316fbfbe28b8b10799` · Base: `609729a` · Date: 2027-01-02 · Reviewer: Codex CLI under Orca, `gpt-6-luna`, effort medium, a new session per slice · Author: Claude Code

Verdict: REVISE. Twelve slices cover every file of the diff except the generated ones, the plan, and the review records.

| Slice | Target | Verdict |
|---|---|---|
| s1 | API platform | APPROVED |
| s2 | tests of the platform and of `company` | REVISE |
| s3 | module `auth` | APPROVED |
| s4 | tests of `auth` | REVISE |
| s5 | module `company` and the feature `company` | APPROVED |
| s6 | `DataTable` | REVISE |
| s7 | column panel, pins, drag, other shared parts | REVISE |
| s8 | tests of `packages/ui` | APPROVED |
| s9 | print, report buttons, routes, helpers | REVISE |
| s10 | features `account` and `organization` | APPROVED |
| s11 | tests of `hr-web` | APPROVED |
| s12 | docs, skills, check script | REVISE |

## Findings

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| s2-R1 | low | `report_test.go:170` | The audit test passes with two entries for one report | accepted: the test now counts the entries |
| s4-F1 | medium | `people_report_http_test.go:148` | No test sends 5 001 matching people through an operation (AC15) | accepted: `TestAReportOfTooManyPeopleNamesTheCount`. It fails when the cap is one higher |
| s6-1 | medium | `data-table-grid.tsx:100` | The identifier is fixed at the edge, and a column before it is not, so it covers that column during a sideways scroll | rejected as a fault: the design fixes only the checkbox, the identifier, and "Detail" (plan, "Fixed parts"). The cell is opaque and covers nothing before the scroll. Accepted for the text: a comment and `data-table.md` said that both stay in view |
| s7-F1 | low | `sortable.tsx:22` | No test drags | rejected: the test DOM has no layout, so a drag test measures zero boxes. "Naik" and "Turun" have tests, and the browser run S3 moved a row with the keyboard |
| s9-FU01 | high, in fact low | `print-page.tsx:117` | A raw `table` in an app | accepted: `PrintTable` in `packages/ui/src/components/print/`, the place that DS-P01 names. The rule script leaves out the folder `print`, so it was no hit |
| s9-FT08 | high, in fact low | `print-page.tsx:130` | Rows have the index as their key | rejected: a printed row has no id (`report.go`, `Table.Rows`), and the rows never change or move. The reason stands at the line |
| s12-F1 | low | `docs/modules/company/api.md:10` | "List, keyset" | accepted |
| s12-F2 | low | `0007-frontend-layout-and-state.md:38` | "cursor" in the URL state | accepted |
