# Plan: one complete data table

Date: 2027-01-02 · Branch: `feature/data-table` (flow §2.0) · Tier: Full
Modules: [auth](../modules/auth/README.md), [company](../modules/company/README.md), [organization](../modules/organization/README.md) · Apps: `hr-web`

## Discovery

### Problem and impact

- **Problem:** the tables of `hr-web` show rows only. They have no toolbar, sort, total, column choice, selection, or export. Nothing shows that a row
  has a detail page.
- **Who has it:** HR staff who search, compare, and report people and Companies.
- **Outcome:** each table of `hr-web` uses one shared component with the same look and the same controls.
- **Success signal:** every `ACn` row passes, and no feature builds a table from the `Table` parts.
- **Non-goals:** `employee-web`, edit in a cell, bulk changes of records, XLSX, a file for an import, the list of work locations.
- **Affected:** `packages/ui`, the lists of people and Companies, the positions tab, the check step of the copy, the platform part `pagination`, the
  permission registry, ADR 0004, `docs/DESIGN.md`, and the skills that state the paging and export rules.

### Codebase findings

- Exists: `DataTable` has columns, a keyset pager, and the loading, empty, and error states (`packages/ui/src/components/data-table.tsx`) [Certain].
- Exists: two lists use it: `people-page.tsx` (both modes) and `company-list.tsx` [Certain].
- Exists: two tables use the `Table` parts directly: `positions-tab.tsx` (drag order) and `copy-check-step.tsx` [Certain].
- Exists: each list has one fixed order, by name (`repository_people.go:17`, `repository_list.go:14`). `ParseSort` already checks a whitelist [Certain].
- Exists: the people search takes `limit` up to 100. The role of a person is joined after the page is read, so the database cannot sort by it [Likely].
- Reuse: `db.ListRead`, `pagination.ParseSort`, the audit writer, and the contract of `export-csv/references/table-report.md` [Certain].
- Affected: the lists answer `CursorPage`. A total and page numbers change this contract and ADR 0004, which names this case under "Revisit when" [Certain].
- Affected: `export-csv` says that an export belongs to one Company. The owner decided an exception for people in the Group mode [Certain].
- Affected: the plan of the work locations (T7, on its own branch) also changes `DataTable`. This job merges first. That branch then adds its
  `infinite` mode to the new component [Certain].
