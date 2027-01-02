# 0028 Numbered lists and list reports

Status: Accepted 2027-01-02. Built. The owner decided the total, the page number, and the report of people in the Group mode.

## Context

ADR 0004 gives each list a cursor, without a total or a page number. The owner wants both, and a sort, a CSV, and a print for each list.
ADR 0008 asks for its own decision before a report across Companies.

## Decision

- **Two list shapes.** `NumberedPage { items, total, page, limit }` serves a list in the mode `paged`. `CursorPage` stays for the infinite modes and for
  every list that has no table in `hr-web`.
- **Numbered read.** The count and the rows come from one `db.ListRead`, so they agree. The order is `(sort column, id)`, with `LIMIT` and `OFFSET`.
- **Bounds.** `limit` is 1 to 100, 20 by default. `page` is 1 to 1 000. A higher value is 422. A page after the last one answers no items and the true
  `total`.
- **Sort.** `sort` takes a key of the whitelist of the repository, with `-` for the descending order (D05).
- **Reports.** `POST <base>/export` answers a CSV and `POST <base>/print` answers JSON. Both need the export key of the module and the mode. Both refuse
  more than 5 000 rows before they read one.
- **Report across Companies.** A report of Accounts in the Group mode may hold the people of every Company. An Account belongs to the Group, and the
  list on the screen shows the same rows. Operational data, for example attendance and payroll, stays inside one Company.
- **Audit of a report.** One entry per report. Its `entity_id` is a new id of the report, because a report changes no record. Its details hold the
  columns, the names of the filters, the row count, and whether rows were selected.

## Consequences

- A change between two reads can repeat or skip a row at a page border. The next read corrects it.
- The cost of a page grows with its number. The bounds and the time limit of 5 s keep it small.
- The operations that change shape break the contract. Only `hr-web` calls them, and it changes in the same branch (H06).

## Revisit when

- A numbered list passes 100 000 rows.
- The owner asks for a report of operational data across Companies.
