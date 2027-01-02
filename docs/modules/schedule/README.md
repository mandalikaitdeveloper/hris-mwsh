# Schedule

Status: planned
Plans: [2027-01-02-work-schedule](../../plans/2027-01-02-work-schedule.md)
Design: [ui.md](ui.md), [api.md](api.md), [data.md](data.md), [flow.md](flow.md), [ADR 0032](../../architecture/0032-shared-work-hours.md)
Apps: hr-web and employee-web · Modes in hr-web: company, and group (setup: shared Jam Kerja and the holiday list for every Company)

## Purpose

It says when and where each Employee works on each day. HR defines the working hours once, and a calendar holds the days that differ. Attendance, leave,
overtime, and payroll read the answer.

## Problem and impact

- **Problem:** the system knows who works in which Jabatan and at which Location, but not when. Nobody can say whether a person is late, absent, or on a day off.
- **Who has it:** HR, the heads of outlets who arrange shifts every week, and each Employee who asks for the own shift.
- **Outcome:** each Employee has one clear answer per day: work with hours and place, day off, or no schedule with the reason.
- **Success signal:** HR sets the hours of an office and of all outlets in one session. A head of an outlet repeats last week in at most 3 actions, and swaps two
  people of yesterday in one dialog. An Employee sees the own next 14 days on the phone.
- **Non-goals:** attendance itself, the check of the position, overtime, leave, pay on a holiday, a swap that an Employee requests, open shifts, automatic planning,
  a minimum number of people per shift, split shifts, and work at another Location for one day.
- **Affected:** `employee` (dated Jabatan, main Location, and employment), `location` (kind and zone), `organization` (Division tree), ADR 0014, the navigation of `employee-web`.

## Codebase findings

