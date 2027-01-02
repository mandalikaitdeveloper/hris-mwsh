# Schedule — API

Status of every operation: planned. After the contract lock, `apps/api/openapi.json` is the source of truth. Each `/hr/*` operation also answers 401, 403, 404, 422, and 504.

"write" stands for `schedule:write` or `schedule:write_location`, and "read" for `schedule:read` or `schedule:read_location`. The service takes the wider one that the actor holds (see Rights).

## Company mode

| Method | Path | Purpose | Permission | Success | More errors |
|---|---|---|---|---|---|
| GET | `/hr/schedule/calendar` | One Location and week: rows, people, warnings | read | 200 | – |
| GET | `/hr/schedule/days/{employee_id}/{date}` | One answer with its level | read | 200 | – |
| PUT | `/hr/schedule/days` | Set 1 to 100 pairs of person and day; one result per pair (H09) | write | 200 | – |
| POST | `/hr/schedule/swaps` | Swap two people | write | 200 | 409 |
| POST | `/hr/schedule/copies/preview`, `/hr/schedule/copies` | Copy weeks | write | 200 | 409 |
| GET | `/hr/schedule/people/{employee_id}` | One month | read | 200 | – |
| GET | `/hr/schedule/people/{employee_id}/changes` | History, keyset | read | 200 | – |
| GET | `/hr/schedule/proposals` | Open proposals | write | 200 | – |
| POST | `/hr/schedule/proposals/{proposal_id}/approve`, `/reject`, `/withdraw` | Decide, or take back | write | 200 | 409 |
| GET | `/hr/schedule/imports/template`, `/hr/schedule/imports/columns` | CSV with the header; the columns | write | 200 | – |
| POST | `/hr/schedule/imports` | Upload and check a file | write | 201 | 409, 413, 429, 503 |
| GET | `/hr/schedule/imports/{import_id}`, `/hr/schedule/imports/{import_id}/rejected` | State and wrong rows; CSV of them | write | 200 | – |
| POST | `/hr/schedule/imports/{import_id}/start` | Start | write | 202 | 409 |
| GET | `/hr/work-hours`, `/hr/work-hours/{id}` | List, one with its versions | `work_hours:read` | 200 | – |
| POST | `/hr/work-hours/check` | Totals and warnings; stores nothing | `work_hours:write` | 200 | – |
| POST, PUT | `/hr/work-hours`, `/hr/work-hours/{id}` | Add; a new version from a date | `work_hours:write` | 201, 200 | 409 |
| DELETE | `/hr/work-hours/{id}/versions/{valid_from}` | Take back a later version | `work_hours:write` | 204 | 409 |
| POST | `/hr/work-hours/{id}/deactivate`, `/activate` | State | `work_hours:write` | 200 | 409 |
| DELETE | `/hr/work-hours/{id}` | Delete an unused one | `work_hours:write` | 204 | 409 |
| GET, PUT | `/hr/work-hours/defaults` | Levels; set or clear one from a date | `work_hours:read`, `work_hours:write` | 200 | 409 |
| GET, PUT | `/hr/opening-hours/{location_id}`, `/hr/schedule-settings` | Opening hours; rest between shifts | `work_hours:write` | 200 | 409 |
| GET | `/hr/holidays` | Holidays of a year with the decision of the Company | `holiday:read` | 200 | – |
| POST, PUT, DELETE | `/hr/holidays`, `/hr/holidays/{holiday_id}` | Own day; decision for a day of the Group | `holiday:write` | 201, 200, 204 | 409 |

## Group mode

| Method | Path | Purpose | Permission | Success | More errors |
|---|---|---|---|---|---|
| GET | `/hr/group/work-hours`, `/hr/group/work-hours/{id}` | Shared Jam Kerja: list, one with its versions | `work_hours_setup:read` | 200 | – |
| POST | `/hr/group/work-hours/check` | Totals and warnings; stores nothing | `work_hours_setup:write` | 200 | – |
| POST, PUT | `/hr/group/work-hours`, `/hr/group/work-hours/{id}` | Add; a new version from a date | `work_hours_setup:write` | 201, 200 | 409 |
| DELETE | `/hr/group/work-hours/{id}/versions/{valid_from}` | Take back a later version | `work_hours_setup:write` | 204 | 409 |
| POST | `/hr/group/work-hours/{id}/deactivate`, `/activate` | State | `work_hours_setup:write` | 200 | 409 |
| DELETE | `/hr/group/work-hours/{id}` | Delete an unused one | `work_hours_setup:write` | 204 | 409 |
| GET, PUT | `/hr/group/work-hours/defaults` | The level Company of each Company | `work_hours_setup:read`, `:write` | 200 | 409 |
| GET | `/hr/group/holidays` | List, sources, waiting changes | `holiday_setup:read` | 200 | – |
| POST, PUT, DELETE | `/hr/group/holidays`, `/hr/group/holidays/{holiday_id}` | Add, change, switch off | `holiday_setup:write` | 201, 200, 204 | 409 |
| POST | `/hr/group/holidays/sync` | Start a sync as a job | `holiday_setup:write` | 202 | 409, 429, 503 |
| POST | `/hr/group/holidays/changes/{change_id}/accept`, `/dismiss` | Decide on a moved or missing day | `holiday_setup:write` | 200 | 409 |

