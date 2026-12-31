# Auth — Data

Source of truth after the migration: `apps/api/migrations/`. Status of every table: implemented.

## Model

```mermaid
erDiagram
    COMPANIES ||--o{ EMPLOYEES : employs
    ACCOUNTS ||--o| ACCOUNT_EMPLOYEES : "is bound by"
    EMPLOYEES ||--o| ACCOUNT_EMPLOYEES : "is bound by"
    ACCOUNTS ||--o{ ACCOUNT_COMPANY_ROLES : has
    COMPANIES ||--o{ ACCOUNT_COMPANY_ROLES : in
    ACCOUNTS ||--o| ACCOUNT_GROUP_ROLES : has
    ROLES ||--o{ ACCOUNT_COMPANY_ROLES : gives
    ROLES ||--o{ ACCOUNT_GROUP_ROLES : gives
    ROLES ||--|{ ROLE_KEYS : holds
    ACCOUNTS ||--o{ SESSIONS : opens
    ACCOUNTS ||--o{ ACCESS_LINKS : gets
    ACCOUNTS ||--o{ SIGN_IN_CHALLENGES : starts
    ACCOUNTS ||--o| SECOND_FACTORS : has
    ACCOUNTS ||--o{ RECOVERY_CODES : holds
    ACCOUNTS ||--o{ TRUSTED_DEVICES : trusts
    SESSIONS ||--o{ HANDOFF_KEYS : makes
```

Example: Account `sri` · Sari · Employee 0007 of PT A · role "Staf HR" in PT A · no Group role.

## Tables

| Table | Module | Purpose | Owner | Key constraints | Indexes |
|---|---|---|---|---|---|
| `companies` | company | A Company of the Group | group | `UNIQUE (code)`; status `active`, `inactive` | – |
| `employees` | employee | Basic Employee: number, name, phone, status | company | `UNIQUE (company_id, id)`, `UNIQUE (company_id, number)`; status `active`, `inactive` | the unique ones |
| `accounts` | auth | One sign-in: username, email, display name, password hash, status | group | `UNIQUE (username)`, `CHECK (username ~ '^[a-z]{3}$')`; `UNIQUE (email)`, `CHECK (email = lower(email))`; status `active`, `closed`; the hash is null until the activation | the unique ones |
| `account_employees` | auth | Binds an Account to its Employee | company | ADR 0015: PK `account_id`, `UNIQUE (company_id, employee_id)`, composite FK to `employees` | – |
| `roles` | auth | A named set of keys with one scope | group | scope `company`, `group`; `UNIQUE (scope, name)`, `UNIQUE (id, scope)`; `is_system` only with scope `group`, and one such row at most (partial unique index) | – |
| `role_keys` | auth | The keys of a role | group | PK `(role_id, key)` | – |
| `account_company_roles` | auth | The role of an Account in one Company | company | PK `(company_id, account_id)`; `scope` fixed to `company` with FK `(role_id, scope)` | `(account_id)`, `(role_id, scope)` |
| `account_group_roles` | auth | The Group role of an Account | group | PK `account_id`; `scope` fixed to `group` with FK `(role_id, scope)` | `(role_id, scope)` |
| `sessions` | auth | One session of one audience, with `password_at` | group | `UNIQUE (token_hash)`; audience `hr`, `employee`; `expires_at > created_at`; only an `employee` session may have no `expires_at` | `(account_id)`, `(expires_at)` |
| `sign_in_challenges` | auth | A proven password that waits for the second factor, with `password_at` and `needs_password` | group | `UNIQUE (token_hash)`; kind `code`, `setup`; `attempts` 0 to 5 | `(account_id)`, `(expires_at)` |
| `second_factors` | auth | The sealed secret, `confirmed_at`, the last used time step | group | PK `account_id` | – |
| `trusted_devices` | auth | Hash of a device token, label, last use, end | group | `UNIQUE (token_hash)`; `expires_at > created_at` | `(account_id)`, `(expires_at)` |
| `recovery_codes` | auth | Hash of one recovery code | group | PK `(account_id, code_hash)` | – |
| `access_links` | auth | Hash of a link, purpose, end, use, void, and the rights of the person at the issue | group | `UNIQUE (token_hash)`; purpose `activate`, `reset`; not both used and voided; one open link: `UNIQUE (account_id) WHERE used_at IS NULL AND voided_at IS NULL` | `(account_id)`, `(expires_at)` |
| `handoff_keys` | auth | One-time key for the change between the apps | group | `UNIQUE (token_hash)`; target audience | `(session_id)`, `(expires_at)` |

