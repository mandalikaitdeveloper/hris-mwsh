# QA: setup of the Group, the Companies, and the organization

Date: 2027-01-01 · Branch: `feature/group-company-setup` · Plan: `docs/plans/2026-12-31-group-setup.md`
Modules: `docs/modules/company/`, `docs/modules/organization/`, `docs/modules/auth/`
Tested commit: `d86ac32` · Team mode: solo · QA holder: Owner
Result: PASS · Sign-off: Owner, 2027-01-01

## Environment

- API 3220, worker, hr-web 3221, employee-web 3222 as production builds; MinIO 9000; Redis index 8
- Databases: `hris_core_dev_uat_group_setup` (7a and 7b, from empty), `hris_core_dev_uat_retest` (retest, from the seed). Each Go test makes an own `hris_core_test_*` database
- Accounts: the invented people of `cmd/seed` and of the run, listed in the UAT record

## Black box

The cases, their results, and the findings are in `docs/uat/2027-01-01-group-setup.md`.

| ID | AC | Type | Steps | Expected | Actual | Result | Evidence |
|---|---|---|---|---|---|---|---|
| BB1 | company AC1, AC2, AC4, AC5, AC7, AC8 | main and refused | Group name, Companies, logo, deactivation | as the criteria | as expected | PASS | UAT 7a |
| BB2 | organization AC1, AC2, AC4 to AC12, AC14 to AC17 | main and refused | structure, rights, copy, people, links | as the criteria | as expected | PASS | UAT 7a |
| BB3 | organization AB1, AB3, AB5, AB6, AB8 | abuse | other Company, own rights, system role, kept link | refused | refused | PASS | UAT 7a, 7b |
| BB4 | auth AC60; organization AC7, AC13, AC14, AC18, AB5 | main and abuse in the Group mode | as the criteria | as the criteria | as expected | PASS | UAT, retest |
| BB5 | organization AB7 | refused | as the criteria | refused | refused with its reason | PASS | UAT, run 4 |
| BB6 | organization AC19 | refused | as the criteria | refused | refused with its reason | PASS | UAT of the screen look, F5 |
| BB7 | company AC8 on the build of the QA fixes | main | upload of a logo | the logo shows | 320 px in three places | PASS | UAT of the screen look, F7 |

## White box

| ID | BR / AC | Code location | Path or branch | Test that proves it | Result | Note |
|---|---|---|---|---|---|---|
| WB1 | each BR, AC, and AB of both modules | `apps/api/internal/modules/{company,organization}` | – | named one by one in the review of the branch, slice 3 | PASS | |
| WB2 | S09, D16 | row level security, `db.InCompany`, `db.InCompanies` | a row of another Company | `TestARowOfAnotherCompanyIsNotFound`, `platform/db` | PASS | |
| WB3 | AB2 | the move of a Division | two moves at once | `TestTwoMovesAtOnceNeverFormACycle` | PASS | with `-race` |
| WB4 | company AC9 | `service_logo.go`, `platform/filestore` | the storage is off, a failed completion | `TestACompanyIsSavedWhileTheStorageIsOff`, `TestAFailedCompletionKeepsTheOldLogoAndCanBeRepeated` | PASS | not tried in the browser |
| WB5 | BR34, AC60 | `packages/web-core/src/start-context.ts` | a new browser, a lost Company, an allowed last one | `start-context.test.ts`, `start.functions.test.ts` | PASS | |

## Security and code review

| Track | Evidence | High or medium open | Result |
|---|---|---|---|
| Security, six records | `docs/reviews/2026-12-31-group-setup-*-security.md` | 0 | PASS |
| Code review by another model family, each track | `docs/reviews/2026-12-31-group-setup-code-*.md` | 0 | PASS |
| Code review of the whole branch | `docs/reviews/2026-12-31-group-setup-code-branch-r1.md`, `-r2.md`, `-r3.md` | 0 | PASS |

## Findings

| ID | Severity | Found in | Description | Owner position | Status |
|---|---|---|---|---|---|
| Q1 | low | gates | Two route tests of hr-web pass the 5 second limit of Vitest on a busy computer. Alone they pass | FE | fixed in `6aef600`: the first request loaded the route tree inside the limit of the test |
| Q2 | low | UAT fix | "PT Contoh (Persero)" without a logo has a bracket in its initials | FE | fixed in `9a9bade` |
| Q3 | low | gates | The largest page of hr-web had 296 KB of the 300 KB budget | FE | improved in `33cc41c` to `11236b7`: the largest has 275 KB after the rights page became a dialog |
| Q4 | medium | plan | The real storage provider was not probed; the tests ran against MinIO | BE | open, before the first deploy (ADR 0024) |
| Q5 | low | owner decision | The last context belongs to the browser. Two people in one browser share it | FE | accepted (BR34) |
| Q6 | low | review of the branch, round 3 | When the code of the toasts cannot load, one success message is lost. The page still shows the new data | FE | accepted risk |

## Sign-off

QA: Owner, 2027-01-01 · Black box (solo mode): Owner, 2027-01-01
