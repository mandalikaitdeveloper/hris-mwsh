# Employee — Data

Status of every item: planned. Source of truth after the migration: `apps/api/migrations/`.

## Model

```mermaid
erDiagram
    COMPANIES ||--o{ EMPLOYEES : employs
    EMPLOYEES ||--|{ EMPLOYEE_PERIODS : "works in"
    EMPLOYEE_PERIODS ||--|{ EMPLOYEE_TERMS : "on terms"
    EMPLOYEES ||--|{ EMPLOYEE_ROLES : holds
    COMPANY_ROLES ||--o{ EMPLOYEE_ROLES : "is held by"
    EMPLOYEES ||--|{ EMPLOYEE_LOCATIONS : "works at"
    LOCATIONS ||--o{ EMPLOYEE_LOCATIONS : "is used by"
    EMPLOYEES ||--|| EMPLOYEE_PERSONAL : has
    EMPLOYEES ||--o{ EMPLOYEE_PTKP : "per year"
    EMPLOYEES ||--|{ EMPLOYEE_IDENTITIES : "is known by"
    EMPLOYEES ||--o| EMPLOYEE_BANK_ACCOUNTS : "is paid to"
    EMPLOYEES ||--o{ BANK_ACCOUNT_CHANGES : "waits for"
    EMPLOYEES ||--o{ EMPLOYEE_TRANSFERS : "moves by"
    BANKS ||--o{ EMPLOYEE_BANK_ACCOUNTS : keeps
    EMPLOYEES ||--o| ACCOUNT_EMPLOYEES : "is bound by"
    ACCOUNTS ||--o| ACCOUNT_EMPLOYEES : "is bound by"
```

Example: PT A · FLA-0008 · Budi · period from 2027-01-04 · Kontrak until 2029-01-03 · "Gudang · Staff", from 2027-02-01 "Gudang · Supervisor" · main
Location JKT-01 · NIK ending in 4821 · bank account ending in 7730.

## Tables

Each table with the owner `company` has forced row level security (D16), `UNIQUE (company_id, id)` where a row has an id, and composite foreign keys.

| Table | Module | Purpose | Owner | Key constraints | Indexes |
|---|---|---|---|---|---|
| `employees` | employee | The person in this Company: number, name, phone, `version`, `erased_at`. The column `status` goes away: the period decides | company | `UNIQUE (company_id, upper(number))` | `(company_id, name, id)`; the unique one |
| `employee_number_formats` | employee | Prefix and number of digits. Without a row: the code of the Company with "-" and 4 digits; no prefix when that is longer than 10 characters | company | PK `company_id`; prefix 0 to 10 characters; digits 3 to 6 | – |
| `employee_periods` | employee | One employment: first day, last day, reason of the end, and both instants | company | no overlap per Employee; `last_day >= start_date`; the last day and the reason are both set or both null | `(company_id, ends_at)` for the job |
| `employee_terms` | employee | Kind, `valid_from` and `valid_to` (the days on which the kind holds), `end_date` (the agreed end), probation, vendor, registration, `extends_id`. The kind goes on after the agreed end until HR ends or extends it | company | no overlap per Employee; FK to the period; vendor exactly for Outsourcing; end date for Kontrak and Magang; probation only for Tetap | `(company_id, end_date)` |
| `employee_roles` | organization | The Jabatan of an Employee with dates and instants | company | no overlap per Employee; FK `(company_id, role_id)` | `(company_id, role_id)` |
| `account_company_roles` | organization | Now only the Jabatan for access of a person of another Company (BR20) | company | as today | as today |
| `employee_locations` | employee | Main and additional Locations with dates | company | no overlap of two main ones per Employee; no overlap of one Location per Employee; FK `(company_id, location_id)` with `RESTRICT` | `(company_id, location_id)` |
| `employee_personal` | employee | Citizenship, sex, birth, address, marital status, religion, emergency contact | company | PK `(company_id, employee_id)`; closed lists; the contact has all three fields or none | – |
| `employee_ptkp` | employee | PTKP status per tax year | company | PK `(company_id, employee_id, year)`; closed list | – |
| `employee_identities` | employee | NIK, passport number, or NPWP: sealed value and digest | company | PK `(company_id, employee_id, kind)`; `UNIQUE (company_id, kind, digest)` for NIK and passport number | the unique ones |
| `banks` | employee | Names of the banks | none: fixed reference data | PK `code` | – |
| `employee_bank_accounts` | employee | The valid account: bank, sealed number, digest, holder | company | PK `(company_id, employee_id)`; `UNIQUE (company_id, bank_code, digest)` | the unique ones |
| `bank_account_changes` | employee | A proposal and its decision | company | one open per Employee (partial unique); one open per account (partial unique); `decided_by <> proposed_by`; decision fields match the status | `(company_id, status, created_at)` |
| `employee_transfers` | employee | A move: target Company, new record, first day and its instant, status | company: the source | one planned per Employee (partial unique); target other than the source; FK `(to_company_id, new_employee_id)` | `(company_id, status, starts_at)` |
| `account_employees` | auth | Exists (ADR 0015): binds an Account to its Employee. A move changes the row | company | PK `account_id`; `UNIQUE (company_id, employee_id)`; FK `(company_id, employee_id)` | the unique ones |
| `accounts` | auth | Gets `closes_at`: from this instant no session works | group | – | – |

