# Employee — Flows

Status of every flow: planned.

## Employment

```mermaid
stateDiagram-v2
    [*] --> upcoming: add with a later first day
    [*] --> active: add
    upcoming --> active: the first day starts
    active --> leaving: end with a last day
    upcoming --> left: end as Batal masuk
    leaving --> active: take back the end
    leaving --> left: the last day is over, or close now
    left --> upcoming: take back with a later first day
    left --> active: take back
```

The state is no column. It comes from the period and the time of the server.

| Transition | Who (app) | Guard (D12) | Side effects |
|---|---|---|---|
| add | `employee:write`, `employee_setup:write` (`hr-web`) | unique number and identity number; right to give the Jabatan | Account without a password, audit entry |
| end | `employee:end` (`hr-web`) | version; not the own record; another active holder of the system role stays (BR28 of `auth`) | the open Jabatan, Locations, and terms end on the same day; rows that start later are deleted for good, and the sheet names them first; open proposal withdrawn; `closes_at` of the Account; audit entry |
| close now | `employee:end` (`hr-web`) | the same | the end instant is now; the Account closes in the same transaction |
| take back the end | `employee:end` (`hr-web`) | the end has not passed | the rows that ended on the last day are open again; rows that the end deleted stay deleted; `closes_at` is cleared |
| take back a person | `employee:end` (`hr-web`) | the last period is over; no later move | new period, terms, Jabatan, Location; the Account opens again without a password, and HR sends a new link |

After the end of the terms the employment goes on. The list shows "Kontrak akan berakhir" from 30 days before, and HR extends or ends it.

## Bank account

```mermaid
stateDiagram-v2
    [*] --> open: propose
    open --> approved: approve
    open --> rejected: reject with a reason
    open --> withdrawn: withdraw, or the employment ends
```

| Transition | Who (app) | Guard (D12) | Side effects |
|---|---|---|---|
| propose | `employee:bank_propose` (`hr-web`) | not the own account; no open proposal; the account is free in the Company | audit entry |
| approve, reject | `employee:bank_approve` (`hr-web`) | status `open`; not the proposer; not the owner of the account | approve writes the account in the same transaction; audit entry |
| withdraw | the proposer | status `open` | audit entry |

## Add an Employee

```mermaid
sequenceDiagram
    actor P as HR
    participant W as hr-web server
    participant E as employee
    participant U as auth
    participant O as organization
    P->>W: form
    W->>E: POST employees
    E->>E: check the fields, seal the numbers
    E->>O: lock the row of the system role
    E->>U: open an Account with the name
    E->>O: lock the structure of the Company
    E->>E: lock the numbers of the Company, take the next one when none is sent
    E->>E: Employee, period, terms, Location, personal data
    E->>U: bind the Account to the Employee
    E->>O: give the Jabatan from the first day
    O->>O: check the rights of the actor, write
    E->>E: audit
    E-->>P: Employee
```

All steps are one transaction. HR sends the access link later, from the tab "Akses" (BR22).

## Rights by date

1. `auth` asks `organization` for the rights of an Account in a Company. `organization` reads the Jabatan of the bound Employee whose instants hold now, and the
   Jabatan for access of `account_company_roles`. An Account has at most one of both in one Company.
2. The start of a later Jabatan needs no job: the next request reads another row (BR18).
3. A change of the rights of a Jabatan counts its later holders as holders. So nobody raises the rights of an own later Jabatan (BR8 of `organization`), and
   the dialog names their number.
4. The check at the save of a later Jabatan stays valid: each right that the Jabatan gains later was given by somebody who may give it.
5. A Jabatan with a holder now or later cannot be deleted. One that somebody held before cannot be deleted either, because the history names it.

## Superior

1. Take the Jabatan of today: a Division and the rank of its Position.
2. In the same Division, take the nearest higher Position that somebody holds today. All its holders are the superiors.
3. Without one, go to the Division above and take the lowest Position there that is higher than the own one and is held. Repeat to the top.
4. No holder at the top: no superior. The person is never the own superior.

`organization` computes it from the structure, in one read per Employee page.

## Move to another Company

