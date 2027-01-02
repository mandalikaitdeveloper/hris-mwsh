# Security review: work locations, track be

Date: 2027-01-02 · Scope: `b925f77..ed75f2b` (T8: tests of the module `location`, and `apps/api/cmd/seed/`) · Reviewer: the orchestrator
session, claude:opus-5-6, which wrote none of this code · Status: CLOSED, no finding

Operations reviewed: 0 new or changed. The diff changes no source file of the module, no migration, no key, no DTO, and no `openapi.json`. The review of
the 18 operations is `2027-01-02-work-location-contract-security.md`.

## Must fix, should fix

None.

## Checked, no issue

- The list "What T8 must do" of the contract review: each line has a test. Races: `race_parallel_test.go`, `race_test.go`. Repeats: `repeat_test.go`.
  Statement counts: `query_count_test.go`. The two searches with a foreign Company, on the owner pool and as `hris_app`: `isolation_search_test.go`.
- Seed, D04 and S09: each statement takes its values as arguments. Each read and insert sets its Company first and names `company_id`.
- Seed, S02 and S28: one audit entry per Location, with the id only. A second run writes none.
- Seed, D14: the run holds the lock of the system role, in one transaction. It refuses a database that is not local or not `hris_core_*`, as before.
- Seed, S04 and privacy: the names, addresses, and phone numbers are invented. No secret came in.
- The tests of the address search call a local server only.

## Abuse-case walk

No operation changed. AB1 and AB2 of the module README now have the tests of T8.

## Coverage (owasp.md)

Checked: access control, injection, integrity, logging, resource use. The other rows are n/a: no operation, dependency, or setting changed.

## Known behavior, accepted

- When somebody deletes every seed Location of every seed Company, the next seed run makes all five again. `addStructure` decides the same way.
