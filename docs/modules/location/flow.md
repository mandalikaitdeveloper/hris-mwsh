# Location — Flows

Status of every flow: implemented.

## Status

```mermaid
stateDiagram-v2
    [*] --> active: add
    active --> inactive: deactivate
    inactive --> active: activate
    active --> [*]: delete while unused
    inactive --> [*]: delete while unused
```

| Transition | Who (app) | Guard (D12) | Side effects |
|---|---|---|---|
| active to inactive, and back | write key (`hr-web`) | one conditional update on Company, id, status, and version | audit entry |
| delete | delete key (`hr-web`) | one conditional delete on Company, id, and version; the foreign keys of later modules | audit entry |

## Save with a point

```mermaid
sequenceDiagram
    actor P as Admin
    participant W as hr-web server
    participant A as apps/api
    participant N as Nominatim
    P->>W: Cari di Peta
    W->>A: GET places
    A->>A: right, limit of the person, cache, 1 per second
    A->>N: search in Indonesia, 5 results, 5 s limit
    N-->>A: results
    A-->>P: label and coordinates, through hr-web
    P->>P: move the pin
    P->>W: save
    W->>A: POST or PUT with the point
    A->>A: check that the point is in Indonesia
    A->>A: one transaction, zone and postal code of the region when none is sent, row, audit
    A-->>P: Location with its zone
```

- The point is checked in memory with `geozone`, before the transaction (D03). It needs no network, so a save never depends on a service (BR13).
- The zone and the postal code of the region are read in the transaction, when the request has none or when it names a
  village (BR7, BR17, BR18).
- The browser loads map tiles from the tile service itself. The API takes no part in it ([ADR 0029](../../architecture/0029-map-and-address-search.md)).
- Two people add the last free Location: the advisory lock orders them, and the second gets `limit_reached`.
- Two people add one code: the unique constraint refuses the second.
- A delete races with a change: the version lets only one win. The loser gets 409 `stale_version`, or 404 after the delete.

## Audit (S02)

Each entry holds ids, field names, and status names, never a value (S28). Its Company is the Company of the Location.

| Action | When |
|---|---|
| `location.added` | add |
| `location.changed` with the field names | a change with a difference; without one, nothing is written |
| `location.deactivated`, `location.activated` | the status changes |
| `location.deleted` | delete |

A search of an address or a region changes nothing, so it writes no entry.

## Cross-module calls

| Caller | Called | Why |
|---|---|---|
| `location` | `company`, `Get` in the transaction | the Company of a Group request exists and is active |
| `auth` | `location`, count of active Locations in the transaction of each Company | `without_locations` of the setup summary |

Direction: `auth` → `location` → `company`. No job.

## Import

Status: planned (`docs/plans/2027-01-02-location-import.md`).

```mermaid
stateDiagram-v2
    [*] --> previewed: upload
    previewed --> pending: start
    pending --> running: worker
    running --> running: next attempt
    running --> done: rows, counts, and end in one transaction
    pending --> failed: no progress in 15 minutes
    running --> failed: lost right, last attempt, or no progress in 15 minutes
    previewed --> [*]: 1 day without a start, or a new file of the same person
```

```mermaid
sequenceDiagram
    actor P as Admin
    participant W as hr-web server
    participant A as apps/api
    participant D as PostgreSQL
    participant J as worker
    P->>W: Unggah
    W->>A: POST import with the file
    A->>A: kind, size, header, each cell
    A->>D: regions, codes, and names in batches
    A->>D: one run per Company with its checked rows, audit entry
    A-->>P: counts and wrong rows, Impor is locked while one is wrong
    P->>W: Impor, skip or update
    W->>A: POST start
    A->>D: no wrong row for this choice, else 409
    A->>D: status pending, audit entry, River job, one transaction
    J->>D: status running
    J->>D: lock the run, check the right of the starter and each row again
    J->>D: add and update the rows, counts, audit entry, done
    P->>A: read the status every 2 seconds until the end
```

- The worker takes the lock of the Location count first, as an add does, so the limit of 500 holds.
- A person can change a Location between the preview and the job. The worker then decides by the stored row of that moment. When one row is wrong now, the transaction writes no Location. The run becomes `failed` with the code `rows_changed` and keeps its rows with the reasons (BR31). River does not try it again.
- An add by the form can take a code or a name in the same moment. The unique constraint stops the transaction, and River tries the whole run again.
- Group: the runs of one batch are separate jobs on the queue `heavy`. They share no transaction.
- Schedules: every 5 minutes, a run that is `pending` or `running` without a change for 15 minutes becomes `failed` with the code `stopped`. Every hour, the clean-up of BR28.

| Audit action | When |
|---|---|
| `location_import.uploaded` with the counts | upload, in the transaction of each run; in the Group mode also one entry of the Group scope for the batch |
| `location_import.started` with the mode | start |
| `location_import.finished`, `location_import.failed` with the counts or the code | end |

Cross-module: the worker asks two things. `organization` says whether the starter still holds the key. `auth` owns the status of an Account, and `auth` imports `location`. So
`internal/app` passes `auth.AccountActive` as a function into `location`, as `HolderNames` does for `organization` (A06). A closed Account or a lost key ends the run as `failed`. Direction: `auth` → `location` → `organization` → `company`.
