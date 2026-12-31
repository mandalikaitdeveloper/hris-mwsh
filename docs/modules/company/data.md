# Company — Data

Status of every item: planned, except the present `companies`. Source of truth after the migration: `apps/api/migrations/`.

## Model

```mermaid
erDiagram
    COMPANIES ||--o{ FILE_UPLOADS : receives
    ACCOUNTS ||--o{ FILE_UPLOADS : starts
    GROUP_PROFILE {
        boolean id PK
        text name
        integer version
    }
    COMPANIES {
        uuid id PK
        text code
        text name
        text address
        text phone
        text email
        text logo_key
        text status
    }
```

Example: Group "Grup Contoh" · PT A, code PTA, active, with a logo.

## Tables

| Table | Purpose | Owner | Key constraints | Indexes |
|---|---|---|---|---|
| `group_profile` | The one row with the name of the Group | group | PK `id` with `CHECK (id)`, so one row at most; name 1 to 200 | – |
| `companies` | New: `address` up to 500, `phone` up to 30, `email` up to 254, `logo_key` | group | the unique code becomes `UNIQUE (upper(code))` | `(name, id)` for the list |
| `file_uploads` | One started transfer: purpose, both keys, size, type, end, completion. Owned by `platform/filestore` | company | `UNIQUE (temporary_key)`, `UNIQUE (final_key)`; `size_bytes > 0`; purpose `company_logo` | `(company_id, account_id)`, `(expires_at)` |

## Normalization

| Table | Determinants | Check | Form |
|---|---|---|---|
| `group_profile` | `id` | one row | BCNF |
| `companies` | `id`, `upper(code)` | each column describes the Company | BCNF |
| `file_uploads` | `id`, each key | each column describes one transfer | BCNF |

## Delete strategy (D11)

| Table | Strategy | Retention | Reason |
|---|---|---|---|
| `group_profile`, `companies` | never | – | BR6; every later record names the Company |
| `file_uploads` | hard, by a job | 1 day after the end or the completion | no later use |

## Data rules

- `file_uploads` has `company_id NOT NULL`, forced row level security with the policy of ADR 0009, and is reached only through `db.InCompany`
  (D16). Its cleanup job loops over the Companies, one transaction each. A Group operation sets the Company of its path.
- `logo_key` changes only in the completion and in the removal. The browser never sends a key.
- Grants of `hris_app`: `INSERT`, `UPDATE` on `companies` and `group_profile`; no `DELETE` on both.
- `companies` has no policy, because it is the Company itself. So each Company operation filters by the checked Company (S09).
