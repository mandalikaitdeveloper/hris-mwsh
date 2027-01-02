# <Module name> — API

After the contract lock, `apps/api/openapi.json` is the source of truth. This file lists operations, permissions,
and error cases. It does not copy DTO fields.

`/hr/<module>` serves `hr-web` for the active Company (`X-Company-Id`). `/hr/group/<module>` serves its Group mode.
`/me/<module>` serves the own rows of the signed-in person for `employee-web`, and later a native app (ADR 0005, 0008).
A session of one audience gets 401 on the other group (S20). Delete the rows that the module does not
need.

| Method | Path | Mode | Purpose | Permission | Success | Errors | Status |
|---|---|---|---|---|---|---|---|
| GET | `/hr/<module>` | company | List, numbered or keyset (D10) | `<read key>` | 200 | 401, 403, 404, 504 | planned |
| POST | `/hr/<module>` | company | Create | `<write key>` | 201 | 401, 403, 404, 409, 422 | planned |
| POST | `/hr/group/<module>` | group: <setup reason> | <setup task for several Companies> | `<own group key>` | 200 | 401, 403, 404, 422 | planned |
| GET | `/me/<module>` | own rows | Own records of the person | session only | 200 | 401 | planned |

A Company that the Account may not use answers 404, never 403 (S09).

## Options endpoints

Only when another module needs a choice from this one (S27, `rbac`). The answer holds `id`, `label`, and `hint`.

| Path | Used by task | Fields behind the label | Status |
|---|---|---|---|
| `/hr/<module>/options` | <key that lists this reference> | <names only; a personal field needs a reason> | planned |

## List query

| Param | Values | Default |
|---|---|---|
| `sort` | `created_at`, `name` (fixed list, D05) | `created_at` |
| `page`, `limit` (numbered) | 1–1 000; 1–100 | 1, 20 |
| `cursor`, `limit` (keyset) | opaque cursor; 1–100 | –, 20 |

## Contract changes

| Date | Change | Breaking (H06) | Plan |
|---|---|---|---|
| YYYY-MM-DD | <change> | no | [plan](../../plans/YYYY-MM-DD-<topic>.md) |
