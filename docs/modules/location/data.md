# Location — Data

Status of every item: planned. Source of truth after the migration: `apps/api/migrations/`.

## Model

```mermaid
erDiagram
    COMPANIES ||--o{ LOCATIONS : has
    LOCATIONS {
        uuid id PK
        uuid company_id FK
        text code
        text name
        text kind
        text address
        float latitude
        float longitude
        int radius_m
        text time_zone
        text status
        int version
    }
```

Example: PT A · JKT-01 · Toko Contoh Jakarta · store · point -6.200000, 106.800000 · 100 m · `Asia/Jakarta` · active.

## Tables

| Table | Purpose | Owner | Key constraints | Indexes |
|---|---|---|---|---|
| `locations` | A work location | company | `UNIQUE (company_id, id)` for later composite keys; `UNIQUE (company_id, upper(code))`; `UNIQUE (company_id, lower(name))`; the checks below | the unique ones; `(company_id, name, id)` for the list |

| Check | Rule |
|---|---|
| `code` 1 to 20, `name` 1 to 200, `address` 1 to 500 characters | BR2, BR3 |
| `kind` and `status` and `time_zone` from their closed lists | BR4, BR8, ADR 0014 |
| `latitude`, `longitude`, and `radius_m` are all null or all set | BR5, BR6 |
| `latitude` -90 to 90, `longitude` -180 to 180, `radius_m` 50 to 1000 | BR5, BR6 |

The coordinates are `DOUBLE PRECISION`. They are no money and no search key, so D12 and D20 do not apply.

## Limits

At most 500 Locations per Company, inactive ones included. It is a proposal without a source. The service counts under one advisory lock per Company
before an insert (D14).

## Normalization

| Table | Determinants | Check | Form |
|---|---|---|---|
| `locations` | `id`; `(company_id, upper(code))`; `(company_id, lower(name))` | with a point, `time_zone` also depends on the point | exception |

The exception is on purpose. The zone of a Location without a point has no other source. A new release of the zone data must not change a stored
zone silently.

## Delete strategy (D11)

| Table | Strategy | Retention | Reason |
|---|---|---|---|
| `locations` | hard, only an unused row; else inactive | none | BR10, BR11. Each later table points at `(company_id, id)` with `ON DELETE RESTRICT`, so the database refuses |

## Data rules

- Forced row level security with the policy of ADR 0009. Access only through `db.InCompany` and `db.ListRead`. The setup summary reads through its
  existing caller of `db.InCompanies`.
- Grants of `hris_app`: `SELECT`, `INSERT`, `UPDATE`, `DELETE`.
- No search text and no search result is stored in the database.
