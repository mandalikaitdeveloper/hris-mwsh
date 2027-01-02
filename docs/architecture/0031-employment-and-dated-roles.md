# 0031 Employment, the dated Jabatan, and the move between Companies

Status: Accepted 2027-01-02 (owner, start bundle of the employee module). Not built. It changes ADR 0015 and ADR 0025.

## Context

The owner decided (2027-01-02): each Employee has one Jabatan with a date, the rights follow it, and a person who moves to another Company keeps the Account.
Today a Jabatan belongs to an Account, without a date, and `auth` imports `employee`.

## Options

| Question | Option | Result |
|---|---|---|
| Where does the Jabatan live? | A. Dates on `account_company_roles` | After a move, one Account has the history of two records. The history of PT A then depends on an Account that left |
| | **B. A table `employee_roles` of `organization`, beside it** (chosen) | The history belongs to the Employee. `account_company_roles` keeps the access of people of another Company only |
| When do later rights start? | A. A job at midnight | A late job gives wrong rights |
| | **B. Instants on the row, compared in the query** (chosen) | Right on each request, without a zone in the query |
| Who knows whom? | A. `employee` gets functions of `auth` | Six functions go through the wiring |
| | **B. `employee` imports `auth`, and `auth` gets one function of `employee`** (chosen) | Follows the direction of the work |

## Decision

- `employee_roles` and `employee_periods` store the day and its instant. `platform/localtime` computes it with the zone of the main Location.
- `accounts.closes_at` ends every session of an Account at an instant. The worker closes the Account later.
- The binding of `account_employees` stays one row per Account (ADR 0015). The worker changes it at the first day of a move.
- `db.InCompanies` gets three callers: plan a move, take it back, and bind it. **They extend the closed list of ADR 0025.** A move that is half done would leave a
  person without an employment, or with two.
- The Company mode of "Pengguna" goes away with its operations and keys.

## Consequences

- Each HR request reads one more table for the rights. A measurement decides about a cache.
- The policies of `employee_roles` and `company_role_keys` need a test with only the Account set, only the Company set, and nothing set.
- A move leaves a gap of at most 5 minutes at midnight.

## Revisit when

- A person must work in two Companies at the same time as an Employee.
- A night shift starts before midnight on the first day of a move.
