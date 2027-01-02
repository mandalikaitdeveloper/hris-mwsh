# Plan: work schedule

Date: 2027-01-02 · Branch: `feature/work-schedule` (flow §2.0) · Tier: Full
Modules: [schedule](../modules/schedule/README.md), with additions in `employee`, `organization`, `location`, and the permission platform · Apps: both

## Change brief

HR defines working hours once and gives them to a Company, a Division, a kind of Location, a Jabatan, or a person. Heads of outlets fill a weekly calendar of shifts, also for past days. Holidays come from
two outside sources. An Employee sees the own schedule on the phone.

- Rules and examples: [README](../modules/schedule/README.md), BR1 to BR36, AC1 to AC35, AB1 to AB9. Ready: 2027-01-02, user.
- Design: [ui.md](../modules/schedule/ui.md), [api.md](../modules/schedule/api.md), [data.md](../modules/schedule/data.md), [flow.md](../modules/schedule/flow.md). Decision:
  [ADR 0032](../architecture/0032-shared-work-hours.md).
- Non-goals: attendance, overtime, leave, a swap that an Employee requests, push notifications, automatic planning, split shifts, work at another Location for one day.
- **Order with the Employees:** T1 and T2 need nothing. T3 and T4 need only the tables of `feature/employee`, so this branch merged it at 4f047c9 (its T4) and they start at once. T5 starts when the
  tasks T5 to T7 of that branch are done, and this branch has merged them. T12 also needs its import.
- ASSUMPTION rows that the start bundle shows: each one of README → Clarifications, the limits of `data.md`, and the keyset list of the changes of a person.
- The promise "attendance follows a changed past day" is only prepared here: the module calls each listener in its transaction, and the first listener comes with attendance.