- Not found: no export, print page, bulk operation, or saved column choice exists [Certain].
- Practice: a row with a detail page shows a navigation arrow
  (<https://experience.sap.com/fiori-design-web/v1-114/table-rows-sap-fiori-elements-2>).
- Practice: a side panel shows one full record while the table stays in view (<https://nngroup.com/articles/data-tables>).
- Practice: cramped content of an expanded row belongs on a page or in a side panel
  (<https://carbondesignsystem.com/components/data-table/usage/>).

### Weak points

- A file with names and usernames leaves the control of the system. The answer is an own key, a row cap, and an audit entry (BR10 to BR12).
- A page number reads and skips all rows before it. A change between two reads can repeat or skip a row. The lists are small, so the owner accepts it.
- No bulk operation exists. The selection serves the file and the print only, so the menu "Aksi" stays hidden.

### Business rules

| ID | Rule | Source | Status |
|---|---|---|---|
| BR1 | Each table of `hr-web` uses the shared `DataTable` | owner, 2027-01-02 | planned |
| BR2 | A list shows a toolbar with its title, its total, reload, "Kolom", "CSV", and "Cetak" | owner; DS-B02 | planned |
| BR3 | The person can hide, show, move, and pin a column. The identifier and "Detail" stay visible | owner; DS-G02 | planned |
| BR4 | The browser keeps the column choice per table. "Reset ke Default" removes it | owner (the reference table) | planned |
| BR5 | The last column "Detail" holds an arrow button. It opens the detail page, or a sheet when the record has no page | owner; SAP and NN/g above | planned |
| BR6 | A header sorts in both directions: username and name for people; code, name, and status for Companies | default, the columns that the database can sort | planned |
| BR7 | A list shows the range, the total, the page number, and the buttons first, previous, next, and last | owner, 2027-01-02 | planned |
| BR8 | The person chooses 10, 20, 50, or 100 rows per page. The default is 20 | default, ADR 0004 maximum | planned |
| BR9 | A selection stays when the page changes. A change of the search, a filter, or the sort clears it | `list-and-table.md` | planned |
| BR10 | "CSV" and "Cetak" need an own export key per module and mode | `export-csv`, S18 | planned |
| BR11 | The file holds all rows of the filter, or only the selected rows, with the visible columns | `table-report.md` | planned |
| BR12 | Each CSV and each print writes one audit entry without personal values | S02, S28 | planned |
| BR13 | A report above the row cap is refused before any row is read. The cap is 5 000 rows | `export-csv`, confirmed by the owner at Ready | planned |
| BR14 | A report of people in the Group mode may hold the people of every Company | owner, 2027-01-02 | planned |

### Acceptance criteria

| ID | Rule | Given / when / then |
|---|---|---|
| AC1 | BR1 | Given the source of `hr-web`, when the rule script runs, then no feature imports the `Table` parts |
| AC2 | BR2 | Given 45 people, when the list opens, then the toolbar shows "Pengguna (45)" |
| AC3 | BR3 | Given the people list, when the person hides "Status Akses", then the column is gone; the checkbox of "Nama" is fixed |
| AC4 | BR4 | Given a hidden column, when the page reloads, then it stays hidden; after "Reset ke Default" it shows again |
| AC5 | BR5 | Given the row of Budi Santoso, when the person uses its arrow, then the detail page of Budi Santoso opens |
| AC6 | BR6 | Given the people A, B, and C, when the person sorts "Nama" down, then the order is C, B, A on all pages |
| AC7 | BR6 | Given a sort key that is not in the list, when the API reads it, then it answers 422 |
| AC8 | BR7 | Given 45 people and 20 rows per page, when page 3 opens, then it shows "41-45 dari 45" and "3 / 3" |
| AC9 | BR7 | Given 45 people and 20 rows per page, when the address asks for page 9, then a text and a way to page 1 show |
| AC10 | BR8 | Given page 3, when the person chooses 50 rows, then page 1 shows all 45 rows |
| AC11 | BR9 | Given 2 selected rows on page 1, when page 2 opens, then "2 terpilih" stays; after a new filter it is gone |
| AC12 | BR10 | Given a person with the read key only, when the list opens, then "CSV" and "Cetak" are hidden and the API answers 403 |
| AC13 | BR11 | Given 45 people and no selection, when the person uses "CSV", then the file has 45 rows; with 2 selected it has 2 |
| AC14 | BR12 | Given one CSV of 45 rows, when it is done, then one audit entry holds the count 45 and no name |
| AC15 | BR13 | Given 5 001 rows, when the person uses "CSV", then the API answers 422 with the count and the cap, and no file comes |
| AC16 | BR14 | Given Company A with 30 people and Company B with 15 others, when the Group mode makes a CSV, then it has 45 rows |

### Abuse cases

| ID | Case | Attack | Expected result | Rule |
|---|---|---|---|---|
| AB1 | Other Company | `ids` of Company B in an export of Company A | 404, no file | S09 |
| AB2 | Wrong scope | A Company export key calls the Group export | 403 | ADR 0008 |
| AB3 | Wrong audience | An employee session calls an export | 401 | S20 |
| AB4 | Formula in a name | A name starts with `=` | The cell is escaped | S18 |
| AB5 | Mass download | Many exports in a short time | 429 | S15, S22 |
| AB6 | Deep page | Page 1 000 000 | A bounded answer, no long query | S22 |
| AB7 | Unknown column | `columns` names `password_hash` | 422 | D05 |

### Coverage

| # | Category | Status | Source |
|---|---|---|---|
| CV1 | Problem and outcome | Clear | owner, 2027-01-02 |
| CV2 | Actors, app, Company scope | Clear | BR10, BR14 |
| CV3 | Scope and non-goals | Clear | owner; non-goals above |
| CV4 | Rules and examples | Clear | tables above |
| CV5 | Data, lifecycle, delete | N/A | no new record except audit entries |
| CV6 | States and transitions | N/A | no state changes |
| CV7 | UX flow and list mode | Clear | BR2 to BR9; mode `paged` |
| CV8 | Edge, failure, abuse | Clear | AC7, AC9, AC15, AB1 to AB7 |
| CV9 | Integrations, background work | N/A | the cap keeps the file inside the request |
| CV10 | Non-functional, privacy | Clear | BR13, owner, 2027-01-02; no new kind of personal data |
| CV11 | Modules and contract | Clear | findings above |
| CV12 | Terminology | Clear | `docs/product-context.md` |
| CV13 | Completion signal | Clear | AC1 to AC16 |

### Clarifications

#### Session 2027-01-02

- Q: How complete is this job? → A: as complete as the reference table, with total, page numbers, selection, CSV, and print (user)
- Q: How does a row open its detail? → A: follow the reference table, UX research, and SAP Fiori (user); BR5 is the result
- Q: This job or the work locations first? → A: this job first (user)
- Q: Total and page numbers? → A: both (user)
- Q: Which lists have CSV and print? → A: also the people of the Group mode, with the existing skills (user)
- Q: The row cap of one report? → A: 5 000 rows (user)
- Roster: inline, this session builds `be` and `fe`. Doc and code reviewer: `codex:gpt-6-luna`, effort medium (user). Review cap 5.

### Ready

Ready: 2027-01-02, user — the Definition of Ready holds.
