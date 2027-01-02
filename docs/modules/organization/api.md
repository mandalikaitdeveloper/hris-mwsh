# Organization — API

Status of every operation: implemented. After the contract lock, `apps/api/openapi.json` is the source of truth.

Most operations have two addresses with one service behind them:

- Company mode: `/hr/organization/…`, the Company of `X-Company-Id`, keys `organization:*`.
- Group mode: `/hr/group/companies/{company_id}/organization/…`, keys `organization_setup:*`. Setup reason: one place prepares the structure of
  each Company. The service checks that the Company exists and is active, else 404.


## People: numbered list and reports

Status: planned ([plan](../../plans/2027-01-02-data-table.md)). Rules: [ADR 0028](../../architecture/0028-numbered-lists-and-reports.md). The code is in the module `auth`.

| Method | Path | Mode | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|---|
| POST | `/hr/accounts/search` | company | The list becomes numbered: body `page`, `limit`, `sort`; answer `items`, `total`, `page`, `limit` | `account:read` | 200 | 401, 403, 404, 422, 504 |
| POST | `/hr/group/accounts/search` | group: access in several Companies | The same | `account_setup:read` | 200 | 401, 403, 404, 422, 504 |
| POST | `/hr/accounts/export`, `/hr/accounts/print` | company | CSV, or JSON for the print page | `account:export` | 200 | 401, 403, 404, 409, 422, 429, 503, 504 |
| POST | `/hr/group/accounts/export`, `/hr/group/accounts/print` | group: a check of the access in every Company | The same; `company_id` is optional | `account_setup:export` | 200 | 401, 403, 404, 409, 422, 429, 503, 504 |

- `sort`: `username`, `name`, each also with `-`. Default `name`. The role is no sort key: it joins after the page is read.
- Body of a report: the filters of the list, `sort`, `ids` (unique, at most 5 000), `columns` (unique, at least one) from `username`, `name`, `role`, `access`.
- The email is in no report. The limits, the cap, and the refusals equal those of the [Companies](../company/api.md).
- Contract change (H06): kept `items`; dropped `cursor` and `next_cursor`; added `page`, `limit`, `total`, `sort`. `hr-web` is the only caller and changes too.

## Structure, in both modes

| Method | Path below the base | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|
| GET | `/` | The tree: Divisions, Jabatan, counts | read | 200 | 401, 403, 404 |
| POST | `/divisions` | Add | write | 201 | 401, 403, 404, 409, 422 |
| PATCH | `/divisions/{id}` | Rename or move | write | 200 | 401, 403, 404, 409, 422 |
| DELETE | `/divisions/{id}` | Delete an empty one | delete | 204 | 401, 403, 404, 409 |
| POST | `/roles` | Add a Jabatan, without rights | write | 201 | 401, 403, 404, 409, 422 |
| GET | `/roles/{id}` | Rights with the catalog, first 20 holders | read | 200 | 401, 403, 404 |
| PUT | `/roles/{id}/keys` | Replace the rights, with a reason code | grant | 200 | 401, 403, 404, 409, 422 |
| DELETE | `/roles/{id}` | Delete one without a holder | delete | 204 | 401, 403, 404, 409 |

## Group mode only

| Method | Path | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|
| POST | `/hr/group/organization/copy/preview` | What a copy adds and skips | `organization_setup:write` | 200 | 401, 403, 404, 422 |
| POST | `/hr/group/organization/copy` | Copy, all or nothing | `organization_setup:write`; rights also need `:grant` | 200 | 401, 403, 404, 409, 422 |
| GET | `/hr/group/positions` | The ranked list | `organization_setup:read` | 200 | 401, 403 |
| POST | `/hr/group/positions` | Add at the end | `organization_setup:write` | 201 | 401, 403, 409, 422 |
| PATCH | `/hr/group/positions/{id}` | Rename | `organization_setup:write` | 200 | 401, 403, 404, 409, 422 |
| PUT | `/hr/group/positions/order` | New order: each Position with the `version` that was read | `organization_setup:write` | 200 | 401, 403, 409, 422 |
| DELETE | `/hr/group/positions/{id}` | Delete an unused one | `organization_setup:delete` | 204 | 401, 403, 404, 409 |
| GET | `/hr/group/roles` | Group roles with their counts | `group_role:read` | 200 | 401, 403 |
| POST | `/hr/group/roles` | Add, without rights | `group_role:write` | 201 | 401, 403, 409, 422 |
| GET | `/hr/group/roles/{id}` | Rights with the catalog, first 20 holders | `group_role:read` | 200 | 401, 403, 404 |
| PATCH | `/hr/group/roles/{id}` | Rename | `group_role:write` | 200 | 401, 403, 404, 409, 422 |
| PUT | `/hr/group/roles/{id}/keys` | Replace the rights, with a reason code | `group_role:grant` | 200 | 401, 403, 404, 409, 422 |
| DELETE | `/hr/group/roles/{id}` | Delete one without a holder | `group_role:delete` | 204 | 401, 403, 404, 409 |

## People, owned by the module `auth`

