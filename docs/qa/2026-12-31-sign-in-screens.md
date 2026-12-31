# QA: sign-in screens

Date: 2026-12-31 · Branch: `feature/sign-in-screens` · Plan: `docs/plans/2026-12-31-sign-in-screens.md`
Modules: `docs/modules/auth/`
Tested commit: `508cf31` · Team mode: solo · QA holder: Owner
Result: PASS · Sign-off: Owner, 2026-12-31

## Environment

- API 3220, hr-web 3221, employee-web 3222, database `hris_core_dev_uat_sign_in`, Redis 8. Each Go test makes an own `hris_core_test_*` database
- Accounts: the invented people of `cmd/seed`: BUS (employee), SAW (HR of one Company and employee), RIK (HR of two Companies and employee), DEA (Group), RUH (system role)

## Black box

The cases, their results, and the findings are in `docs/uat/2026-12-31-sign-in-screens.md`.

| ID | AC | Type | Steps | Expected | Actual | Result | Evidence |
|---|---|---|---|---|---|---|---|
| BB1 | AC1, AC3 to AC8, AC27, AC29, AC30, AC42, AC43, AC46, AC56 to AC58 | main | Sign-in of both apps, second factor, codes | as the criteria | as expected | PASS | UAT runs 1, 3, 4 |
| BB2 | AC44, AC45 | main and refused | Access link | as the criteria | as expected | PASS | UAT runs 1, 3 |
| BB3 | AC11, AC49, AC50, AB15, AB16 | main and abuse | Change between the apps | as the criteria | as expected | PASS | UAT runs 1, 2 |
| BB4 | AC33 to AC35, AC47, AC48, AC51 to AC54, AB13, AB14, AB17 | end of a session, tabs, no network | as the criteria | as the criteria | as expected | PASS | UAT runs 1, 3, 4 |

## White box

| ID | BR / AC | Code location | Path or branch | Test that proves it | Result | Note |
|---|---|---|---|---|---|---|
| WB1 | FS01, FS12 | `apps/*/src/features/session/*.functions.ts` | the guard runs before the input | function tests of both apps | PASS | |
| WB2 | ADR 0023, AB15 | `packages/web-core`, `switch.server.ts` | a wrong or missing state | `switch.functions.test.ts` of both apps | PASS | |
| WB3 | BR21, AC27 | `apps/api/internal/modules/auth/username.go` | one, two, three words; taken; offensive; short | `username_test.go` | PASS | |
| WB6 | BR16, AC22 | `apps/api/internal/modules/auth/password.go` | kinds, sequences, keyboard, own name, common letters | `password_test.go`, `password_rules_http_test.go` | PASS | |
| WB7 | BR43, AC59 | `packages/web-core/src/password-strength.ts`, `access-page.tsx` | each level, each rule, a refusal of the API | `password-strength.test.ts`, `access-page.test.tsx` | PASS | |
| WB4 | FD13 | `packages/web-core/src/query-client.ts` | only a lost network repeats | `query-client.test.ts` | PASS | |
| WB5 | W1 | `packages/web-core/src/server-entry.ts` | a body above 64 KB, also chunked | `server-fn-fetch.test.ts`, probe of both built servers | PASS | |

## Security and code review

| Track | Evidence | High or medium open | Result |
|---|---|---|---|
| Security, both checklists | `docs/reviews/2026-12-31-sign-in-screens-security.md` | 0 | PASS |
| Code review by another model family | `docs/reviews/2026-12-31-sign-in-screens-code-r1.md`, `-r2.md` to `-r5.md` | 0 | PASS; the finding of round 5 is an accepted low risk (Q3) |

## Findings

| ID | Severity | Found in | Description | Owner position | Status |
|---|---|---|---|---|---|
| Q1 | low | review round 2 | Two tabs that open two Companies in the same second can store the older one as the last one | FE | known limit |
| Q2 | low | gates | Server route tests pass the 5 second limit of Vitest on a busy computer. The gate ran with 30 seconds | FE | open for the CI setup |
| Q3 | low | review round 5 | A password may hold an own name in Greek letters when only the form of the last sigma differs | BE | accepted risk |
| Q4 | medium | question of the owner | No load test yet: nobody knows how many people can sign in at once | BE | open, before the release of attendance |
| Q5 | low | question of the owner | A rate limit exists for sign-in, codes, links, and the password change, not for operations after the sign-in | BE | open, with the first data module |

## Sign-off

QA: Owner, 2026-12-31 · Black box (solo mode): Owner, 2026-12-31
