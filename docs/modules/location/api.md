# Location — API

Status of every operation: implemented. After the contract lock, `apps/api/openapi.json` is the source of truth.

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
| GET | `/regions` | Search a district or a village, at most 20 results | write | 200 | 401, 403, 404, 422, 429, 503, 504 |

A Company that the actor may not use, an unknown one, and an inactive one in the Group mode answer 404, as in `organization`.

## Request rules

- `point` is one object with `latitude`, `longitude`, and `radius_m`, or null. All three are required inside it (BR5, BR6).
- `district_code` is required. An unknown code is 422 at the path `district_code` (BR7).
- `village_code` is optional. Null or missing means no village, for `POST` and for `PUT`. An unknown code, or one of another district, is 422 at the path `village_code` (BR17).
- `postal_code` is optional, 5 digits. Null or missing means the code of the village, or none without a village. A sent one is stored as it is (BR18).
- `time_zone` is optional. Null or missing means the zone of the province, for `POST` and for `PUT`. A sent one is stored as it is (BR8). The point never
  changes it.
- `phone` is optional, 1 to 30 characters. An empty text is stored as null (BR16).
- An answer also gives the names of the village, the district, the regency, and the province, and the zone of the province. So a reader needs no search, and
  the form can show a corrected zone.
- `q` of `/regions` has 3 to 64 characters. The server splits it at each character that is no letter and no digit, and uses at most 6 words. Each word must be the start of a word
  in the names or the postal code. Districts and villages whose own name starts with the first word come first, a district before a village, then by name and code.
- A result of `/regions` has the codes and names of its levels, the postal code, and the zone. A district has no village and no postal code. No word gives an empty list.
- `time_zone` is one of `Asia/Jakarta`, `Asia/Makassar`, `Asia/Jayapura`. `kind` is one of `office`, `store`, `warehouse`, `factory`, `other`.
- The server rounds a coordinate to 6 decimals before it checks that the point is in Indonesia (BR9) and stores it.
- `PUT` replaces every field, because the region, the postal code, and the zone depend on each other. It sends the `version` that was read.
- No text may hold a control character: 422 at its field. A line break is allowed in `address` only.
- `q` of `/places` has 3 to 200 characters.
- `/regions` has the limit of an options endpoint: 120 calls per minute per Account and 600 per client address (S15).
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
| `validation_failed` | 422 | Also a point outside the three zones, at the path `point`, and an unknown region, at `district_code` or `village_code` |
| `unavailable` | 503 | The search service does not answer, refuses, or is switched off; or the rate limit cannot be checked |

## List query

| Param | Values | Default |
|---|---|---|
| `q` | 1 to 64 characters, start of the name or the code | – |
| `kind` | the five kinds | – |
| `status` | `active`, `inactive` | – |
| `sort` | `name`, `-name` | `name` |
| `cursor`, `limit` | opaque cursor; 1 to 100 | –, 20. `hr-web` sends 50 |

## Contract changes

| Date | Change | Breaking (H06) |
|---|---|---|
| 2027-01-02 | New operations | no |
| 2027-01-02 | `GET /hr/group/setup` also gives `without_locations`. Every old field stays | no |
| 2027-01-02 | `GET /hr/group/companies/options` also opens with `location_setup:read` (S27) | no |

An options endpoint for Locations comes with its first consumer, the employee module.
