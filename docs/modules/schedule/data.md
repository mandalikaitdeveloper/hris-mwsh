# Schedule — Data

Status of every item: planned. Source of truth after the migration: `apps/api/migrations/`.

## Model

```mermaid
erDiagram
    COMPANIES |o--o{ WORK_HOURS : "owns, or none: shared"
    WORK_HOURS ||--|{ WORK_HOURS_VERSIONS : "changes on a date"
    WORK_HOURS_VERSIONS ||--o{ WORK_HOURS_DAYS : "has per week"
    WORK_HOURS ||--o{ WORK_SHIFTS : has
    WORK_SHIFTS ||--|{ WORK_SHIFT_VERSIONS : "changes on a date"
    WORK_HOURS ||--o{ WORK_HOURS_DEFAULTS : "is used by a level"
    EMPLOYEES ||--o{ SCHEDULE_DAYS : has
    WORK_SHIFTS |o--o{ SCHEDULE_DAYS : "is set on"
    EMPLOYEES ||--o{ SCHEDULE_DAY_CHANGES : "history of"
    EMPLOYEES ||--o{ SCHEDULE_PROPOSALS : "waits for"
    HOLIDAYS ||--o{ HOLIDAY_CHANGES : "waits for"
    HOLIDAYS |o--o{ COMPANY_HOLIDAYS : "is decided by"
    COMPANIES ||--o{ COMPANY_HOLIDAYS : decides
```

Example: PT A · "Shift Outlet" with Pagi 10.00 to 18.00 and Siang 14.00 to 22.00 · level kind of Location "Outlet" · Budi on 2027-01-15: Siang, set by Dewi.

## Tables

| Table | Purpose | Owner | Key constraints | Indexes |
|---|---|---|---|---|
| `work_hours` | A Jam Kerja: name, way, state, `version` | company, or none for a shared one ([ADR 0032](../../architecture/0032-shared-work-hours.md)) | `work_hours_name_uq`: `(company_id, lower(name))`, null equal to null | the unique one |
| `work_hours_versions` | Content with `valid_from` and `valid_to`: number of weeks, first Monday, tolerance, target | as its parent | `work_hours_versions_span_uq`: no overlap per Jam Kerja (`WITHOUT OVERLAPS`, D19) | the unique one |
| `work_hours_days` | One weekday of one week: hours, break, place | as its parent | PK version, week, weekday | – |
| `work_shifts` | A shift: code, name, state | as its parent | `work_shifts_code_uq`: one code per Jam Kerja, without capitals | the unique one |
| `work_shift_versions` | Hours, break, tolerance, place with `valid_from` and `valid_to` | as its parent | `work_shift_versions_span_uq`: no overlap per shift | the unique one |
| `work_hours_defaults` | The Jam Kerja of one level: Company, Division, kind of Location, Jabatan, or Employee, with dates | company | `work_hours_defaults_span_ex`: no overlap per level and target; composite foreign keys to the target | `(company_id, work_hours_id)`; the targets |
| `schedule_days` | The value of one person and day: shift, own hours, off, or place only; `version` | company | PK `(company_id, employee_id, work_date)` | `(company_id, work_date)` |
| `schedule_day_changes` | History: old and new value, actor, reason, time | company | append-only | `(company_id, employee_id, id)`; `(company_id, work_date)` |
| `schedule_proposals` | A change of the own begun day, and its decision; a swap holds both people | company | `schedule_proposals_open_uq`: one open per person and day, through `schedule_proposal_days`; `schedule_proposals_decider_ck`: the decider is not the proposer | `(company_id, status, created_at)` |
| `schedule_proposal_days` | The pairs of a proposal with old version and new value | company | PK proposal, person, day; the partial unique rule above | the unique one |
| `location_opening_hours` | Opening hours per weekday | company | PK `(company_id, location_id, weekday)` | – |
| `schedule_settings` | Rest between shifts | company | PK `company_id`; 11 hours at first | – |
| `holidays` | The list of the Group: date, name, kind, active, source, key and date of the source, `edited_at` | group | `holidays_date_uq`: one active per date, kind, and key; `holidays_source_uq`: one per source and key | `(year)` by the unique one |
| `holiday_changes` | A moved or missing day that waits | group | `holiday_changes_open_uq`: one open per holiday | – |
| `holiday_syncs` | One run: source, start, end, outcome, counts | group | one running per source (partial unique) | `(source, started_at)` |
| `company_holidays` | The decision of a Company for a day of the Group, or an own day | company | `company_holidays_holiday_uq`: one decision per holiday; `company_holidays_date_uq`: one day off per date | the unique ones |

Each table with the owner `company` has forced row level security (D16).

## Named checks (D13)