"No overlap" is a unique constraint with `WITHOUT OVERLAPS` on the range of the dates (D19). The one for the main Location is an exclusion constraint,
because it holds for main rows only. Both need the extension `btree_gist`.

## Named constraints (D13)

| Invariant | Constraint | Second guard (`flow.md` → Locks) |
|---|---|---|
| One number per Company, for ever (BR2) | `employees_company_id_number_uq` | lock 4 |
| One identity number per Company (BR5) | `employee_identities_digest_uq` | – |
| One bank account per Company (BR34) | `employee_bank_accounts_digest_uq`; `bank_account_changes_open_digest_uq` | lock 4 for the pair of tables |
| Periods do not overlap (BR24) | `employee_periods_span_uq` | lock 5 |
| One kind on each day (BR12) | `employee_terms_span_uq` | lock 5 for a gap |
| One Jabatan on each day (BR16) | `employee_roles_span_uq` | lock 5 for a gap |
| One main Location on each day (BR17) | `employee_locations_main_ex`; each Location once: `employee_locations_span_uq` | lock 5 for a gap |
| Vendor, end date, and probation fit the kind (BR12, BR13, BR15) | `employee_terms_vendor_ck`, `employee_terms_end_ck`, `employee_terms_probation_ck` | – |
| The last day and its reason come together (BR23) | `employee_periods_end_ck` | – |
| One open proposal (BR11) | `bank_account_changes_open_uq` | lock 5 |
| The proposer does not decide (BR10) | `bank_account_changes_decider_ck` | the service, for the owner of the account |
| One planned move (BR25) | `employee_transfers_planned_uq` | lock 5 |
| One Employee per Account, and one Account per Employee (BR22) | the two keys of `account_employees` | lock 2. That each working Employee has one is a check of the service and a test: a person who moved away has none |

## Erasure (BR31)

The job sets `employees.phone` to null and `erased_at` to the time. It deletes the rows of the Employee in `employee_personal`, `employee_ptkp`,
`employee_identities`, `employee_bank_accounts`, and `bank_account_changes`. `auth` removes the email of the closed Account in the same transaction. The name, the number,
and the dated work rows stay. An Account that moved to another Company keeps its email.

## Dates and instants

- A person enters a day. The server also stores the instant at which the day starts or ends, in the zone of the main Location of that day (D18, ADR 0014).
  `platform/localtime` computes it. This module builds that package.
- Rights and sessions compare the instant with the time of the server. So no request has to find a zone.
- A later correction of the zone of a Location does not change a stored instant. A new main Location computes each instant again that has not passed.

