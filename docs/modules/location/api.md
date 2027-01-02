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
| GET | `/places/at` | The address and the region at `latitude` and `longitude` (BR30). | write | 200 | 401, 403, 404, 422, 429, 503, 504 |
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
- `/places/at` answers `address` (street and number, or null) and `region` (one item as in `/regions`, or null). Nothing found is 200 with two nulls. A point
  outside Indonesia is 422 at `point`, before any call to the service. It shares the limits, the cache, and the one call per second of `/places`.
- The region of `/places/at` comes from the own tables: the names of the answer must name one regency, one district in it, and one village in that district.
  Names are compared without capitals, signs, and a leading "Kota", "Kabupaten", "Kec.", "Kel.", or a like word. A name that equals the one of the level above
  counts only when no other name fits. Without one clear village, the region is the district. Without one clear district, it is null. The postal code of the
  service is never used.
- The server sends the coordinates with 5 decimals, and never the person or the Company. No coordinate reaches a log.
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
| 2027-01-02 | New operation `GET …/imports/{import_id}/sheet` in both modes | no |
| 2027-01-02 | `GET /hr/group/companies/options` also opens with `location_setup:read` (S27) | no |

An options endpoint for Locations comes with its first consumer, the employee module.

## Import

Status: implemented. Company mode: base `/hr/locations/imports`, key `location:import`. Group mode: base `/hr/group/locations/imports`, key
`location_setup:import`; its setup reason is that one file prepares several Companies. Each key requires the read key of its mode.

| Method | Path below the base | Purpose | Success | Errors |
|---|---|---|---|---|
| GET | `/template` | CSV with the header row of the mode | 200 | 401, 403 |
| GET | `/columns` | Name, required, example, and help of each column | 200 | 401, 403 |
| POST | – | Upload and check a file; multipart, field `file` | 201 | 400, 401, 403, 409, 413, 422, 429, 503, 504 |
| GET | `/{import_id}` | Status, counts, and the first 100 wrong rows | 200 | 401, 403, 404, 504 |
| GET | `/{import_id}/sheet` | All rows of the file as JSON, for the table "Isi Berkas". 404 when the rows are gone. Status: planned (docs/plans/2027-01-02-location-import.md, T12 and T13) | 200 | 401, 403, 404, 504 |
| POST | `/{import_id}/start` | Start; `existing` is `skip` or `update` | 202 | 400, 401, 403, 404, 409, 422, 504 |
| GET | `/{import_id}/rows` | CSV of all rows of the file in their order, with the column "Alasan" filled for the wrong ones. 404 when the rows are gone | 200 | 401, 403, 404, 504 |

- `import_id` is the id of a run in the Company mode, and of a batch in the Group mode. An id of the other mode is 404.
- The answer has `status`, `companies` with one entry per Company, and `rejected_rows` with line, Company code, column, message, and `update_only`. `wrong` and `wrong_on_update` count the wrong rows of the file: the first for each choice, the second more with `update`. A Company entry has its id, code,
  name, status (`previewed`, `pending`, `running`, `done`, `failed`), a failure code, and the counts `new`, `existing`, `wrong`, `wrong_on_update`, `added`, `updated`, `unchanged`, `skipped`.
- The status of a batch is `previewed`, `running`, or `done`. It is `done` when each of its runs ended, also with a failed one.
- The sheet has `columns`, the header names of the template of the mode in their order, and `rows` in the order of the file. A row has its `line`, its `cells` in the order of `columns`, `existing` (its code is the one of a stored Location), and every one of its `reasons`
  with column, message, and `update_only`. A cell holds at most 1 000 characters.
- A wrong file is 422 with one of the detail codes `file_type`, `file_broken`, `column_missing`, `column_repeated`, `column_foreign`, `too_many_rows`, `no_rows`. There is one detail. Its `path` is the header name of the
  template for `column_missing` and `column_repeated`, the number of the line for `file_broken`, and `file` for the others. A file without any row is `no_rows`. The web app writes the text.
- The failure of a Company is `rows_changed` (BR31), `right_lost` (the starter has no right or no open Account now), `stopped` (the last attempt failed, or no progress),
  or `busy` (still a preview: another import of Locations runs in that Company). The web app writes the text.
- Upload: 10 calls per minute per Account (S15). A running import does not refuse an upload; only the start does.
- Each holder of the key of the mode can read and start an import, not only the person who uploaded it.
- A start is 409 `import_has_errors` when a row of the file is wrong for the sent `existing`, in the Group mode also when it belongs to another Company (BR25). This check comes
  first and starts nothing.
- A reason is `update_only` when it comes from the stored Location of the same code: it is inactive, or its new name belongs to another Location (BR26).
- A start is 409 `invalid_state` when the run is no longer a preview, or when another import of Locations runs in the Company. In the Group mode, each
  run starts alone, in its own transaction. The call is 202 when the batch had at least one preview, also when each Company is busy. Each entry then tells its own state:
  `pending` or later for a started one, and `previewed` with the failure `busy` for a busy one.
- The same call later starts only the runs that are still a preview, with the sent `existing`, and never touches another one. A batch without a preview is 409
  `invalid_state`. After a 409 or a lost answer, the client reads `GET /{import_id}`, which has every state.

### Columns

| Column | Required | Rule |
|---|---|---|
| Kode Perusahaan | Group only | the code of an active Company |
| Kode, Nama, Alamat | yes | as in the form |
| Jenis | yes | Kantor, Outlet, Gudang, Pabrik, Lainnya; capitals do not matter |
| Kode Pos | yes | 5 digits, and a code of the district |
| Kecamatan | yes | the name; capitals, spaces, signs, and a leading "Kecamatan" or "Kec." do not matter |
| Kelurahan | no | the name of a village of the district; a leading "Kelurahan", "Desa", "Kel.", or "Ds." does not matter |
| Zona Waktu | no | WIB, WITA, WIT; empty for a new row: the one of the province |
| Telepon | no | as in the form; a number like `6,28E+11` is wrong |
| Latitude, Longitude | no | both or none; a comma or a point as the decimal sign; in Indonesia |
| Radius | no | 50 to 1000, only with a point; empty for a new point: 100 |

- The code of a stored Location keeps its capitals; the file does not rename it.
- A radius needs Latitude and Longitude in the same row, also when the stored Location has a point.
- A code or a name can occur only once per Company in a file. A new row cannot take a name that another row of the same file would free.
- A row with more cells than the header is wrong.

"Alasan" is ignored in an upload, so a corrected file goes back in. Another unknown column is a warning: the answers of the upload and of the
status name it in `ignored_columns`, at most 20 names of at most 60 characters.