`audit_logs` and the River tables come with the platform. A table with owner `group` has no `company_id` and no policy. Only the
module that owns a table reads or writes it (A02).

## Normalization

| Table | Determinants | Check | Form |
|---|---|---|---|
| `companies` | `id`, `code` | each column describes the Company | BCNF |
| `employees` | `id`, `(company_id, number)` | the basic columns have no history yet. A later history of division or salary gets its own table (D19) | BCNF |
| `accounts` | `id`, `username`, `email` | `display_name` is the name of an Account without an Employee. With one, the name of the Employee is shown | BCNF |
| `account_employees` | `account_id`, `(company_id, employee_id)` | `company_id` also depends on `employee_id`; it stays for the policy and the composite key (ADR 0009) | exception |
| `roles`, `role_keys` | `id`; `(role_id, key)` | – | BCNF |
| `account_company_roles`, `account_group_roles` | the primary key | `scope` is a constant that backs the foreign key | exception |
| `sessions`, `sign_in_challenges`, `access_links`, `handoff_keys`, `trusted_devices` | `id`, `token_hash` | – | BCNF |
| `second_factors`, `recovery_codes` | the primary key | – | BCNF |

## Delete strategy (D11)

| Table | Strategy | Retention | Reason |
|---|---|---|---|
| `companies`, `employees`, `accounts` | never | – | later records name them; they become inactive or closed |
| `account_employees`, role tables | hard | – | the audit log keeps the change |
| `sessions`, `access_links`, `trusted_devices` | hard, by a job | 30 days after the end | support questions about a recent sign-in |
| `sign_in_challenges`, `handoff_keys` | hard, by a job | 1 day after the end | no later use |
| `second_factors`, `recovery_codes` | hard | at a reset | a secret has no history |

## Data rules

- Every token and code is stored as a hash: SHA-256 for 32 random bytes, HMAC-SHA-256 with a server key for a recovery code.
- The secret of the second factor is sealed with AES-256-GCM. The additional data is table, column, and Account id. The key comes from
  the environment, never from the database.
- Grants of `hris_app`: no `UPDATE` of a role except `updated_at`, which the lock of its row needs; no `INSERT` of an Account or a Group role; no `DELETE` on `companies`, `employees`, `accounts`; `INSERT` and `SELECT` only on `audit_logs`; the worker
  deletes ended rows of the job tables.
- `account_company_roles` has the same two policies as `account_employees`: one for the set Company, for reads and writes, and one for the
  set Account, for reads only (ADR 0022). A policy test covers: only the Account, only the Company, nothing.
- The system role has no rows in `role_keys`: the service takes all keys from the registry. A trigger refuses a delete of its row, a row in
  `role_keys` for it, and each update except one: `first_held_at` from null to a time. `hris_app` has no `UPDATE` of that column.
- "At least one active holder" (BR28) spans rows, so a constraint cannot hold it. Each change that can take a holder away first locks the row of
  the system role in `roles`, then counts the active holders (D14).
- The open-link index does not know the time. So the issue of a link first voids each open link of the Account, an expired one included,
  in the same transaction and under the lock of the Account row. The cleanup job voids nothing.
- `sessions.password_at` is the time when the person typed the password. A handoff copies it and never renews it (BR9).