- Not found: a table, an operation, or a screen for working hours, shifts, or holidays.
- Depends on: the dated Jabatan, Locations, and employment of the module `employee`, which is being built on `feature/employee` (2027-01-02).
- Depends on: `locations.kind` and `locations.time_zone` of the module `location`, on `feature/work-location`.
- Reuse: `platform/localtime` (days and zones), `platform/geocode` as the example of a client for an outside service with a limit and an address check, River for the schedule.
- Exists: `employee-web` has a start page and no navigation yet (`docs/DESIGN.md` → Shell of `employee-web`, an open point).
- Constraint: a night shift belongs to the day on which it starts. ADR 0014 proposes it as its question 3.
- Practice: SAP, Workday, and Indonesian products keep the shift, its pattern, and the dated assignment apart, and let a value of one day win over a default
  (<https://dev.doc.workday.com/admin-guide/en-us/manage-workday/tenant-configuration/calendars-and-schedules/txw1611267081883.html>,
  <https://help.catapa.com/articles/cara-melakukan-pengaturan-roster-dengan-menggunakan-pola-shift-shift-pattern-c913366c-9e41-4346-858b-26975ecc2ad4>, read 2027-01-02).
- Practice: attendance belongs to the start date of the shift (<https://help.dimensi.id/artikel/pengaturan-shift>, read 2027-01-02).
- Practice: products differ about the past. One locks a shift with a submitted timesheet, another calculates again
  (<https://help.deputy.com/hc/en-au/articles/4689065653263-Can-I-lock-shifts-to-prevent-changes>, read 2027-01-02).
- Practice: checks of rest and weekly hours warn and do not block
  (<https://help.deputy.com/hc/en-au/articles/4658226793999-Set-up-stress-profiles-and-fatigue-management>, search extract, 2027-01-02).
- Measured 2027-01-02, against the joint decree for 2027 with 18 holidays and 8 days of cuti bersama: Nager.Date has all 18 holidays and no other day, and no cuti bersama
  (<https://date.nager.at/api/v3/PublicHolidays/2027/ID>, MIT, no key). A free Indonesian list misses 28 March and 26 December, holds all 8 days of cuti bersama, and names
  18 May wrongly (<https://github.com/guangrei/APIHariLibur_V2>, GPL-3.0). Two other free services have no data for 2027.
- Measured 2027-01-02: the public Indonesian holiday calendar of Google (iCal, no key, 63 KB) lists 24 public holidays for 2027. Without the 18 days of Nager.Date, exactly the 8 official days of
  cuti bersama are left. The same rule gives 8 days for 2026. Two of the eight names of 2027 do not say "Cuti Bersama". The terms of Google for this use were not read: the owner checks them
  before the first deploy.

## Weak points of the request

1. A past day that stays editable can hide a late arrival. The controls are an own right, a reason, the audit log, and the rule that nobody changes the own past day (BR19).
2. The recalculation of attendance is a promise until the module attendance exists. This module only offers the answer and a signal of each changed day.
3. Two outside sources can be wrong or disappear. The stored list, the confirmation of a changed day, and the manual entry cover that.
4. Five levels of a default are hard to follow. Each screen must name the level that gave the answer.
5. An official holiday that HR turns into a working day is still a holiday by law: nobody has to work, and work is overtime (UU 27/2026 Pasal 125, 116).

## Actors and permissions

The matrix is in [ui.md](ui.md#permission-matrix), and the rule for the two keys of a head in [api.md](api.md#rights).

| Actor | App | Mode | Can | Permission key | Row scope (S05) | Status |
|---|---|---|---|---|---|---|
| Group admin | hr-web | group: shared setup of every Company | Shared Jam Kerja, the default of each Company | `work_hours_setup:read`, `:write` | each Company | planned |
| Group admin | hr-web | group: one list for every Company | Holiday list, sync, confirm a change | `holiday_setup:read`, `:write` | the Group | planned |
| Company HR | hr-web | company | Own Jam Kerja and the defaults of each level | `work_hours:read`, `:write` | the active Company | planned |
| Company HR | hr-web | company | The holidays of the own Company | `holiday:read`, `:write` | the active Company | planned |
| Company HR | hr-web | company | Calendar of every Employee | `schedule:read`, `:write` | the active Company | planned |
| Head of an outlet | hr-web | company | Calendar of the Employees with the same main Location | `schedule:read_location`, `:write_location` | the own main Location | planned |
| Employee | employee-web | own rows | See the own schedule | session only | own rows | planned |

## Personal data

| Data | Purpose | Permission to see it | Kept for | Who receives it |
|---|---|---|---|---|
| The planned days, hours, and place of a person | planning of the work, later the judgment of attendance | `schedule:read`, `schedule:read_location`, own rows | as the Employee record: 10 years after the end | nobody outside |

The holiday services receive no data of a person or a Company: only the year and the address of the server.

## Legal sources

Read on 2027-01-02. This is no legal advice.

| Rule | Source | Confirmed by the owner |
|---|---|---|
| BR8: 7 hours a day for 6 days, or 8 hours for 5 days, and 40 hours a week | UU 27/2026 Pasal 115 ayat (2), <https://jdih.kemnaker.go.id/peraturan/baca_digital/3126>, official | 2027-01-02 |
| BR8: a break of at least 30 minutes after 4 hours, and 1 or 2 days of weekly rest | UU 27/2026 Pasal 118 ayat (2), same page | 2027-01-02 |
| BR25: no duty to work on an official holiday; work on it is overtime | UU 27/2026 Pasal 125, 116, same page | 2027-01-02 |
| BR24: 18 holidays and 8 days of cuti bersama in 2027 | Joint decree of three ministers, September 2026, <https://jdih.kemnaker.go.id/asset/data_puu/2026skb003.pdf>, official | 2027-01-02 |
| BR26: cuti bersama is optional for a private company | SE M/6/HK.04/XII/2024, <https://jdih.kemnaker.go.id/asset/data_puu/2024senaker006.pdf>, official | 2027-01-02 |

Not found in UU 27/2026 or PP 35/2021: a minimum rest between two shifts, and a notice before a change of a shift. So both are policy. For the leave module:
Pasal 118 ayat (6) says that cuti bersama no longer reduces the yearly leave, and the decree for 2027 still says that it does.

## Business rules

| ID | Rule | Enforced in | Status |
|---|---|---|---|
| BR1 | A Jam Kerja says how a person works. Its way is Jam Tetap, Shift, or Bebas | service, DB constraint | planned |
| BR2 | A Jam Kerja belongs to one Company, or is shared by every Company. Only the Group mode makes and changes a shared one; a Company uses it | service, policy | planned |
| BR3 | Jam Tetap has hours and a break for each weekday and repeats every 1 to 4 weeks from a Monday | service, DB constraint | planned |
| BR4 | Shift holds named shifts, each with start, end, break, and the mark "selesai besok". It gives no working day by itself: the calendar does | service | planned |
| BR5 | Bebas has working days and a daily target in hours and minutes, without a start and without a late status | service, DB constraint | planned |
| BR6 | Each working day is WFO or WFA. WFA means later: no check of the position | service | planned |
| BR7 | Jam Tetap and each shift have a tolerance in minutes, 0 at first. Attendance uses it later: a later arrival inside it moves the end of the work | service | planned |
| BR8 | Hours above the legal limit, a short break, or a week without a day off give a warning with the article. HR can save | service, form | planned |
| BR9 | A change of a Jam Kerja has a start date after today. Begun days keep the old hours | service, DB constraint | planned |
| BR10 | A default Jam Kerja can be set on the Company, a Division, a kind of Location, a Jabatan, and an Employee, each with a start date | DB constraint | planned |
| BR11 | The first level with a value wins: Employee, Jabatan, kind of the main Location, the nearest Division upward, Company | service | planned |
| BR12 | The levels follow the Jabatan, Location, and Division of that day. A new Employee and a later Jabatan get their hours without an action | service | planned |
| BR13 | The calendar holds at most one value per Employee and day: a shift, own hours, a day off, or WFO or WFA. It wins over the default | DB constraint | planned |
| BR14 | The answer for a day is work, day off, or no schedule with a reason, and it names the level that gave it. Outside the employment there is no schedule | service | planned |
| BR15 | A save of the calendar applies at once. There is no draft and no publishing | service | planned |
| BR16 | A night shift belongs to the day on which it starts | service | planned |
| BR17 | All hours are clock times in the zone of the main Location of that day | service | planned |
| BR18 | A day that has begun can change with a reason. Each changed day gives a signal, and attendance calculates it again in the same transaction, later | service | planned |
| BR19 | A change of the own day that has begun is a proposal with a reason. The old value stays until HR or the superior approves. A change of an own later day applies at once | service, DB constraint | planned |
| BR20 | A day inside a closed pay period cannot change. Until payroll exists, no period is closed | service | planned |
| BR21 | A head with the right for the own Location changes only Employees whose main Location on that day is the same as the own one | service | planned |
| BR22 | A swap exchanges the calendar values of two Employees of one Location on one day, or on two days, in one step. It also works for begun days, with a reason | service | planned |
| BR23 | A copy takes 1 to 4 weeks to later weeks. It writes only days that have not begun, makes the target equal to the source, and shows first what it adds and removes | service | planned |
| BR24 | The Group has one list of holidays and cuti bersama. A job reads two outside sources each week, and a button does it at once. The list is stored, so a failed source changes nothing | service, job | planned |
| BR25 | A new day from a source is added. A moved or missing day waits for the confirmation of a Group admin. A day that a person changed is never overwritten | service | planned |
| BR26 | A Company can move a holiday, turn it into a working day, add an own one, and decide for each cuti bersama. Until then, a cuti bersama is a working day there | service | planned |
| BR27 | The Group can also move or switch off a day for every Company. The decision of a Company wins for that Company | service | planned |
| BR28 | A change that takes an official holiday away warns with the article, and can be saved | service, form | planned |
| BR29 | A holiday is a day off for Jam Tetap and Bebas. A shift follows the calendar and ignores the holiday | service | planned |
| BR30 | Two shifts of one Employee that overlap are refused, also over midnight. Less rest between two shifts than the setting of the Company gives a warning; the setting starts with 11 hours | service | planned |
| BR31 | An Employee sees the own schedule from 7 days back to 14 days ahead: hours, place, holidays, and a mark on a day that changed in the last 7 days | service, employee-web | planned |
| BR33 | Every number of a Jam Kerja is data that HR changes: days, hours, break, tolerance, target, and the repeating weeks. A new form starts with a break of 45 minutes. Examples for an office and a store fill the form, and HR changes them | service, form | planned |
| BR34 | A Location can have opening hours per weekday. The calendar of a Location warns about opening hours without a planned person. The warning never stops a save | service | planned |
| BR35 | The person who approves a change of BR19 is not the person who asked. It is somebody with the right for the whole calendar, or a superior with the right for the Location. At most one open proposal exists per Employee and day | service, DB constraint | planned |
| BR36 | HR and a head can fill the calendar from a CSV file of one Company, with one row per Employee and day. Each row follows the rules of a save by hand. The import cannot start while one row is wrong, and it refuses a day that has begun | service | planned |
| BR32 | A Jam Kerja or a shift that is in use cannot be deleted. It becomes inactive and stays valid for the days that use it | DB constraint, service | planned |

## Acceptance criteria

PT A and PT B are Companies of one Group. Rina is a Group admin. Sari is HR of PT A. Dewi heads the outlet JKT-01 of PT A and works there. Budi and Tono work at JKT-01,
Ani at the outlet MKS-01 in Makassar. 2027-01-04 is a Monday. Today is 2027-01-13, if a row names no other day.

| ID | Rule | Given / when / then | Screen | Covered by |
|---|---|---|---|---|
| AC1 | BR1, BR3 | Given Jam Tetap 08.00 to 17.00, Monday to Friday, when Budi has it, then 2027-01-15 is work with these hours and 2027-01-16 is a day off | company | HTTP test |
| AC2 | BR2 | Given a shared Jam Kerja of Rina, then Sari can use it and gets 403 on a change; a Jam Kerja of PT B is 404 for Sari | both | HTTP test |
| AC3 | BR3 | Given two weeks from Monday 2027-01-04, Saturday works only in the first one, then 2027-01-09 and 2027-01-23 are work and 2027-01-16 is off; a start on a Tuesday is 422 | company | service test |
| AC4 | BR4 | Given Budi with the way Shift and an empty calendar, then the answer is "no schedule", with the reason that no shift is set | company | service test |
| AC5 | BR5 | Given Bebas with 7 hours 45 minutes, then the answer has the target and no hours | company | service test |
| AC6 | BR6 | Given a Jam Tetap with WFA on Thursday, then 2027-01-14 is WFA and 2027-01-15 WFO | company | service test |
| AC7 | BR7 | Given 09.00 to 17.45 with a tolerance of 60 minutes, then the answer holds 60; -1 and 241 are 422 | company | HTTP test |
| AC8 | BR8 | Given 8 hours on 6 days, then a warning names 48 hours and Pasal 115, and the save works; 8 hours on 5 days give none | company | service test |
| AC9 | BR9 | Given a change from 2027-01-14, then 2027-01-13 keeps the old hours; a start on 2027-01-13 is 422 | company | HTTP test |
| AC10 | BR10, BR11 | Given values on the Company, on the kind Outlet, and on "Outlet · Supervisor", then Budi as Staff gets the one of Outlet, a Supervisor the one of the Jabatan, and an own value of Budi wins | company | service test |
| AC11 | BR11 | Given a value on Operasional and none on its child Gudang, then a person of Gudang gets the one of Operasional | company | service test |
| AC12 | BR12 | Given Budi becomes Supervisor on 2027-02-01, then 2027-01-31 follows Staff and 2027-02-01 Supervisor, without a change of the schedule | company | service test |
| AC13 | BR13 | Given a shift for Budi on 2027-01-15, when Sari sets a day off, then only the day off exists; two parallel saves leave one value | company | HTTP test |
| AC14 | BR14 | Given Budi left on 2027-01-31, then 2027-02-01 has no schedule with this reason | company | service test |
| AC15 | BR15 | Given Dewi saves a shift for 2027-01-15, then Budi sees it with the next read | both apps | HTTP test |
| AC16 | BR16, BR17 | Given a shift 22.00 to 06.00 on 2027-01-15 in Makassar, then it is one day, 2027-01-15, and ends on 2027-01-16 at 06.00 WITA | company | service test |
| AC17 | BR18 | Given 2027-01-12 is over, when Dewi changes the shift of Budi with a reason, then it is saved with an audit entry and one signal for that day; without a reason 422 | company | HTTP test |
| AC18 | BR19, BR35 | Given Dewi has the right, when she changes her own 2027-01-12 with a reason, then the old shift stays and a proposal is open; after Sari approves, the new one is valid. Dewi cannot approve it: 403. Her own 2027-01-15 changes at once | company | HTTP test |
| AC19 | BR20 | Given a closed period with 2027-01-12, when somebody changes that day, then 409 | - | service test |
| AC20 | BR21 | Given Dewi, then she reads and changes Budi and Tono; Ani is 404 | company | HTTP test |
| AC21 | BR22 | Given Budi with Pagi and Tono with Malam on 2027-01-12, when Dewi swaps them with a reason, then both values changed or none; Budi with Ani is refused | company | HTTP test |
| AC22 | BR23 | Given the week of 2027-01-11 with 10 values, when Dewi copies it to 2027-01-18, then the preview shows 10 new ones and each removed one, and the copy gives an equal week | company | HTTP test |
| AC23 | BR24 | Given both sources answer, then the year 2027 holds 18 holidays and 8 cuti bersama; given a source fails, then the stored list stays and the page shows the last good time | group | job test |
| AC24 | BR25 | Given a source moves 2027-03-10 to 2027-03-11, then the list keeps 2027-03-10 until Rina confirms; a day that Rina changed stays | group | job test |
| AC25 | BR26, BR27 | Given 2027-01-05, when Sari moves it to 2027-01-04, then PT A is off on 2027-01-04 and works on 2027-01-05, and PT B is off on 2027-01-05. Here today is 2027-01-02 | both | HTTP test |
| AC26 | BR26 | Given cuti bersama on 2027-02-05 and no decision, then it is a working day; after Sari takes it, a day off | company | HTTP test |
| AC27 | BR28 | Given 2027-08-17, when Sari turns it into a working day, then a warning names Pasal 125 and the save works | company | HTTP test |
| AC28 | BR29 | Given 2027-08-17, then a person with Jam Tetap is off, and Budi with the shift Pagi works | company | service test |
| AC29 | BR30 | Given Malam until 06.00 on 2027-01-16, when Budi gets a shift from 05.00 on 2027-01-16, then refused; from 12.00 a warning about 6 hours of rest | company | HTTP test |
| AC30 | BR31 | Given Budi on the phone, then he sees 2027-01-06 to 2027-01-27, and a day that Dewi changed yesterday has a mark; the id of a colleague changes nothing | employee-web | HTTP test, UAT |
| AC32 | BR33, BR3, BR8 | Given the example "Kantor": Monday to Friday 09.00 to 17.45 with 45 minutes of break, and Saturday 09.00 to 13.00 without a break in week 1 and 09.00 to 15.30 with 45 minutes in week 2, then the weeks have 44 hours and 45 hours 45 minutes, and a warning names Pasal 115. HR can change each value | company | service test |
| AC33 | BR34 | Given JKT-01 is open from 10.00 to 22.00, with Budi 10.00 to 18.00 and nobody later, then the calendar of 2027-01-15 warns about 18.00 to 22.00; with Tono 14.00 to 22.00 no warning | company | service test |
| AC34 | BR35 | Given an open proposal of Dewi for 2027-01-12, when she sends a second one, then 409; two parallel decisions give one result | company | HTTP test |
| AC35 | BR36 | Given a file of Dewi with 60 rows for February and one row for Ani, then the preview names that row, a start is refused, and nothing is saved; after the fix 60 days are set. A row for 2027-01-12 is wrong | company | HTTP test, UAT |
| AC31 | BR32 | Given a shift that a day uses, when Sari deletes it, then 409; inactive, it cannot be chosen and the day keeps it | company | HTTP test |

## Abuse cases

| ID | Case | Attack | Expected result | Rule | Status |
|---|---|---|---|---|---|
| AB1 | Other Company | Sari sends the id of an Employee, a Jam Kerja, or a shift of PT B | 404 | S09 | planned |
| AB2 | Hide a late arrival | Dewi changes her own past shift, swaps herself into another one, or copies a week over it | A proposal that somebody else decides; the copy never writes a begun day | BR19, BR22, BR23 | planned |
| AB3 | Favor | Dewi moves the past shift of a friend again and again | Each change has a reason, the old and the new value, and the actor in the audit log | BR18, S02 | planned |
| AB4 | Race | Two people save the same Employee and day | One value; the other save is 409 `stale_version` | D12 | planned |
| AB5 | Race | A copy runs while somebody changes the target week | One order; no half week | D14 | planned |
| AB6 | False source | A source sends 400 holidays, a day of another year, or a huge body | Refused, the list stays | S23 | planned |
| AB7 | Sync flood | A person presses "Perbarui Sekarang" many times | 429 after the limit | S15 | planned |
| AB8 | Redirect | A source answers with a redirect to an internal address | No second request | S21 | planned |
| AB9 | Move of scope | An Employee moves away from JKT-01 on 2027-02-01 | Dewi changes the days before it, and gets 404 for the days from it | BR21 | planned |

## SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| S01, H08 | A calendar operation accepts one of two keys: for every Location, or for the own one | two roles do the same task with another scope; two sets of operations would be equal |
| S09, D16 | Five tables can have no Company | ADR 0032 |
| S05 | The own begun day needs a second person | user, BR19 |
| S11 | No `Idempotency-Key` for a save, a swap, a copy, or a decision | the version of each day, the fingerprint, and the status refuse a repeat |
| S14 | A reason for a begun day, a rejection, and nothing else | the change before the day is planning |
| D18, D19 | Versions and levels have a start date. A begun day keeps its hours | BR9 |
| D10, FD04 | The calendar is complete for one Location and week; the history is keyset | a grid needs all rows |
| D21 | `schedule_day_changes`: about 1 row per change, kept with the Employee record | `data.md` → Limits |
| S18 | The import has no own key | it does the same as a save by hand, with the same checks and scope; the file adds no person and no right |
| J02 | The sync is a job, also from the button | two outside services |
| S21, S23 | Both sources: checked host, no redirect, and a refused answer as a whole | `flow.md` → Holiday sync |

## Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | user |
| CV2 | Actors, app, Company scope | Clear | user; ADR 0008 |
| CV3 | Scope and non-goals | Clear | user |
| CV4 | Rules and examples | Clear | BR1 to BR36, AC1 to AC35 |
| CV5 | Data, lifecycle, delete strategy | Clear | BR9, BR32 |
| CV6 | States and transitions | Clear | No state of a roster (BR15); a day of a source waits for a confirmation (BR25); a proposal for the own day (BR19, BR35) |
| CV7 | UX flow and list mode | Clear | user; the navigation of `employee-web` is a choice of the design |
| CV8 | Edge, failure, and abuse cases | Clear | AB1 to AB9 |
| CV9 | Integrations and background work | Clear | BR24, BR25 |
| CV10 | Non-functional, privacy, compliance | Clear | Personal data; Legal sources |
| CV11 | Impact on modules and the contract | Clear | Problem and impact → Affected |
| CV12 | Terminology | Clear | Jam Kerja, Shift, Jadwal, Hari Libur, Cuti Bersama (user); the design adds them |
| CV13 | Completion signal | Clear | Acceptance criteria |

## Clarifications

### Session 2027-01-02

The owner confirmed the decisions of an earlier discussion (2026-12-29) as the base of this module. They are the first block.

- Q: which form have the hours and the calendar → A: one form "Jam Kerja" with Jam Tetap, Shift, or Bebas, and one calendar "Jadwal". No pattern, cycle, or roster with states (user)
- Q: when does a change of the calendar apply → A: at once, without publishing (user)
- Q: may a past day change → A: yes, with a reason, until the pay period is final. Attendance is calculated again (user)
- Q: how does a rotation work → A: by a copy of 1 to 4 weeks (user)
- Q: how are WFO and WFA set → A: per day in the Jam Kerja, and for one day in the calendar. WFA has no check of the position (user)
- Q: when is a person late → A: after the tolerance of the Jam Kerja. Example: 09.00 to 17.45 with 60 minutes; 09.40 moves the end to 18.25; 10.15 is 15 minutes late and ends at 18.45 (user).
  Attendance builds it
- Q: more than 40 hours a week → A: a warning, the save works (user)
- Q: what does a holiday do → A: a day off for Jam Tetap and Bebas; shifts go on (user)
- Q: who can share a Jam Kerja → A: it belongs to one Company or to every Company; only the Group changes a shared one (user)
- Q: which patterns of work exist → A: fixed hours, rotating shifts, rosters by hand, night shifts, WFA, and WFO (user)
- Q: who gets a schedule → A: a group, and one person can differ (user)
- Q: who arranges it → A: HR, and a head with the right for the own Location (user)
- Q: what else is in the first version → A: the own schedule in the employee app, a change of one day, a copy of the last week, and the swap (user)
- Q: who swaps → A: the head, also for a past day. No request by an Employee (user)
- Q: which level wins → A: Employee, Jabatan, kind of Location, Division, Company (user)
- Q: what about cuti bersama → A: each Company decides per day (user)
- Q: where do the holidays come from → A: from two outside sources, stored in the own database, with a sync. HR can move a day, for example 5 January to 4 January, or turn it into a working day (user)
- Q: who keeps the list → A: the Group; a Company adapts it (user)
- Q: when does the sync run → A: each week and by a button. A moved day waits for a confirmation (user)
- Q: may a head change the own schedule → A: yes. A day that has begun needs the approval of HR or the superior; a later day applies at once (user)
- Q: what is a cuti bersama without a decision → A: a working day. The page reminds HR from 30 days before (user)
- Q: which hours has the office → A: Monday to Friday 09.00 to 17.45 with 45 minutes of break and a tolerance until 10.00; Saturday 09.00 to 13.00 without a break, and 09.00 to 15.30 with 45 minutes, in turn every 2 weeks. All of it
  must stay easy to change (user). The owner was told that this is above 40 hours a week and 7 hours a day for 6 days
- Q: which hours has a store → A: open 10.00 to 22.00 every day, without a closed day; the people work in shifts (user)
- Q: who enters the shifts of a store → A: the head of the store or the team leader (user). Both are a Jabatan with the right for the own Location
- ASSUMPTION: the rest between two shifts starts with 11 hours, and each Company can change it → no number in the law; one Indonesian product uses it
- Q: how does a head enter the shifts → A: in the calendar, by a copy of weeks, and from a CSV file (user). It adds BR36 and AC35
- Q: how does the calendar look → A: a row per shift and a column per day, with the names in the cells (user)
- Q: how does a person move in the employee app → A: the start page has sections with the menus by category (user)
- ASSUMPTION: an import stops at a wrong row, as the import of Employees → a day that is left out would show a person as absent
- ASSUMPTION: the employee app shows a mark on a changed day, and sends no push → push notifications are an open decision of `AGENTS.md`
- ASSUMPTION: this module starts to build after the contract of `employee` is locked → it reads the dated Jabatan and Location

## Open questions

- Question 2 and 4 of ADR 0014: the zone of a person who travels, and the zone that `hr-web` shows — owner: user, blocks: attendance. This module uses the zone of the main Location

## Ready

Ready: 2027-01-02, user — the Definition of Ready holds (`feature-discovery` step 7). The user confirmed the legal sources. The answers about the own schedule, the office, and the store came
with it; they changed BR19 and added BR33 to BR35.
