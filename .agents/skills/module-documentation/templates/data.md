# <Module name> — Data

Source of truth after the migration: `apps/api/migrations/`. This file shows the model and the decisions, not every
column type. The names below are an example.

## Model

```mermaid
erDiagram
    COMPANIES ||--o{ DIVISIONS : has
    DIVISIONS ||--o{ EMPLOYEES : groups
    DIVISIONS {
        uuid id PK
        uuid company_id FK
        text name
        timestamptz archived_at
    }
```

## Tables

`Owner` is `company` (has `company_id` and row level security, D16) or `group`.

| Table | Purpose | Owner | Key constraints | Indexes | Status |
|---|---|---|---|---|---|
| `divisions` | <purpose> | company | `UNIQUE (company_id, name)` | `(company_id, name, id)` | planned |

A unique index on Company data starts with `company_id` (ADR 0009).

## Normalization

One row per table (`backend-database`). Name the reason of each stored derived value.

| Table | Determinants | Check | Form |
|---|---|---|---|
| `divisions` | `id`, `(company_id, name)` | <what each column depends on> | BCNF |

## Delete strategy (D11)

| Table | Strategy | Retention | Reason |
|---|---|---|---|
| `divisions` | <hard, soft, or never> | <period, or –> | <reason> |

## Data rules

- <invariant the database enforces, for example a CHECK or a foreign key (D13)>