| Method | Path, Company and Group | Purpose | Permission | Success | Errors |
|---|---|---|---|---|---|
| POST | `/hr/accounts/search`, `/hr/group/accounts/search` | List, keyset. A POST, because the text holds names | `account:read`, `account_setup:read` | 200 | 401, 403, 404, 422, 504 |
| POST | `/hr/accounts`, `/hr/group/accounts` | Add a person; the answer holds the link token once | `account:write`, `account_setup:write` | 201 | 401, 403, 404, 409, 422, 429, 503 |
| GET | `/hr/accounts/{id}`, `/hr/group/accounts/{id}` | One person | read | 200 | 401, 403, 404 |
| PATCH | the same | Change name and email. A sent email counts in the limit of adding | write | 200 | 401, 403, 404, 409, 422, 429, 503 |
| PUT, DELETE | `/hr/accounts/{id}/role`, `/hr/group/accounts/{id}/companies/{company_id}/role` | Give, replace, or take a Jabatan | write; a Jabatan with rights also needs the check below | 200, 204 | 401, 403, 404, 409, 422 |
| PUT, DELETE | `/hr/group/accounts/{id}/group-role` | Give, replace, or take the Group role | `account_setup:write` | 200, 204 | 401, 403, 404, 409, 422 |

**Second check for a Jabatan with rights** (S14, `flow.md` → Who may give which right). It covers `PUT` and `DELETE` of a Jabatan and `POST …/accounts`:

- Company mode: the actor holds each right that is given or taken.
- Group mode: the actor holds `organization_setup:grant`. `account_setup:write` alone gives only a Jabatan without rights.
- A refusal is 403 `permission_denied`, and nothing changes. The options list offers only what the actor may give.

A change that gives or takes rights in the Group mode needs a reason code (BR18): in the body of a `PUT` or `POST`, as a query parameter of a `DELETE`.

**Rules for people**

- Each change of a person sends the `version` of the Account, a change of a Jabatan or a Group role included; a `DELETE` sends it as a query parameter. Each one raises it (D12).
- Adding a person and changing an email: 30 per minute per Account together (S15).
- The search finds a part of the name or the start of the username, never an email.
- When HR of a Company takes the Jabatan of a person without an Employee, that person leaves the list there. Only the Group can add the person again.
- The own Account is 403 in each change here (BR8). A closed Account is 409 `invalid_state`; only taking a role stays possible.
- A new person in the Group mode needs a Jabatan or a Group role, else 422 at `roles`. The same Company twice is 422 too.
- `name_from_employee` says that the name comes from the Employee, so it cannot change here. In the Company mode it speaks of an Employee of this Company only (BR17).
- In the Company mode, an Employee of another Company counts as access beyond this Company: 403 for each change, link, and end of sessions (AB6).
- The cursor of the list holds the id of the last Account and no name (FS11). It leaves with the plan of the data table.
- The detail in the Group mode shows active Companies. A Jabatan in an inactive one stays stored.

The operations for links, sessions, and the second factor exist (`../auth/api.md`).

## Options endpoints

| Path | Used by task | Fields behind the label |
|---|---|---|
| `/hr/organization/roles/options`, `/hr/group/companies/{company_id}/organization/roles/options` | `account:read`, `account:write`; `account_setup:read`, `account_setup:write` | "Division · Position"; no hint |
| `/hr/group/roles/options` | `account_setup:write` | name of the Group role |
| `/hr/group/companies/options` | `organization_setup:read`, `account_setup:read` | name and code of the Company |

The Positions of the form "Tambah Jabatan" come with `GET …/organization`: the same module owns them.

## Request rules

- `PATCH`: each field is optional except `version`. A missing field stays.
- `reason` for a change of rights: `first_setup`, `duty_added`, `duty_removed`, `wrong_data`, `other`. A missing or unknown one is 422.
- The options endpoints have the rate limit of `../company/api.md` → Request rules.

## Error codes

Each operation with an id in its path also answers 422 for a malformed one, and each long read 504. The tables leave both out.

| Code | Status | Meaning |
|---|---|---|
| `name_taken` | 409 | Division among its siblings, Position, or Group role |
| `division_cycle` | 409 | The new parent is the Division itself or below it |
| `role_exists` | 409 | The pair of Division and Position exists |
| `in_use` | 409 | A sub-Division, a Jabatan, or a holder still points at it |
| `limit_reached` | 409 | A limit of `data.md` |
| `email_taken` | 409 | The email belongs to another Account |
| `system_role` | 409 | A change of the system role |
| `permission_denied` | 403 | A missing key, a right that the actor may not give, or the own rights |

A right that the registry does not know is 422 at the path `keys`. A level without "Lihat" is 422 too.

## Contract changes

| Date | Change | Breaking (H06) |
|---|---|---|
| 2026-12-31 | `GET /hr/session` gives the open references: `references` for the claimed Company, `group_references` for the Group mode (S27) | no |
| 2026-12-31 | New operations. `/hr/session` lists only Companies in which the person holds a right | no: the fields stay |
