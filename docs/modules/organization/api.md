# Organization — API

Status of every operation: planned. After the contract lock, `apps/api/openapi.json` is the source of truth.

Most operations have two addresses with one service behind them:

- Company mode: `/hr/organization/…`, the Company of `X-Company-Id`, keys `organization:*`.
- Group mode: `/hr/group/companies/{company_id}/organization/…`, keys `organization_setup:*`. Setup reason: one place prepares the structure of
  each Company. The service checks that the Company exists and is active, else 404.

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
| POST | `/hr/accounts`, `/hr/group/accounts` | Add a person; the answer holds the link token once | `account:write`, `account_setup:write` | 201 | 401, 403, 404, 409, 422, 429 |
| GET | `/hr/accounts/{id}`, `/hr/group/accounts/{id}` | One person | read | 200 | 401, 403, 404 |
| PATCH | the same | Change name and email | write | 200 | 401, 403, 404, 409, 422 |
| PUT, DELETE | `/hr/accounts/{id}/role`, `/hr/group/accounts/{id}/companies/{company_id}/role` | Give, replace, or take a Jabatan | write; a Jabatan with rights also needs the check below | 200, 204 | 401, 403, 404, 409, 422 |
| PUT, DELETE | `/hr/group/accounts/{id}/group-role` | Give, replace, or take the Group role | `account_setup:write` | 200, 204 | 401, 403, 404, 409, 422 |

**Second check for a Jabatan with rights** (S14, `flow.md` → Who may give which right). It covers `PUT` and `DELETE` of a Jabatan and `POST …/accounts`:

- Company mode: the actor holds each right that is given or taken.
- Group mode: the actor holds `organization_setup:grant`. `account_setup:write` alone gives only a Jabatan without rights.
- A refusal is 403 `permission_denied`, and nothing changes. The options list offers only what the actor may give.

The body of a `PUT` or `DELETE` that gives or takes rights in the Group mode holds a reason code (BR18).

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
