# Schedule — Flows

Status of every flow: planned.

## Save of the calendar

```mermaid
sequenceDiagram
    actor D as Head or HR
    participant W as hr-web server
    participant S as schedule
    participant E as employee
    D->>W: value for people and days, reason
    W->>S: PUT days
    S->>E: employment, Jabatan, and Locations of these people and days
    S->>S: right for each pair, lock the people, compare the versions
    S->>S: begun day of the actor becomes a proposal
    S->>S: overlap check per pair, write the pairs that pass, history, audit
    S->>S: tell each listener the changed days
    S-->>D: one result per pair, warnings
```

- All steps are one transaction. A pair that a rule refuses is left out with its reason, and the others are stored (H09). A failed listener or a technical error stores nothing. Warnings are computed after the write and never stop it.
- A listener is a function that `internal/app` passes to this module (A06). None exists now. Attendance becomes the first one and calculates the changed days again in the same transaction (BR18).
  Payroll later passes a second function that says whether a day is closed (BR20).

## Proposal for the own begun day

```mermaid
stateDiagram-v2
    [*] --> open: save, or swap, of the own begun day
    open --> approved: approve
    open --> rejected: reject with a reason
    open --> withdrawn: withdraw
    open --> withdrawn: the day changed in another way
```

| Transition | Who (app) | Guard (D12) | Side effects |
|---|---|---|---|
| approve | a holder of `schedule:write`, or a superior of the proposer with `schedule:write_location` (`hr-web`) | status `open`; not the proposer; the stored version of each day is still the one of the proposal | writes the days as a save does, with the proposer and the decider in the history |
| reject | the same | status `open`; not the proposer | audit entry |
| withdraw | the proposer | status `open` | audit entry |

"Superior" is the one that `organization` computes for the module `employee`. A Location has often no second person with the right, so HR decides then.

## Copy of weeks

1. The preview reads source and target and answers what is added, changed, removed, and skipped, with a fingerprint of both.
2. The copy locks the people in the order of their ids, computes it again, and compares the fingerprint. Another one is 409 `stale_version`.
3. It writes only days that have not begun, and only people of the source who still work at this Location on the target day.
4. A shift that is inactive on the target day is skipped and named.

## Holiday sync

```mermaid
sequenceDiagram
    participant T as schedule or button
    participant J as worker
    participant N as Nager.Date
    participant G as public holiday calendar
    participant D as PostgreSQL
    T->>J: job per source
    J->>N: national holidays of this and the next year
    J->>G: public holidays of the same years
    J->>J: cuti bersama is a public holiday that is no national one
    J->>J: check size, dates, year, count
    J->>D: add new days
    J->>D: a moved or missing day waits
    J->>D: outcome of the run
```

- National holidays come from Nager.Date only. Cuti bersama comes from the public Indonesian holiday calendar of Google: each
  entry with the description "Hari libur nasional" whose date is no national holiday of the same year. The name is no rule: two of eight have another name in 2027.
- So the cuti bersama of a year needs the national holidays of that year. When Nager.Date fails, the second step does not run.
- A source answer is refused as a whole when it has more than 40 days, a day of another year, two days with one key, or more than 512 KB (S23). Entries of other years in the calendar of Google are left out before this check. Then the stored list stays.
- The key of a day is its kind, its year, and its normalized name with a number for a second one, because Isra Mikraj and Idulfitri can come twice in one year.
- Both addresses are settings with a checked host. The client follows no redirect and refuses an internal address (S21), as `platform/geocode` does. Without a setting the source is off.
- A day that a person changed has `edited_at`. The sync never changes it, and shows a difference as a waiting change.
- The sync runs on Monday night and covers the year after the current one from October on.

## Locks (D14)

One order holds for both modules. It continues the order of the module `employee` (the row of the system role, the Account, the structure, the numbers, the Employee, the Jabatan) and never goes back:

| # | Lock | Kind | Guards |
|---|---|---|---|
| 1 | the Employees of the request | rows, `FOR SHARE`, in the order of their ids | the employment does not end, and nobody is erased, during a save |
| 2 | `schedule.person` with the id of each Employee | advisory, in the same order | overlap of two shifts, one value per day, one open proposal |
| 3 | the Jam Kerja and shifts of the request | rows, `FOR SHARE`, in the order of their ids. A change of a Jam Kerja takes its row `FOR UPDATE` and no lock of a person | a shift does not become inactive while it is set |
| 4 | the proposal | row, `FOR UPDATE` | one decision |
| 5 | the days | the write itself, with the version | a stale save |

- The erasure of the module `employee` holds the Employee `FOR UPDATE` and then calls this module. The called function takes lock 2 and deletes the days. It takes no Jam Kerja, so it stays in the order.
- A level takes the row of its Jam Kerja only. A holiday of the Group takes its own row only.
- Race tests: a save against an end of the employment, against an erasure, and against a change of the Jam Kerja; a swap against a swap of the same people in the other order.

A change of a Jam Kerja, a level, or a holiday starts after today, except a holiday. So it changes no begun day. A holiday that changes today or a past day tells the listeners its days for each
Company that follows it, one transaction per Company, through a job.

## Jobs

| Name | Trigger | Idempotent by (J03) | Retry |
|---|---|---|---|
| `schedule.sync_holidays` | weekly, and the button | one running run per source; the key of a day | 3 attempts |
| `schedule.holiday_changed` | `InsertTx` in a change of a holiday for today or earlier | computes the same answer again | River |
| `schedule.import` | start of an import | the run ends once, as in `location` | River |
| `schedule.clean_syncs` | nightly | age | the next run |

## Audit (S02)

An entry holds ids, dates, codes, and counts. The values of a day are in `schedule_day_changes`.

| Action | When |
|---|---|
| `schedule.days_set`, `schedule.swapped`, `schedule.weeks_copied` | with the number of people and days, and the reason code when a day had begun |
| `schedule.proposed`, `schedule.proposal_approved`, `schedule.proposal_rejected`, `schedule.proposal_withdrawn` | with both Accounts |
| `schedule.work_hours_added`, `_changed`, `_deactivated`, `_activated`, `_deleted`, `schedule.default_set`, `schedule.opening_hours_set`, `schedule.settings_changed` | with the field names |
| `schedule.holiday_added`, `_changed`, `_removed`, `schedule.holiday_decided`, `schedule.holiday_change_accepted`, `_dismissed` | Group or Company |
| `schedule.holidays_synced` | each run, with the counts; the actor is the system or the person |
| `schedule_import.uploaded`, `.started`, `.finished`, `.failed` | as for `location` |

## Cross-module calls

| Caller | Calls | For |
|---|---|---|
| `schedule` | `employee`: work facts of a set of people and days | employment, Jabatan, Locations |
| `schedule` | `organization` | the Divisions above, the superior |
| `schedule` | `location` | kind, zone, and name |
| `schedule` | `auth` | the Employee of the actor |
| `employee` | a function of `schedule`, passed by `internal/app` | erase the days of a person after 10 years |

Direction: `schedule` → `employee` → `auth` → `organization` → `company`. Later `attendance` → `schedule`.
