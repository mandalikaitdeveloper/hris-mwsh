# 0017 Record of who read specific personal data

Status: Accepted 2027-01-02 (owner) for identity number, tax number, and bank account: option B. Salary and health data stay proposed. Questions 2 and 3
are open and block the first deploy.

## Context

The audit log holds changes (S02). After a leak, the question is "who saw the salary of these persons?". The request log knows the
Account, the Company, the route, and the
time, but not the record.

## Options

| Option | Answers | Cost |
|---|---|---|
| A. Request log only | who used the operation, and when | none; ends with the retention of the log |
| B. An audit row per read of an S29 operation (recommended) | who saw whose value, and when | one insert per read. The read needs a write transaction |
| C. Every read of employee data | everything | many rows that nobody reads, and one more collection of behavior data of the HR staff |

## Decision

Proposed: **B**. The service writes `audit.Entry{Action: "<module>.view_<field>", EntityID: <employee>}` in the transaction of the
read, before the answer. When the insert fails, the
value is not shown. An export or a payroll list writes one entry with the count, the period, and the run id. A person who reads
the own data in `/me/*` writes nothing. A job writes nothing.

## Questions for the owner

1. A, B, or C, per class of data?
2. Who may read this log, and does an employee see who opened the own salary?
3. How long is it kept (`docs/conventions/privacy.md` → Retention)?

## Consequences

- An S29 operation uses `db.InCompany`, not `db.ListRead`.
- The screen asks for a hidden value with a click, so the log shows real reads and not every page view.

## Revisit when

- The rows of reads grow faster than the rows of changes: give them their own table (D21).