## Tasks

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T1 | contract | platform, client of the two holiday sources | `apps/api/internal/platform/holidayfeed/`, `apps/api/internal/app/config.go`, `apps/api/.env.example`, `turbo.json` | `backend-testing` | A03, C04, C07, S03, S04, S21, S23, T13 | tests of `holidayfeed` and `app` (fail first) | – |
| T2 | contract | platform, one of two keys | `apps/api/internal/platform/actor/`, `apps/api/internal/platform/permission/`, `apps/api/internal/app/contract_test.go`, `packages/api-client/scripts/`, `packages/web-core/src/`, `.agents/skills/backend-verify/scripts/` | `rbac`, `backend-testing`, `frontend-testing` | S01, S27, H08, FS01, FS12 | tests of `actor`, `permission`, and `app`; `bun test packages/api-client/scripts ./.agents/skills/backend-verify`; the tests of `web-core` (all fail first) | – |
| T3 | contract | migration | `apps/api/migrations/`: new files and their tests | `backend-database`, `backend-testing` | D01, D02, D07, D11, D13, D16, D19, D20, D21, S09 | tests of `migrations` (fail first); up, down, up on the track database | T1, T2 |
| T4 | contract | working hours, shifts, versions | `apps/api/internal/modules/schedule/`, `apps/api/internal/platform/permission/`, `apps/api/internal/app/`, `apps/api/sqlc.yaml` | `backend-module`, `rbac`, `backend-testing` | A01, A04, D12, D14, D19, E03, G16, H01, H08, S01, S02, S09, T10 | tests of `schedule`, `permission`, and `app` (fail first) | T3 |
| T5 | contract | facts of people and days, options | `apps/api/internal/modules/employee/`, `apps/api/internal/modules/organization/`, `apps/api/internal/modules/location/`, `apps/api/internal/app/` | `backend-endpoint`, `rbac`, `backend-testing` | A02, A03, D09, S09, S15, S27, T09 | tests of `employee`, `organization`, `location`, and `app` (fail first); the statement count is equal for 1 and 300 people | T4 |
| T6 | contract | levels, settings, opening hours, the answer of a day | `apps/api/internal/modules/schedule/`, `apps/api/internal/modules/organization/` | `backend-endpoint`, `backend-testing` | D09, D12, D14, D18, D19, S01, S02, S09, T09, T14 | tests of `schedule` (fail first) | T5 |
| T7 | contract | holidays of the Group and of a Company, sync | `apps/api/internal/modules/schedule/`, `apps/api/internal/app/`, `apps/api/cmd/worker/` | `backend-endpoint`, `backend-jobs`, `backend-testing` | D12, D13, H01, J01, J02, J03, J09, J11, S01, S02, S15, S21, S23 | tests of `schedule`, `app`, and `worker` (fail first) | T6 |
| T8 | contract | calendar: read, save, history, listeners | `apps/api/internal/modules/schedule/`, `apps/api/internal/app/` | `backend-endpoint`, `backend-testing` | A06, D09, D12, D14, D18, H09, S01, S02, S05, S09, S14, T07, T09, T14 | tests of `schedule` and `app` (fail first) | T7 |
| T9 | contract | proposals and swap | `apps/api/internal/modules/schedule/` | `backend-endpoint`, `backend-testing` | D12, D13, D14, S01, S02, S05, S14, T07 | tests of `schedule` (fail first) | T8 |
| T10 | contract | copy of weeks | `apps/api/internal/modules/schedule/` | `backend-endpoint`, `backend-testing` | D09, D12, D14, S01, S02, T07, T09 | tests of `schedule` (fail first) | T9 |
| T11 | contract | own schedule, erasure | `apps/api/internal/modules/schedule/`, `apps/api/internal/modules/employee/`, `apps/api/internal/app/` | `backend-endpoint`, `backend-testing` | A06, D11, H01, S02, S05, S20, T02 | tests of `schedule`, `employee`, and `app` (fail first) | T10 |
| T12 | contract | import | `apps/api/internal/modules/schedule/`, `apps/api/internal/platform/imports/`, `apps/api/internal/app/` | `import-pipeline`, `backend-jobs`, `backend-testing` | D09, J02, J03, J04, J11, S01, S02, S06, S09, S18, S19, S28, T07 | tests of `schedule` and `imports` (fail first); the statement count is equal for 20 and 10 000 rows | T11 |
| T13 | contract | openapi | `apps/api/openapi.json` | `frontend-api-client` | H01, H06, H07 | `bun turbo run openapi --filter=@hris/api`; `bun turbo run check --filter=...@hris/api`; only additions | T12 |
| T14 | be | races, isolation, size of the calendar | `apps/api/internal/modules/schedule/`: tests only | `backend-testing` | D12, D14, S09, T07, T09, T10, T11 | `go -C apps/api test -race ./internal/modules/schedule/...`; the time of a calendar with 2 000 Employees in the Company | T13 |
| T15 | be | seed | `apps/api/cmd/seed/` | `backend-database`, `backend-testing` | S02, S04, S28 | tests of `seed` (fail first) | T13 |
| T16 | fe | `hr-web`: schema, labels, server functions, queries | `apps/hr-web/src/features/schedule/`, `apps/hr-web/test/mock-api.ts` | `frontend-api-client`, `frontend-testing` | FA02, FA06, FD04, FF02, FS01, FS11, FS12, FQ04, FQ07 | tests of the feature (fail first) | T13 |
| T17 | fe | `hr-web`: Jam Kerja and levels, both modes, menu | `apps/hr-web/src/features/schedule/`, `apps/hr-web/src/app/(app)/c/$companyId/work-hours/`, `apps/hr-web/src/app/(app)/group/work-hours/`, `apps/hr-web/src/components/layout/` | `frontend-design`, `frontend-route`, `frontend-forms`, `frontend-ui`, `rbac`, `frontend-testing` | FA01, FD10, FD11, FF02, FF06, FS12, FU01, FU05 | tests of the feature and the menu (fail first); `visual: each way, both modes` | T16 |
| T18 | fe | `hr-web`: holidays, both modes | `apps/hr-web/src/features/schedule/`, `apps/hr-web/src/app/(app)/c/$companyId/holidays/`, `apps/hr-web/src/app/(app)/group/holidays/` | `frontend-design`, `frontend-route`, `frontend-forms`, `frontend-ui`, `live-updates`, `frontend-testing` | FA01, FD10, FF06, FS12, FU05 | tests of the feature (fail first); `visual: list, each decision, waiting change` | T17 |
| T19 | fe | `hr-web`: calendar, day, person | `apps/hr-web/src/features/schedule/`, `apps/hr-web/src/app/(app)/c/$companyId/schedule/` | `frontend-design`, `frontend-route`, `frontend-forms`, `frontend-ui`, `frontend-testing` | FA01, FD04, FD10, FD11, FF06, FS11, FU01, FU05 | tests of the feature (fail first), with the keyboard model; `visual: outlet, office, 300 people` | T18 |
| T20 | fe | `hr-web`: swap, copy, approval | the folders of T19 | `frontend-design`, `frontend-forms`, `frontend-ui`, `frontend-testing` | FD10, FF06, FF08, FS12, FU05 | tests of the feature (fail first); `visual: each sheet` | T19 |
| T21 | fe | `hr-web`: import wizard | the folders of T19 | `import-pipeline`, `frontend-ui`, `frontend-testing` | FA10, FD10, FS01, FS12, FU05 | tests of the feature (fail first); `visual: each step` | T20 |
| T22 | fe | `employee-web`: start page with sections, own schedule | `apps/employee-web/src/features/schedule/`, `apps/employee-web/src/app/(app)/`, `apps/employee-web/src/components/layout/` | `frontend-design`, `frontend-api-client`, `frontend-route`, `frontend-ui`, `frontend-testing` | FA01, FA02, FD05, FS01, FS12, FU01, FU05 | tests of the feature (fail first); `visual: 360 and 390 px, no network` | T21 |
| T23 | docs | docs | `docs/modules/`, `docs/prd/README.md`, `docs/product-context.md`, `docs/architecture/`, `docs/DESIGN.md`, `docs/conventions/privacy.md`, `docs/conventions/operations.md`, `AGENTS.md`, `.agents/skills/rbac/`, `docs/uat/` | `module-documentation` | – | `bun run check:refs`, `bun run check:workflow`, `bun run check:skills`; status `implemented`; before the last CODE review | T14, T15, T22 |

