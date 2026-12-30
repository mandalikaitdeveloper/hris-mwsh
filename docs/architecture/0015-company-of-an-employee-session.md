# 0015 How a sign-in finds the Company of an Employee

Status: Proposed 2026-12-31. The SQL was tested on PostgreSQL 18.4. Blocks the sign-in module.

## Context

A session belongs to an Account. A `/me/*` request needs the Company and the Employee of that Account. The table `employees` has a
policy that
shows nothing until the Company is set (ADR 0009). So the request must learn the Company before it may read the Employee. The `hr`
audience has the same question: in which Companies may this Account work?

## Options

| Option | Result of the test |
|---|---|
| A. A link table without a policy | Works. But one query without a filter shows the links of all Companies, and the schema test needs an exception |
| B. A link table with a policy for the Company and a second one for the own Account (recommended) | With only the Account set: exactly the own row, and no write. With the Company set: its rows. With nothing set: empty |
| C. A `SECURITY DEFINER` function | Returned no row when a normal owner owned it, because `FORCE` binds the owner too. It needs a superuser or `BYPASSRLS` owner, which ADR 0009 avoids |
| D. The Company in the session row | Fast, but a moved or ended employment stays valid until the session ends |

## Decision

Proposed: **B**.

```sql
CREATE TABLE account_employees (
    account_id  UUID PRIMARY KEY, -- one Employee per Account, see question 1
    company_id  UUID NOT NULL,
    employee_id UUID NOT NULL,
    CONSTRAINT account_employees_employee_uq UNIQUE (company_id, employee_id),
    CONSTRAINT account_employees_employee_fk FOREIGN KEY (company_id, employee_id) REFERENCES employees (company_id, id)
);
ALTER TABLE account_employees ENABLE ROW LEVEL SECURITY;
ALTER TABLE account_employees FORCE ROW LEVEL SECURITY;
CREATE POLICY account_employees_company ON account_employees
    USING (company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid));
CREATE POLICY account_employees_self ON account_employees FOR SELECT
    USING (account_id = (SELECT nullif(current_setting('app.account_id', true), '')::uuid));
```

- `platform/db` gets one more function, `InAccount`. It sets `app.account_id` for one transaction. The Authenticator calls
  it with the Account of a proven session. ADR 0022 names the only other caller.
- Two policies join with OR. So `InAccount` never sets a Company, and `InCompany` never sets an Account.
- Then `db.InCompany` checks that the Employee is active. A session without an active Employee is 401.
- The rights of an `hr` Account per Company can use the same pair of policies. Their model is a separate open decision.

## Answers of the owner (2026-12-31)

1. No: an Account has one Employee.
2. The Account closes at once, in both apps.

## Questions for the owner

1. Can one person work in two Companies of the Group with one Account? Then the key is `(account_id, company_id)`, and the
   employee app needs a choice of Company.
2. What happens with the Account when the employment ends: no access from that day, or read access to old payslips for a time?

## Consequences

- Each `/me/*` request reads two small transactions before its own work. Both use a primary key.
- The policy test covers three states: only the Account, only the Company, nothing.
- The unique rule on `account_id` alone is an exception of `TestEveryUniqueRuleOfCompanyDataStartsWithTheCompany`: it is a primary
  key of one column.

## Revisit when

- The two reads show up in the p95 of clock-in on a busy morning.
