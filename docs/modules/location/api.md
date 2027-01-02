# Location — API

Status of every operation: planned. After the contract lock, `apps/api/openapi.json` is the source of truth.

Each row exists twice, with one service. Company mode: base `/hr/locations`, keys `location:*`. Group mode: base
`/hr/group/companies/{company_id}/locations`, keys `location_setup:*`; its setup reason is that one place prepares the Locations of every Company.

| Method | Path below the base | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|
| GET | – | List, keyset | read | 200 | 401, 403, 404, 422, 504 |
| POST | – | Add | write | 201 | 400, 401, 403, 404, 409, 422, 504 |
| GET | `/{location_id}` | One Location, also an inactive one | read | 200 | 401, 403, 404, 422, 504 |
| PUT | `/{location_id}` | Replace the fields of an active Location | write | 200 | 400, 401, 403, 404, 409, 422, 504 |
| POST | `/{location_id}/deactivate`, `/{location_id}/activate` | Change the status; `version` in the body | write | 200 | 400, 401, 403, 404, 409, 422, 504 |
| DELETE | `/{location_id}` | Delete an unused Location; `version` as a query parameter | delete | 204 | 401, 403, 404, 409, 422, 504 |
| GET | `/places` | Search an address, at most 5 results | write | 200 | 401, 403, 404, 422, 429, 503, 504 |
| GET | `/zone` | The zone of a point | write | 200 | 401, 403, 404, 422, 504 |

A Company that the actor may not use, an unknown one, and an inactive one in the Group mode answer 404, as in `organization`.

## Request rules

- `point` is one object with `latitude`, `longitude`, and `radius_m`, or null. All three are required inside it (BR5, BR6).
- With a `point`, `time_zone` must be null or missing. A sent one is 422 at the path `time_zone` (BR7). Without a `point`, it is required (BR8).
- `time_zone` is one of `Asia/Jakarta`, `Asia/Makassar`, `Asia/Jayapura`. `kind` is one of `office`, `store`, `warehouse`, `factory`, `other`.
- The server rounds a coordinate to 6 decimals before it computes the zone and stores the point.
- `PUT` replaces every field, because the point and the zone depend on each other. It sends the `version` that was read.
- `q` of `/places` has 3 to 200 characters.
- `/places` takes 20 calls per minute per Account and 100 per client address (S15). The whole application sends at most one search per second to the
  service. A second one in that second is 429 `rate_limited`.

## Error codes

| Code | Status | Meaning |
|---|---|---|
| `code_taken` | 409 | The code exists in the Company; path `code` |
| `name_taken` | 409 | The name exists in the Company; path `name` |
| `stale_version` | 409 | Somebody changed the Location in between |
| `invalid_state` | 409 | A change of an inactive Location, or a status that it already has |
| `in_use` | 409 | A record points at the Location. Nothing does before the employee module |
| `limit_reached` | 409 | The Company has 500 Locations |
| `validation_failed` | 422 | Also a point outside the three zones, at the path `point` |
| `unavailable` | 503 | The search service does not answer, refuses, or is switched off |

## List query

| Param | Values | Default |
|---|---|---|
| `q` | 1 to 64 characters, start of the name or the code | – |
| `kind` | the five kinds | – |
| `status` | `active`, `inactive` | – |
| `sort` | `name` | `name` |
| `cursor`, `limit` | opaque cursor; 1 to 100 | –, 20 |

## Contract changes

| Date | Change | Breaking (H06) |
|---|---|---|
| 2027-01-02 | New operations | no |
| 2027-01-02 | `GET /hr/group/setup` also gives `without_locations`. Every old field stays | no |
| 2027-01-02 | `GET /hr/group/companies/options` also opens with `location_setup:read` (S27) | no |

An options endpoint for Locations comes with its first consumer, the employee module.