Notes:

- N1, sources (T1): one package with two functions, one per source, and typed results. Both addresses are settings with a checked host. The tests use a local server and saved answers of 2026 and 2027, and prove
  18 and 8 days for 2027. No test calls a public service.
- N2, two keys (T2): `x-permission` becomes a text or a list. `actor.RequireAny(keys…)` passes with one of them and says which ones the actor holds. The generator of the client, the gate of the server
  functions, the contract test, and the rule scan learn the list. An operation with one key does not change.
- N3, migration (T3): ADR 0032 names five tables with a null Company. `schema_test.go` lists them as an exception with the reason. The constraint trigger has a test per pointing table.
- N4, answer of a day (T6): one pure function takes the facts and gives the answer, so each rule has a fast test. The reads are one statement per table, for any number of people and days.
- N5, listeners (T8): `Deps` of the module holds a list of functions with the transaction, the Company, and the changed pairs, and one function that says whether a day is closed. `internal/app` passes none now. A test passes
  one that fails and proves that the save then stores nothing.
- N6, lock order: `flow.md` → Locks. T8 to T10 each prove it with the race tests that it names.
- N7, size (T14): a calendar of 300 people and 7 days in a Company with 2 000 Employees answers in less than 500 ms on this machine. Above it, the orchestrator decides.
- N8, file size (G16): one file per subject in the module, for example `service_answer.go`, `service_calendar.go`, `service_copy.go`, `service_holidays.go`.
- N9, migration numbers: the files take times from 20270103000000 on, because `feature/employee` still adds files of 2027-01-02.
- N10, `check:refs`: the folders that do not exist yet go into `scripts/planned-paths.json` with the approval, because the plan gate closes `scripts/` before it.
- N11, `Verification`: "tests of X" means the commands of note N14 in the plan of the Employee record: `go -C apps/api test` with the folder of the module, platform package, or command, `bunx vitest run` with the folder of
  the feature in its app.
- N13, findings of T1 and T2 (2027-01-02):
  - T4 lets `permission_test.go` accept the levels of `schedule:read_location` and `schedule:write_location`.
  - T7: two holidays can share a date, so the unique rule counts per date, kind, and key; `data.md` follows it. The button answers 503 before it makes a job when a source is off. A calendar day that is "belum pasti" can show an old
    date as cuti bersama after Nager.Date moved it, so a changed day always waits for the confirmation.
  - `holidayfeed/call.go` repeats the address check of `platform/geocode`. After the merge of the Locations, T7 moves it into one shared package, and both use it.
  - T23 also updates `rules.md`, `rules/api.md`, and `rules/security.md` of `backend-dev-flow`, which describe one key only.
- N14, finding of T3: `work_hours_defaults` points at Divisions and Jabatan, so T6 lets `organization` answer `in_use` when one of them is deleted. `apps/api/internal/modules/organization/` joins the files of T6.
- N12, the source of cuti bersama: the owner reads the terms of the public calendar before the first deploy. Without the setting the source is off, and HR enters these days by hand.

## Proof of each rule

The names are binding: the security gate looks for them.

