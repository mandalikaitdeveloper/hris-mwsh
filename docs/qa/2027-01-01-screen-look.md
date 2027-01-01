# QA: the look of hr-web, the chart, and the rights dialog

Date: 2027-01-01 · Branch: `feature/group-company-setup` · Plan: `docs/plans/2027-01-01-screen-look.md`
Modules: `docs/modules/organization/`, `docs/modules/company/`, `docs/modules/auth/`
Tested commit: `9397404` · Team mode: solo · QA holder: Owner
Result: PASS · Sign-off: Owner, 2027-01-01

The first part of this branch has its own report: `docs/qa/2027-01-01-group-setup.md`.

## Environment

As in `docs/uat/2027-01-01-screen-look.md`. The owner tries the same build on hr-web 3221 with the database `hris_core_dev_uat_try`.

## Black box

| ID | AC | Type | Steps | Expected | Actual | Result | Evidence |
|---|---|---|---|---|---|---|---|
| BB1 | L1 to L4 | main | menu, titles, lists, labels | the approved mock-up | as expected | PASS | UAT runs 1, 3 |
| BB2 | L5 to L9, L12, L13 | main and refused | chart, panels, positions | as the plan | as expected | PASS | UAT runs 2, 3 |
| BB3 | L10, L11, organization AC5, AC8, AC9, AC13, AC19 | main and refused | rights dialog, copy | as the criteria | as expected | PASS | UAT runs 3, 4 |
| BB4 | L14, organization AC11, AC15, AB5 | main and refused | Group roles in the chart | as the criteria | as expected | PASS | UAT run 3 |
| BB5 | company AC8 | main | logo on the final pages | the logo shows | 320 px in three places | PASS | UAT run 3 |

## White box

| ID | BR / AC | Code location | Path or branch | Test that proves it | Result | Note |
|---|---|---|---|---|---|---|
| WB1 | auth BR2, BR10, S05, S20 | module `auth` | a Group manager who is an Employee of one Company | six tests in `group_manager_http_test.go` | PASS | each seen red with its rule broken; `-race` |
| WB2 | organization BR9, BR19, D12 | `rights-editor.tsx`, `rights.ts` | five rules of the dialog | `rights-dialog.test.tsx`, `rights.test.ts` | PASS | each rule broken on purpose, each red |
| WB3 | L13 | `limit.ts`, `use-company-structures.ts` | at most 4 reads at once, one Company fails alone | `limit.test.ts`, `group-structure-page.test.tsx` | PASS | |
| WB4 | FS12 | `context-gate.tsx`, `navigation.ts` | either read right, neither | `navigation.test.tsx`, `organization.route.test.ts` | PASS | |

## Gates on the tested commit

| Gate | Result |
|---|---|
| Web tests: hr-web 976, employee-web 218, web-core 168, ui 171 | PASS, 1533 of 1533 |
| Go tests with `-race`: 22 packages on the same production code; `auth` again with the new tests | PASS |
| Lint, types, builds, greps, script tests, docs checks, `bun audit`, `govulncheck` | PASS |
| Page size | PASS, largest 275 KB of 300 KB |

## Security and code review

| Track | Evidence | High or medium open | Result |
|---|---|---|---|
| Design and plan | `docs/reviews/2027-01-01-screen-look-designplan-r1.md`, `-r2.md` | 0 | PASS |
| Code by another model family | `docs/reviews/2027-01-01-screen-look-code-r1.md`, `-r2.md`, `-r3.md` | 0 | PASS, one medium rejected with its proof |
| Frontend security checklist, in the building sessions | reports of T3, T4, T5, L14: no server function changed, no finding | 0 | PASS |

## Findings

| ID | Severity | Found in | Description | Owner position | Status |
|---|---|---|---|---|---|
| Q1 | medium | group setup QA | IDCloudHost was not probed: the keys of a test bucket are missing | BE | open, before the first deploy |
| Q2 | low | T4 | The chart of the Group shows at most 20 Companies, the limit of the choice in the API | BE | known limit |
| Q3 | low | UAT | The chart with more than 10 Companies was tested with component tests only | FE | known limit |
| Q4 | low | owner question | Where a Group admin without an employee record gets access when "Karyawan" replaces "Pengguna" | SA | for the design of the employee module |

## Sign-off

QA: Owner, 2027-01-01 · Black box (solo mode): Owner, 2027-01-01