## Employee app

| Method | Path | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|
| GET | `/me/schedule` | Own days from 7 days back to 14 days ahead | session only | 200 | 401, 504 |

## Options endpoints

| Path | Used by task | Fields behind the label |
|---|---|---|
| `/hr/schedule/shifts/options` | read, write | code and name; the hint is the hours |
| `/hr/work-hours/options`, `/hr/group/work-hours/options` | `work_hours:write`, `work_hours_setup:write` | name; the hint is the way |
| `/hr/locations/options`, `/hr/organization/roles/options`, `/hr/organization/divisions/options`, which the module `employee` brings | read, write; `work_hours:write` | as there |
| `/hr/employees/options` (module `employee`, new) | `work_hours:write` | name; the hint is the number of the Employee. A value for one person needs the choice of that person |

## Rights

- An operation with "read" or "write" declares both keys. This needs "one of two keys" in the contract check (`x-permission`) and in the rights registry. `schedule:write` needs `schedule:read`, and
  `schedule:write_location` needs `schedule:read_location`.
- With the keys for the own Location, the service takes the main Location of the actor on the asked day. A person or a Location outside it is 404 (BR21).
- An actor without an employment in this Company has no own Location, so the keys for the own Location open nothing.

## Request rules

- `PUT /hr/schedule/days` answers 200 with one result per pair, in the sent order: `saved`, `proposed`, or `refused` with an error code of this file (H09). A refused pair does not stop the others. A technical error stores nothing.
  Each pair has the `version` that was read, or none for an empty day. Two equal pairs in one request are 422.
- A swap and a copy are one action, so each is all or nothing.
- `reason` is required as soon as one day of the request has begun in the zone of its Location.
- A pair of the actor with a begun day becomes a proposal, also in a swap. A swap with the actor and a begun day is one proposal for both people.
- The answer of a save holds `warnings` with a code, the days, and the article. A warning never stops a save.
- `POST …/copies` sends the `fingerprint` of the preview. Another one is 409 `stale_version`.
- A time is `HH:MM` in steps of 1 minute. An end before the start needs `ends_next_day`. A shift has at most 16 hours.
- `valid_from` of a Jam Kerja or a level is after today, in the earliest zone of the Company. The first version of a new one may start on any day.
- Options: 120 calls per minute per Account. Sync: 5 per hour per Account (S15). Import: as in `location`.

### Columns of the import

| Column | Required | Rule |
|---|---|---|
| Nomor Karyawan | yes | an Employee of this Company, in the Location of the head |
| Tanggal | yes | `31/01/2027`; a day that has not begun |
| Shift | yes | the code of a shift, or "LIBUR" |
| Tempat | no | WFO or WFA |

At most 10 000 rows and 1 MB. Two rows for one person and day are wrong.

## Error codes

| Code | Status | Meaning |
|---|---|---|
| `stale_version` | 409 | Somebody changed the day, the Jam Kerja, or the source week |
| `shift_overlap` | 409 | The hours overlap another shift of the person |
| `proposal_open` | 409 | An open proposal exists for the person and day |
| `period_closed` | 409 | The day lies in a closed pay period |
| `invalid_state` | 409 | A decided proposal, an inactive Jam Kerja or shift, a running sync |
| `in_use` | 409 | A day, a level, or a version points at it |
| `date_taken` | 409 | Another holiday of this list is on that date |
| `name_taken` | 409 | The name exists in this Company, or among the shared ones |
| `limit_reached` | 409 | A limit of `data.md` |
| `permission_denied` | 403 | Also: a decision on the own proposal; a change of a shared Jam Kerja in a Company |

## Contract changes

| Date | Change | Breaking (H06) |
|---|---|---|
| 2027-01-02 | New operations, options, and keys | no |
| 2027-01-02 | `x-permission` may hold a list of keys, and one of them is enough | no for the web apps; the check script and `packages/api-client` learn the list |
