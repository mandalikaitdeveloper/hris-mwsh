# Location — Data

Status of every item: implemented. Source of truth after the migration: `apps/api/migrations/`.

## Model

```mermaid
erDiagram
    COMPANIES ||--o{ LOCATIONS : has
    PROVINCES ||--o{ REGENCIES : contains
    REGENCIES ||--o{ DISTRICTS : contains
    DISTRICTS ||--o{ VILLAGES : contains
    DISTRICTS ||--o{ LOCATIONS : "is the place of"
    VILLAGES |o--o{ LOCATIONS : "is the place of"
    REGENCIES {
        text code PK
        text province_code FK
        text name
    }
    DISTRICTS {
        text code PK
        text regency_code FK
        text name
        tsvector search
    }
    VILLAGES {
        text code PK
        text district_code FK
        text name
        text postal_code
        tsvector search
    }
    PROVINCES {
        text code PK
        text name
        text time_zone
    }
    LOCATIONS {
        uuid id PK
        uuid company_id FK
        text code
        text name
        text kind
        text address
        text district_code FK
        text village_code FK
        text postal_code
        text phone
        float latitude
        float longitude
        int radius_m
        text time_zone
        text status
        int version
    }
```

Example: PT A · JKT-01 · Outlet Contoh Jakarta · store · Gambir, Gambir, Kota Administrasi Jakarta Pusat, 10110 · point -6.200000, 106.800000 · 100 m · `Asia/Jakarta` · active.

## Tables

| Table | Purpose | Owner | Key constraints | Indexes |
|---|---|---|---|---|
| `provinces` | The provinces with their zone | none: fixed reference data | PK `code` of 2 digits; unique `name`; `time_zone` from the closed list | the unique ones |
| `regencies` | Regencies and cities | none: fixed reference data | PK `code`; FK `province_code`; the code starts with the one of its parent | `(province_code)` |
| `districts` | Districts (kecamatan) | none: fixed reference data | PK `code`; FK `regency_code`; the same check of the code | `(regency_code)`; GIN `search` |
| `villages` | Villages (kelurahan, desa) with the postal code | none: fixed reference data | PK `code`; `UNIQUE (district_code, code)`; FK `district_code`; the same check of the code; `postal_code` of 5 digits | the unique ones; GIN `search` |
| `locations` | A work location | company | FK `district_code` to `districts`; FK `(district_code, village_code)` to `villages (district_code, code)`; `UNIQUE (company_id, id)` for later composite keys; `UNIQUE (company_id, upper(code))`; `UNIQUE (company_id, lower(name))`; the checks below | the unique ones; `(company_id, name, id)` for the list; `(district_code, village_code)` for the foreign keys |

| Check | Rule |
|---|---|
| `code` 1 to 20, `name` 1 to 200, `address` 1 to 500 characters | BR2, BR3 |
| `kind` and `status` and `time_zone` from their closed lists | BR4, BR8, ADR 0014 |
| `phone` null, or 1 to 30 characters | BR16 |
| `postal_code` null, or 5 digits | BR18 |
| `latitude`, `longitude`, and `radius_m` are all null or all set | BR5, BR6 |
| `latitude` -90 to 90, `longitude` -180 to 180, `radius_m` 50 to 1000 | BR5, BR6 |

The coordinates are `DOUBLE PRECISION`. They are no amount and no search key. The type table of D07 allows them with their range check.

## Limits

At most 500 Locations per Company, inactive ones included. It is a proposal without a source. The service counts under one advisory lock per Company
before an insert (D14).

## Normalization

| Table | Determinants | Check | Form |
|---|---|---|---|
| `provinces` | `code`; `name` | each column describes the province | BCNF |
| `regencies` | `code` | each column describes the regency | BCNF |
| `districts`, `villages` | `code` | `search` repeats the names of the levels above, because one index must cover all words | exception |
| `locations` | `id`; `(company_id, upper(code))`; `(company_id, lower(name))` | `time_zone` and `postal_code` start with the values of the region, but HR can correct them, so they are facts of the Location | BCNF |

A later change of a province does not change a stored zone.

## Provinces

The migration adds the 38 rows. The codes and names follow Kepmendagri 300.2.2-2138 of 2025, with the short names DKI Jakarta and DI Yogyakarta. The
zones follow Keppres 41/1987; the newer provinces take the zone of their origin (ASSUMPTION).

| Zone | Rows | Provinces |
|---|---|---|
| `Asia/Jakarta` | 18 | 11 Aceh, 12 Sumatera Utara, 13 Sumatera Barat, 14 Riau, 15 Jambi, 16 Sumatera Selatan, 17 Bengkulu, 18 Lampung, 19 Kepulauan Bangka Belitung, 21 Kepulauan Riau, 31 DKI Jakarta, 32 Jawa Barat, 33 Jawa Tengah, 34 DI Yogyakarta, 35 Jawa Timur, 36 Banten, 61 Kalimantan Barat, 62 Kalimantan Tengah |
| `Asia/Makassar` | 12 | 51 Bali, 52 Nusa Tenggara Barat, 53 Nusa Tenggara Timur, 63 Kalimantan Selatan, 64 Kalimantan Timur, 65 Kalimantan Utara, 71 Sulawesi Utara, 72 Sulawesi Tengah, 73 Sulawesi Selatan, 74 Sulawesi Tenggara, 75 Gorontalo, 76 Sulawesi Barat |
| `Asia/Jayapura` | 8 | 81 Maluku, 82 Maluku Utara, 91 Papua, 92 Papua Barat, 93 Papua Selatan, 94 Papua Tengah, 95 Papua Pegunungan, 96 Papua Barat Daya |

A new province is a new migration. The app never changes this table.

## Regions below the province

- The rows come from `db/wilayah.sql` and `db/wilayah_kodepos.sql` of the two sources in the README, without spaces around a name. Both files name Kepmendagri
  300.2.2-2138 of 2025. The repo keeps codes, names, and postal codes as one text file beside the migrations, with the MIT notices of both sources.
- A migration in Go loads that file, because `sqlc` and the rule scan read each SQL migration.
- A test checks the counts 514, 7 285, and 83 762, the SHA-256 of the file, and the rows of AC18 to AC20.
- `search` holds the words of the own name, the names above it, and the postal code, with the configuration `simple`.
- A new release of the list is a new migration. A code that a Location uses is never removed.

## Delete strategy (D11)

| Table | Strategy | Retention | Reason |
|---|---|---|---|
| `locations` | hard, only an unused row; else inactive | none | BR10, BR11. Each later table points at `(company_id, id)` with `ON DELETE RESTRICT`, so the database refuses |
| `provinces`, `regencies`, `districts`, `villages` | never by the app | none | only a migration changes it |

## Data rules

- `locations` has forced row level security with the policy of ADR 0009. Access only through `db.InCompany` and `db.ListRead`. The setup summary reads through its
  existing caller of `db.InCompanies`.
- Grants of `hris_app` on `locations`: `SELECT`, `INSERT`, `DELETE`, and `UPDATE` of its changeable columns only. `company_id` is not one of them.
- The four region tables have no Company, so they have no policy. `hris_app` has `SELECT` only. D20 does not apply to them.
- No search text and no search result is stored in the database.
