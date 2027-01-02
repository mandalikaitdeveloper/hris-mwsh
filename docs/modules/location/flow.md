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
