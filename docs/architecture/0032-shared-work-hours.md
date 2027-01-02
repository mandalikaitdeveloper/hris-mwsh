# 0032 Working hours that every Company shares

Status: Accepted 2027-01-02 (owner, start bundle of the module `schedule`). Not built. It is an exception to rule S09.

## Context

The owner decided that a Jam Kerja belongs to one Company or is shared by every Company. Rule S09 asks for `company_id NOT NULL` and composite foreign keys in each table of Company data.

## Options

| Option | Good | Bad |
|---|---|---|
| A. Two sets of tables, one for the Group | No exception | Each pointer needs two columns, and each query a union |
| B. The Group copies its Jam Kerja into each Company | No exception; isolation as today | A later change must reach each copy. A new Company has none |
| **C. One set of tables, `company_id` is null for a shared row (chosen)** | One form, one query, one pointer | The exception below |

## Decision

- The tables `work_hours`, `work_hours_versions`, `work_hours_days`, `work_shifts`, and `work_shift_versions` have a `company_id` that can be null.
- Their policy for reads gives the rows of the set Company and the shared rows. Their policy for writes in a Company gives the rows of that Company only.
- A lock `FOR SHARE` on a shared row needs the read part of the policy for updates, so that part shows shared rows. The check part refuses each change of them, and `hris_app` has no right to update
  `company_id`, so a Company cannot take a shared row over.
- The Group mode writes shared rows in a transaction without a Company. Its policy allows only rows whose `company_id` is null.
- A constraint trigger refuses a pointer from Company data to a row of another Company. It replaces the composite foreign key.
- No other table follows this pattern without an own decision.

## Consequences

- The schema test names the five tables as an exception, and a policy test covers: a Company set, nothing set, a shared row, and a row of another Company.
- A shared Jam Kerja that a Company uses cannot be deleted. The count comes from the constraint, and names no Company.

## Revisit when

- A third kind of master data must be shared.
