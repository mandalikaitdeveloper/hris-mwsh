# Organization — Data

Status of every item: implemented. Source of truth after the migration: `apps/api/migrations/`.

## Model

```mermaid
erDiagram
    COMPANIES ||--o{ DIVISIONS : has
    DIVISIONS ||--o{ DIVISIONS : "is above"
    DIVISIONS ||--o{ COMPANY_ROLES : has
    POSITIONS ||--o{ COMPANY_ROLES : ranks
    COMPANY_ROLES ||--o{ COMPANY_ROLE_KEYS : holds
    COMPANY_ROLES ||--o{ ACCOUNT_COMPANY_ROLES : gives
    ACCOUNTS ||--o{ ACCOUNT_COMPANY_ROLES : has
    GROUP_ROLES ||--o{ GROUP_ROLE_KEYS : holds
    GROUP_ROLES ||--o{ ACCOUNT_GROUP_ROLES : gives
    ACCOUNTS ||--o| ACCOUNT_GROUP_ROLES : has
```

Example: PT A · Division HR below Direksi · Position 2 Manager · Jabatan "HR · Manager" with "Kelola" for Pengguna · held by Sari.

## Tables

| Table | Purpose | Owner | Key constraints | Indexes |
|---|---|---|---|---|
| `divisions` | A Division, with `version` | company | `UNIQUE (company_id, id)`; FK `(company_id, parent_id)` to itself; `CHECK (parent_id <> id)`; `UNIQUE NULLS NOT DISTINCT (company_id, parent_id, lower(name))` as a unique index | the unique ones; `(company_id, parent_id)` is their prefix |
| `positions` | A Position with its rank and `version` | group | `UNIQUE (lower(name))`; `UNIQUE (rank)` deferrable; `rank >= 1` | the unique ones |
| `company_roles` | A Jabatan, with `version` | company | `UNIQUE (company_id, id)`; `UNIQUE (company_id, division_id, position_id)`; FK `(company_id, division_id)`; FK `position_id` | `(position_id)` |
| `company_role_keys` | A right of a Jabatan | company | PK `(company_id, role_id, key)`; FK `(company_id, role_id)` | – |
| `group_roles` | A Group role, with `is_system`, `first_held_at`, `version` | group | `UNIQUE (lower(name))`; one system row at most | – |
| `group_role_keys` | A right of a Group role | group | PK `(role_id, key)` | – |
| `account_company_roles` | The Jabatan of an Account in a Company | company | PK `(company_id, account_id)`; FK `(company_id, role_id)` | `(account_id)`, `(company_id, role_id)` |
| `account_group_roles` | The Group role of an Account | group | PK `account_id`; FK `role_id` | `(role_id)` |

`accounts` of the module `auth` gets a `version` and a list index `(lower(display_name), id)`. `display_name` becomes required for each Account. For an
Account with an Employee it is a stored copy of the name of the Employee: the Group searches people by name, and the policy of `employees` hides them there. The
later employee module writes both in one transaction. The migration fills an empty one with the username.

## Limits

| What | Limit | Reason |
|---|---|---|
| Levels of Divisions | 10 | BR1 |
| Divisions, Jabatan per Company | 500, 2 000 | the tree is read complete |
| Positions, Group roles | 50, 100 | lists without pages |

The numbers are proposals without a source. The service checks them under the lock of the structure.

## Normalization

| Table | Determinants | Check | Form |
|---|---|---|---|
| `divisions` | `id`; `(company_id, parent_id, lower(name))` | – | BCNF |
| `positions` | `id`, `lower(name)`, `rank` | – | BCNF |
| `company_roles` | `id`; `(company_id, division_id, position_id)` | the name is not stored: it comes from the Division and the Position | BCNF |
| `company_role_keys`, `account_company_roles` | the primary key | `company_id` also depends on `role_id`; it stays for the policy and the composite key (ADR 0009) | exception |
| `group_roles`, `group_role_keys`, `account_group_roles` | the primary key; `lower(name)` | – | BCNF |

## Delete strategy (D11)

| Table | Strategy | Reason |
|---|---|---|
| all eight | hard | only an unused row can go (BR15). The foreign keys refuse the rest, and the audit log keeps the ids |

## Data rules

- Policies: each table with a `company_id` has the policy of ADR 0009. `account_company_roles` keeps its second policy for the set Account.
  `company_role_keys` gets one too, for reads only: the rows whose Jabatan the set Account holds (ADR 0025).
- "No cycle" and "at most 10 levels" span rows, so a constraint cannot hold them. The service checks them under one advisory lock per
  Company, which every change of its structure takes first (D14).
- The triggers that protect the system role move to `group_roles` and `group_role_keys`, unchanged.
- `hris_app` has no `INSERT` of `is_system` and no `UPDATE` of `is_system` or `first_held_at` (column grants).
- A stored key that the registry does not know gives nothing.

## Migration

1. Make the new tables, policies, grants, and triggers.
2. Copy the Group roles with their ids, `is_system`, `first_held_at`, keys, and holders.
3. Drop `account_company_roles`, `role_keys`, and `roles` in their old form. No released data exists (`docs/product-context.md` → State).

The way down makes the old tables again and copies the Group roles back. `cmd/seed` builds the invented structure of the new model.