| Invariant | Constraint |
|---|---|
| The way is Jam Tetap, Shift, or Bebas; the state is active or inactive | `work_hours_way_ck`, `work_hours_status_ck`, `work_shifts_status_ck` |
| 1 to 4 weeks from a Monday (BR3) | `work_hours_versions_weeks_ck`, `work_hours_versions_anchor_ck` |
| Tolerance 0 to 240 minutes (BR7) | `work_hours_versions_tolerance_ck`, `work_shift_versions_tolerance_ck` |
| A target of 1 minute to 16 hours exists exactly for Bebas (BR5) | `work_hours_versions_target_ck`; the way stands in the version, with a composite foreign key to its parent |
| A period has at least one day: `valid_to` is null or later than `valid_from` (D19) | `work_hours_versions_period_ck`, `work_shift_versions_period_ck`, `work_hours_defaults_period_ck` |
| Week 1 to 4, weekday 1 to 7 | `work_hours_days_week_ck`, `work_hours_days_weekday_ck` |
| Start and end come together; the end is after the start or has "selesai besok"; at most 16 hours | `work_hours_days_hours_ck`, `work_shift_versions_hours_ck`, `schedule_days_hours_ck` |
| The break is 0 or more and shorter than the work | `work_hours_days_break_ck`, `work_shift_versions_break_ck`, `schedule_days_break_ck` |
| The place is WFO or WFA (BR6) | `work_hours_days_place_ck`, `work_shift_versions_place_ck`, `schedule_days_place_ck` |
| A level has exactly its own target (BR10) | `work_hours_defaults_target_ck` |
| A value "shift" has a shift and no hours, "hours" has hours and no shift, "off" has neither, "place" has a place only (BR13) | `schedule_days_value_ck`, and the same rule on a proposal: `schedule_proposal_days_value_ck` |
| A decided proposal has a decider and a time, an open one has none; a rejection has a reason | `schedule_proposals_decision_ck` |
| Opening before closing, or "sampai besok" | `location_opening_hours_hours_ck` |
| Rest of 0 to 24 hours (BR30) | `schedule_settings_rest_ck` |
| Kind and source of a holiday from closed lists | `holidays_kind_ck`, `holidays_source_ck` |
| "moved" has a date, "off" and "working" have none, an own day has a name and no holiday (BR26) | `company_holidays_decision_ck` |

## How a day is computed

Nothing stores the answer. The service computes it for a set of people and days from facts that it reads with one statement per table (D09):

1. employment of the day; outside it: no schedule;
2. the value in `schedule_days`;
3. the first level with a value on that day (BR11), then the version of that Jam Kerja on that day, then week and weekday;
4. the holiday of the Company on that day, for Jam Tetap and Bebas only.

A value "place only" changes WFO or WFA and keeps the rest of steps 3 and 4. A stored answer would be wrong after each change of a Jabatan, a Location, a level, or a holiday. Attendance later
stores a copy of the answer in its own record.

## Limits

| What | Limit | Reason |
|---|---|---|
| Jam Kerja per Company, and shared ones | 100 each | proposal |
| Shifts per Jam Kerja | 30 | proposal |
| People in one calendar answer | 300 | proposal; measured with 2 000 Employees in the Company |
| Pairs in one save; in one copy | 100 (H09); 300 people with 28 days | proposal |
| `schedule_days` per year | about 365 per person with shifts: 730 000 for 2 000 people | estimate (D21) |

## Normalization

| Table | Determinants | Check | Form |
|---|---|---|---|
| `work_hours`, `work_shifts`, their versions and days | the primary key; the unique keys | the versions hold no value that follows from another one | BCNF |
| `work_hours_defaults` | `id`; level, target, and start | – | BCNF |
| `schedule_days` | person and day | – | BCNF |
| `schedule_day_changes`, `schedule_proposals`, `schedule_proposal_days` | the primary key | old and new value are copies on purpose: they are history | exception |
| `holidays`, `holiday_changes`, `holiday_syncs`, `company_holidays` | the primary key; the unique keys | the name of a moved day stays the one of the holiday | BCNF |

## Delete strategy (D11)

| Table | Strategy | Retention | Reason |
|---|---|---|---|
| `work_hours`, `work_shifts` | hard, only when nothing points at them; else inactive | – | BR32; the foreign keys refuse |
| versions, `work_hours_defaults` | hard, only before their start | – | a begun one is history |
| `schedule_days` | hard, by "Ikut Jam Kerja" | 10 years after the end of the employment | the change stays in the history |
| `schedule_day_changes`, `schedule_proposals` | by the job of the Employee record | 10 years after the end | owner |
| `holidays` | never for a day of a source: inactive; hard for an own one without a decision | – | the next sync would add it again |
| `holiday_syncs` | hard, by a job | 1 year | support only |

## Data rules

- A Jam Kerja of another Company can never be used. A composite foreign key cannot say it, because a shared one has no Company. A constraint trigger on each table that points at `work_hours` or
  `work_shifts` refuses it (ADR 0032).
- Overlap of two shifts spans days and the hours of a version. The service checks it under the lock of the person (D14).
- `schedule_day_changes`: `hris_app` has `SELECT`, `INSERT`, and `DELETE`, and no `UPDATE`. Only the erasure deletes, and the worker runs it with the same role.
- Times of a day are `TIME`. Instants come from `platform/localtime` with the zone of the main Location of that day (D18).
- `hris_app` reads the three Group tables of holidays without a policy. A Company never writes them.