| Rule | Test | Task |
|---|---|---|
| BR1, BR3, BR4, BR5, BR6, AC1, AC3, AC4, AC5, AC6 | `TestAFixedWeekGivesItsDays`, `TestWeeksRepeatFromAMonday`, `TestAShiftPersonHasNoDayWithoutAValue`, `TestFreeHoursHaveATargetOnly`, `TestThePlaceFollowsTheWeekday` | T4, T6 |
| BR2, AC2, AB1 | `TestACompanyUsesAndNeverChangesASharedJamKerja`, `TestAJamKerjaOfAnotherCompanyIsNotFound`, `TestThePointerToAnotherCompanyIsRefused` | T3, T4 |
| BR7, BR8, BR33, AC7, AC8, AC32 | `TestTheToleranceHasItsBounds`, `TestTheExampleOfTheOfficeWarnsAndSaves` | T4 |
| BR9, AC9 | `TestAChangeStartsAfterToday` | T4 |
| BR10, BR11, BR12, AC10, AC11, AC12 | `TestTheFirstLevelWithAValueWins`, `TestTheNearestDivisionUpwardCounts`, `TestALaterJabatanBringsItsHours` | T6 |
| BR13, AC13, AB4, H09 | `TestADayHoldsOneValue`, `TestParallelSavesLeaveOneValue`, `TestARefusedDayDoesNotStopTheOthers`, `TestMoreThan100DaysAreRefused` | T8 |
| BR14, AC14 | `TestTheAnswerNamesItsReasonAndLevel` | T6 |
| BR15, AC15 | `TestASaveShowsInTheOwnScheduleAtOnce` | T11 |
| BR16, BR17, AC16 | `TestANightShiftBelongsToItsStartInTheZoneOfTheLocation` | T6 |
| BR18, AC17, AB3 | `TestABegunDayNeedsAReasonAndTellsTheListeners`, `TestAFailedListenerStoresNothing` | T8 |
| BR19, BR35, AC18, AC34, AB2 | `TestTheOwnBegunDayBecomesAProposal`, `TestNobodyDecidesOnTheOwnProposal`, `TestParallelDecisionsOnAProposalGiveOneResult`, `TestASwapWithTheOwnBegunDayIsAProposal` | T9 |
| BR20, AC19 | `TestAClosedDayCannotChange` | T8 |
| BR21, AC20, AB9 | `TestAHeadReachesOnlyTheOwnLocationOfThatDay` | T8 |
| BR22, AC21 | `TestASwapChangesBothOrNone`, `TestOppositeSwapsDoNotBlockEachOther` | T9 |
| BR23, AC22, AB5 | `TestACopyGivesAnEqualWeek`, `TestACopyLeavesBegunDays`, `TestAChangedSourceStopsTheCopy` | T10 |
| BR24, BR25, AC23, AC24, AB6, AB7, AB8 | `TestTheYear2027Has18HolidaysAnd8JointLeaveDays`, `TestAFailedSourceKeepsTheList`, `TestAMovedDayWaits`, `TestAnEditedDayIsNeverOverwritten`, `TestAFalseAnswerIsRefusedAsAWhole`, `TestTooManySyncsAreRefused`, `TestTheClientFollowsNoRedirect` | T1, T7 |
| BR26, BR27, BR28, AC25, AC26, AC27 | `TestACompanyMovesAHolidayForItselfOnly`, `TestAnUndecidedJointLeaveDayIsWork`, `TestAnOfficialHolidayAsWorkWarns`, `TestTheDecisionOfTheCompanyWins` | T7 |
| BR29, AC28 | `TestAShiftIgnoresAHoliday` | T6 |
| BR30, AC29 | `TestOverlappingShiftsAreRefusedOverMidnight`, `TestAShortRestWarns` | T8 |
| BR31, AC30 | `TestTheOwnScheduleShowsTheOwnDaysOnly`; "marks a changed day" in `my-schedule.test.tsx` | T11, T22 |
| BR32, AC31 | `TestAUsedShiftCannotBeDeleted`, `TestAnInactiveShiftStaysOnItsDays` | T4, T8 |
| BR34, AC33 | `TestOpeningHoursWithoutAPersonWarn` | T8 |
| BR36, AC35 | `TestAScheduleFileWithAWrongRowCannotStart`, `TestAFileFollowsTheScopeOfTheHead` | T12 |
| 401, 403, audit | `TestEachScheduleOperationChecksItsAccess`, `TestEachScheduleChangeWritesOneEntry` | T4 to T12 |
| Each screen | one `*.test.tsx` beside each component: `calendar`, `day-sheet`, `swap-sheet`, `copy-sheet`, `proposals`, `work-hours-form`, `levels`, `holidays`, `import-wizard`, `start-page`, `my-schedule` | T17 to T22 |

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| contract | claude:opus | `feature/work-schedule`; T1 and T2 in own worktrees beside each other | `apps/api/`, `turbo.json`, `packages/api-client/scripts/`, `packages/web-core/src/`, `.agents/skills/backend-verify/scripts/` | `apps/hr-web/`, `apps/employee-web/` |
| be | claude:sonnet | `feature/work-schedule-be` | `apps/api/` | the web apps, `packages/` |
| fe (`hr-web`, then `employee-web`) | claude:sonnet | `feature/work-schedule-fe` | `apps/hr-web/`, `apps/employee-web/` | `apps/api/`, `packages/` |
| docs | orchestrator | `feature/work-schedule`, after the tracks merge | `docs/`, `AGENTS.md`, `.agents/` without the folder of `contract`, `scripts/planned-paths.json` | `apps/`, `packages/` |

