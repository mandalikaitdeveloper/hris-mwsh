# 0009 Row level security for Company data

Status: Accepted 2026-12-30. Built 2026-12-31.

## Context

Every query on Company data filters by the Company (S09). One forgotten filter shows the employees of one
Company to another. Tests and reviews find most of these mistakes, not all.

## Decision

- Each table with a `company_id` has row level security, `ENABLE` and `FORCE`, with one condition:
  `company_id = (SELECT nullif(current_setting('app.company_id', true), '')::uuid)`.
- `platform/db.InCompany` starts the transaction and sets the Company for that transaction only. Without it,
  the table looks empty.
- The filter in the query stays. The policy is the second protection, not the first.
- The API, the worker, and the tests run as the role `hris_app`. The process stops at the start when its role
  bypasses the policies or owns a table.
- A job across Companies loops over them, one transaction each. No runtime role gets a bypass.
- A schema test reads the catalog of the migrated database. It fails on a `company_id` table without a policy.

## Consequences

- Each read of Company data needs a transaction.
- A unique index on Company data starts with `company_id`. Otherwise its error tells one Company about another.

## Revisit when

- A measurement shows that the policy costs more than its protection is worth.
