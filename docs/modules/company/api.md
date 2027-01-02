# Company — API

Status of every operation: implemented. After the contract lock, `apps/api/openapi.json` is the source of truth.

| Method | Path | Mode | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|---|
| GET | `/hr/group/setup` | group: progress of the setup | State of the four steps; `auth` owns it, because it needs the data of three modules | `company_setup:read` | 200 | 401, 403 |
| GET | `/hr/group/profile` | group: one name for the deployment | Name of the Group | `company_setup:read` | 200 | 401, 403 |
| PUT | `/hr/group/profile` | group | Change the name | `company_setup:write` | 200 | 401, 403, 409, 422 |
| GET | `/hr/group/companies` | group: prepares every Company | List, keyset | `company_setup:read` | 200 | 401, 403, 422, 504 |
| POST | `/hr/group/companies` | group | Add | `company_setup:write` | 201 | 401, 403, 409, 422 |
| GET | `/hr/group/companies/{company_id}` | group | One Company, also an inactive one | `company_setup:read` | 200 | 401, 403, 404 |
| PATCH | `/hr/group/companies/{company_id}` | group | Change | `company_setup:write` | 200 | 401, 403, 404, 409, 422 |
| POST | `/hr/group/companies/{company_id}/deactivate`, `/activate` | group | Change the status, with a reason code | `company_setup:change_status` | 200 | 401, 403, 404, 409, 422 |
| GET | `/hr/group/companies/options` | group: a Group form chooses a Company | At most 20 active Companies: `id`, `label` (name), `hint` (code); query `q` and `ids` | reference `company`: `organization_setup:read`, `account_setup:read`, or `company_setup:read` | 200 | 401, 403, 422, 429, 503, 504 |
| GET | `/hr/company` | company | Own profile | `company:read` | 200 | 401, 403, 404 |
| PATCH | `/hr/company` | company | Change the own profile, without the code | `company:write` | 200 | 401, 403, 404, 409, 422 |
| POST | `/hr/group/companies/{company_id}/logo/uploads`, `/hr/company/logo/uploads` | group, company | Sign a transfer: size and type in, address and headers out | the write key of the mode | 201 | 401, 403, 404, 409, 413, 422, 429, 503 |
| POST | the path above with `/{upload_id}/complete` | group, company | Check, rewrite, and show the logo | the write key of the mode | 200 | 401, 403, 404, 409, 413, 422, 429, 503 |
| DELETE | `/hr/group/companies/{company_id}/logo`, `/hr/company/logo` | group, company | Remove the logo | the write key of the mode | 204 | 401, 403, 404, 409 |

The summary holds counts and names of Companies only, no person. `ui.md` → Group start defines when each of the four steps is done.

## Request rules

- `PATCH`: each field is optional except `version`. A missing field stays. An empty text removes the address, the phone, or the email.
- An inactive Company refuses each change except the activation: 409 `invalid_state`.
- `reason` to deactivate: `operations_ended`, `operations_paused`, `wrong_data`, `other`. To activate: `operations_resumed`, `wrong_deactivation`, `other`.
- Before the first save, the name of the Group is null with `version` 0. The first `PUT` sends 0.
- Each options endpoint takes 120 calls per minute per Account and 600 per client address (S15): one office can share an address.

## Numbered list and reports

Status: planned ([plan](../../plans/2027-01-02-data-table.md)). Rules: [ADR 0028](../../architecture/0028-numbered-lists-and-reports.md).

| Method | Path | Mode | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|---|
| GET | `/hr/group/companies` | group | The list becomes numbered: query `page`, `limit`, `sort`; answer `items`, `total`, `page`, `limit` | `company_setup:read` | 200 | 401, 403, 422, 504 |
| POST | `/hr/group/companies/export` | group: a list of the setup | CSV | `company_setup:export` | 200 | 401, 403, 404, 409, 422, 429, 503, 504 |
| POST | `/hr/group/companies/print` | group: a list of the setup | Columns, rows, count, and time as JSON | `company_setup:export` | 200 | 401, 403, 404, 409, 422, 429, 503, 504 |

- `sort`: `code`, `name`, `status`, each also with `-`. Default `name`. `cursor` and `next_cursor` leave this operation.
- Body of a report: `q`, `status`, `sort`, `ids` (unique, at most 5 000), `columns` (unique, from `code`, `name`, `status`, at least one).
- A report takes 10 calls per minute per Account and 60 per client address (S15). At most 2 reports run at once per API process (S22); the next one is 503.
- More than 5 000 rows: 422 `validation_failed` with the count and the cap. An unknown id: 404. A selected row outside the filter: 409 `invalid_state`.

## Error codes

- The 101st Company is 409 `limit_reached`.
- A taken code is 409 `code_taken` at the path `code`.
- A completion of an upload that is unknown, expired, of another Account, or of another Company is 404. A second completion is 409
  `invalid_state`.
- A completion before the file arrived is 409 `invalid_state` and can be repeated. A logo change keeps the `version` of the Company, so an open form stays usable.
- `logo_url` is null without a logo, and also while the storage is off.
- A file above 2 MB is 413, at the start by its announced size and at the completion by its bytes. A file that is no readable JPEG or PNG is 422 at the
  path `file`, and so is a JPEG with more than 30 scans, an image above 16 million pixels, and a result above 2 MB after the rewrite.
- A storage that does not answer is 503 `unavailable`.

## List query

Implemented today. The plan of the data table replaces `cursor` and the values of `sort`; see "Numbered list and reports".

| Param | Values | Default |
|---|---|---|
| `q` | 1 to 64 characters, start of the name or the code | – |
| `status` | `active`, `inactive` | – |
| `sort` | `name`; planned: `code`, `name`, `status`, each also with `-` | `name` |
| `cursor` | opaque cursor; leaves with the plan | – |
| `page` | planned: 1 to 1 000 | 1 |
| `limit` | 1 to 100 | 20 |

## Contract changes

| Date | Change | Breaking (H06) |
|---|---|---|
| 2027-01-02, planned | `GET /hr/group/companies`: kept `items`; dropped `cursor`, `next_cursor`; added `page`, `limit`, `total`, `sort` keys. Two new operations | yes; `hr-web` is the only caller and changes too |
| 2026-12-31 | New operations. `GET /hr/session` also gives `group_name`, and `logo_url` per Company | no |