```mermaid
sequenceDiagram
    actor R as Group admin
    participant E as employee
    participant A as Company A
    participant B as Company B
    participant J as worker
    R->>E: POST transfer, target, first day, Jabatan, Location, terms
    E->>A: lock the Employee, end the period on the day before
    E->>A: open the sealed numbers
    E->>B: new record and period, seal the numbers for B
    E->>A: move planned, audit in both
    Note over E,B: one transaction, db.InCompanies
    J->>A: every 5 minutes, moves whose instant has come
    J->>B: bind the Account to the new record, end the sessions
```

- The Account stays open during a move, so the end in A sets no `closes_at`.
- From the first day until the worker ran, at most 5 minutes, the person cannot use the employee app. Then the same sign-in opens PT B.
- Take back a planned move: the period in A is open again, and the record in B ends as "Batal masuk".
- The actor needs the right to give the Jabatan of B, and the rule "Rights of a target" of `../auth/flow.md` holds. A move of the own record is 403 (AB11).
- A Jabatan for access in B ends when the person becomes an Employee of B.

## Locks (D14)

One order holds for every operation. It extends the order of `organization/flow.md`:

| # | Lock | Kind | Guards |
|---|---|---|---|
| 1 | the row of the system role | row | BR28 of `auth` |
| 2 | the Account | row; the worker of an import and a move take several in the order of their ids | sessions, rights, `closes_at` |
| 3 | the structure of a Company | the advisory lock of `organization` | a Jabatan is not deleted while it is given |
| 4 | `employee.numbers` with the Company id | advisory | the next number (BR2), one owner of a bank account over two tables (BR34), the limit of Employees |
| 5 | the Employee | row, `FOR UPDATE` | no gap between dated rows (BR16, BR17), one end, one proposal |
| 6 | the Jabatan | row, `FOR SHARE` | its rights stay while it is given (BR19) |

- An operation skips a lock that it does not need, and never goes back. An add of an Employee, an end, a new Jabatan, a proposal, a decision, and the worker follow it.
- A move needs steps 3 to 6 in two Companies. It takes step 3 in both, then step 4 in both, and so on, each time the smaller Company id first.

## Jobs

| Name | Trigger | Idempotent by (J03) | Retry |
|---|---|---|---|
| `employee.apply_due` | every 5 minutes | closes an Account and binds a move only while the row still waits; one transaction per Company, and one per move | the next run |
| `employee.erase` | every night | `erased_at` is null and the last day is older than the setting | the next run |
| `employee.import` | start of an import | the run ends once, as in the import of `location` | River |

- The worker of the import writes one Company in one transaction, up to 2 000 Employees, with one statement per table (D09). A row that became wrong since the
  preview ends the run as `failed` and nothing is stored (BR26).
- The checked rows of an import hold personal data. The module seals them before `platform/imports` stores them. They go away at the end of the run, or after 1 day.

## Audit (S02)

Each entry holds ids, field names, dates, and codes, never a name or a number (S28).

| Action | When |
|---|---|
| `employee.added`, `employee.changed`, `employee.personal_changed`, `employee.identity_changed` | with the field names |
| `employee.viewed_number` | each `reveal`, with the field (ADR 0017) |
| `employee.terms_added`, `employee.terms_changed`, `employee.location_set`, `employee.location_removed` | dated changes |
| `organization.role_given`, `organization.role_taken` | Jabatan; they exist and get the date |
| `employee.ended`, `employee.end_taken_back`, `employee.returned` | with the reason code |
| `employee.bank_proposed`, `employee.bank_approved`, `employee.bank_rejected`, `employee.bank_withdrawn` | with both Accounts |
| `employee.transfer_planned`, `employee.transfer_taken_back`, `employee.transferred` | in both Companies |
| `employee.erased` | the job, with the count of the fields |
| `employee_import.uploaded`, `.started`, `.finished`, `.failed` | as for `location` |

## Cross-module calls

| Caller | Calls | For |
|---|---|---|
| `employee` | `auth` | open, bind, rename, close, and reopen an Account, each in the transaction of the caller; the access state |
| `employee` | `organization` | give and end a Jabatan, superiors, names of Divisions |
| `employee` | `location` | active Location, its zone, its name |
| `employee` | `company` | active Company of a Group request |
| `auth` | a small function of `employee`, passed by `internal/app` (A06) | name, phone, and "works now" of the bound Employee |

Direction: `employee` → `auth` → `organization` → `company`. Today `auth` imports `employee`; [ADR 0031](../../architecture/0031-employment-and-dated-roles.md) turns
it around.