`contract` and `be` never run at the same time. T1 and T2 share no file.

## Execution Context

- Execution mode: 1 (full execution). Design and plan approved by the user on 2027-01-02, with every ASSUMPTION row, ADR 0032, and the limits. The start page of the employee app has no fixed menu at the bottom (user)
- Session environment: Env: local-dev · Harness: orca 1.4.329 · Session: claude:opus-5-6
- Transport: orca
- Orchestrator: claude:opus-5-6 (this session)
- Doc author: claude:opus-5-6 (this session)
- Doc reviewer: codex:gpt-6-luna medium
- Main executor (contract): claude:opus (user, 2027-01-02)
- Parallel executors: be = claude:sonnet, fe (both apps) = claude:sonnet (user, 2027-01-02)
- Code reviewer: codex:gpt-6-luna medium
- Review cap: 5
- Finish: push, draft PR, and CI check; the merge into `dev` waits for the user
- Push: the plan branch after each finished stage (user)
- GitHub tracking: yes, in an own milestone (user)
- UAT: runs (live Orca browser, Claude Haiku, effort high): `hr-web` on a desktop, `employee-web` on a phone viewport
- Team mode: solo
- Positions: the owner holds each one. This machine works up to the contract lock (T1 to T13). Another machine does `be` and `fe` (user, 2027-01-02)
- QA report: `PENDING`
- Contract SHA: `PENDING`
- Fork SHA (track worktrees start here): `PENDING`
- Base commit: b62e0eb3d885f683b94ce21c6e8a1f0a4d9df5fa for T1 and T2; from T3 on, the merge of `feature/employee` at 4f047c9
- Environment per track: contract uses the database `hris_core_work_schedule` and the Redis index 8; fe uses ports of its own machine. `PENDING`, checked before each launch

## GitHub

- Milestone: #3
- Issues: contract #19, be #20, fe #21, docs #22
- Branch cleanup: auto-delete (repo default)

## Ledger

Format and writer: `docs/ai-development-flow.md` §7.

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| review-DESIGN | – | codex:gpt-6-luna | 49ad73d → ab77ae0 | Orca worker, three slices, then deltas | r1–r3 APPROVED ab77ae0 | `docs/reviews/2027-01-02-work-schedule-design-r1.md`, `docs/reviews/2027-01-02-work-schedule-design-r2.md`, `docs/reviews/2027-01-02-work-schedule-design-r3.md` |
| review-PLAN | – | codex:gpt-6-luna | 3e6d4f3 → 08ccd62 | Orca worker, delta of round 2 | r1–r2 APPROVED 08ccd62 | `docs/reviews/2027-01-02-work-schedule-plan-r1.md`, `docs/reviews/2027-01-02-work-schedule-plan-r2.md` |
| task | T1 | claude:opus | 9e0b37f → 5b4016b | tests of `holidayfeed` and `app` with -race | 0 | 18 and 8 days for 2027; 31 broken guards red; the orchestrator ran the tests again |
| task | T2 | claude:opus | 9e0b37f → 2957200 | tests of `actor`, `permission`, `app`, `api-client`, `web-core`, and the rule scan | 0 | no diff of `openapi.json`; merged, tests run again |
| task | T3 | claude:opus | b3ad283 → 7d315dd | tests of `migrations` with -race; up, down to 20270102010008, up on `hris_core_work_schedule` | 0 | 15 broken forms red; the orchestrator ran the round trip: 7 down, no table of the schedule left, 7 up |

## Record

UAT: `PENDING`
UAT sign-off: `PENDING`