## Sealed numbers ([ADR 0016](../../architecture/0016-sensitive-columns.md))

- NIK, passport number, NPWP, and bank account number are sealed with `platform/sealed`. The place is table, column, and Company id with Employee id and kind.
- The digest is HMAC-SHA-256 over the Company id, the kind, and the normalized number, with an own key. So equal numbers of two Companies have
  different digests.
- Two new settings: the keys of the box with their numbers, and the key of the digest. They differ from the ones of the second factor.
- The masked form comes from the opened value on the server. The last digits are not stored.

## Normalization

| Table | Determinants | Check | Form |
|---|---|---|---|
| `employees` | `id`; `(company_id, upper(number))` | `name` is also in `accounts.display_name`, written in one transaction (`organization/data.md`) | BCNF |
| `employee_periods`, `employee_roles` | `id`; Employee with the first day | the instants derive from the day and a zone, and stay as they were at the save | exception |
| `employee_terms`, `employee_locations` | `id`; Employee, and the Location, with the first day | – | BCNF |
| `employee_personal`, `employee_ptkp`, `employee_identities`, `employee_bank_accounts` | the primary key | the digest derives from the number, because a sealed value cannot be compared | exception |
| `bank_account_changes`, `employee_transfers` | `id` | – | BCNF |
| `banks`, `employee_number_formats` | the primary key | – | BCNF |

## Delete strategy (D11)

| Table | Strategy | Retention | Reason |
|---|---|---|---|
| `employees`, `employee_periods`, `employee_transfers` | never | the number and the name stay | later records name them (BR33) |
| `employee_roles`, `employee_locations`, `employee_terms` | hard, only a row that has not started | – | a passed row is history |
| `employee_personal`, `employee_ptkp`, `employee_identities`, `employee_bank_accounts`, `bank_account_changes` | hard, by the job of BR31 | 10 years after the last day | owner |
| `banks` | never by the app | – | a migration changes it |

## Banks

The 105 rows come from the list of commercial and sharia banks of OJK, June 2026
(<https://ojk.go.id/en/kanal/perbankan/data-dan-statistik/Pages/Daftar-Alamat-Kantor-Pusat-Bank-Umum-Dan-Syariah.aspx>, read 2027-01-02). Each code equals the one in a table of a large bank of March 2026. The short names
are common names, not official ones. A sharia unit of a bank has the code of its parent and no row. The list changes with each merger: a later change is a new migration, and a code that a record uses stays.

## Limits

| What | Limit | Reason |
|---|---|---|
| Employees per Company | 10 000, people who left included | proposal; the largest Company has 500 to 2 000 (user) |
| Dated rows per Employee | 200 per table | proposal; the history is read complete |
| Accounts of the Group | 17 576 usernames | three letters (BR21 of `auth`); each Employee takes one for ever |

## Data rules

- Grants of `hris_app`: no `DELETE` on the tables with "never"; no `UPDATE` of `company_id`, `employee_id`, or a sealed value of a proposal.
- `employee_roles` has a second policy for reads, as `account_company_roles`: the rows of the Employee that the set Account is bound to. The read
  policy of `company_role_keys` also takes them (ADR 0025).
- "Exactly one Jabatan, one main Location, and one kind on each day" spans rows. The constraints refuse two. The service refuses a gap under the lock of the
  Employee (D14).
- The database refuses an approval by the proposer. The service also refuses the person whose account it is.
- `employee_bank_accounts` and `bank_account_changes` are two tables, so one constraint cannot compare them. The service takes one advisory lock per Company
  before it checks both (BR34).

## Migration

1. It comes after the migration of `locations`.
2. Make the tables, policies, and grants. Add `accounts.closes_at`. Fill `banks`.
3. Drop `employees.status`. Delete the invented Company roles of Accounts. No released data exists (`docs/product-context.md` → State); `cmd/seed` builds the
   new model.
