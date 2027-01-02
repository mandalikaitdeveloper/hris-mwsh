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
| BR1 | Each table of `hr-web` uses the shared `DataTable` | owner, 2027-01-02 | implemented |
| BR2 | A list shows a toolbar with its title, its total, reload, and "Kolom". With the export right it also shows "CSV" and "Cetak" | owner; DS-B02 | implemented |
| BR3 | The person can hide, show, move, and pin a column. The identifier and "Detail" stay visible | owner; DS-G02 | implemented |
| BR4 | The browser keeps the column choice per table. "Reset ke Default" removes it | owner (the reference table) | implemented |
| BR5 | The last column "Detail" holds an arrow button. It opens the detail page, or a sheet when the record has no page | owner; SAP and NN/g above | implemented |
| BR6 | A header sorts in both directions: the name for people (the username only by the address, since T11); code, name, and status for Companies | default, the columns that the database can sort | implemented |
| BR7 | A list shows the range, the total, the page number, and the buttons first, previous, next, and last | owner, 2027-01-02 | implemented |
| BR8 | The person chooses 10, 20, 50, or 100 rows per page. The default is 20 | default, ADR 0004 maximum | implemented |
| BR9 | A selection stays when the page changes. A change of the search, a filter, or the sort clears it | `list-and-table.md` | implemented |
| BR10 | "CSV" and "Cetak" need an own export key per module and mode | `export-csv`, S18 | implemented |
| BR11 | The file holds all rows of the filter, or only the selected rows, with the visible columns | `table-report.md` | implemented |
| BR12 | Each CSV and each print writes one audit entry without personal values | S02, S28 | implemented |
| BR13 | A report above the row cap is refused before any row is read. The cap is 5 000 rows | `export-csv`, confirmed by the owner at Ready | implemented |
| BR14 | A report of people in the Group mode may hold the people of every Company | owner, 2027-01-02 | implemented |

### Acceptance criteria

| ID | Rule | Given / when / then |
|---|---|---|
| AC1 | BR1 | Given the source of `hr-web`, when the rule script runs, then no feature imports the `Table` parts |
| AC2 | BR2 | Given 45 people, when the list opens, then the toolbar shows "Pengguna (45)", reload, and "Kolom" |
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

## Design

Decisions of the API: [ADR 0028](../architecture/0028-numbered-lists-and-reports.md). Operations: [people](../modules/organization/api.md),
[Companies](../modules/company/api.md). No table and no migration changes: `accounts` has a unique username and an index on the name, and a Group has
at most 100 Companies.

### The shared `DataTable` (`packages/ui`)

```wireframe
Pengguna (45) | 2 terpilih @muted | Muat Ulang @muted | Kolom @muted | CSV (2) @muted | Cetak (2) @muted
Pilih | Nama | Role Grup | Status Akses | Detail
Table @table
1-20 dari 45 | Baris 20 | 1 / 3 | Pertama @muted | Sebelumnya @muted | Berikutnya @muted | Terakhir @muted
```

| Part | Behavior |
|---|---|
| Two forms | `list`: every part below. `plain`: header and rows only, for the positions and the check step of the copy |
| Toolbar | Left: title, total, "n terpilih" with a clear button. Right: reload, "Kolom", "CSV", "Cetak" (DS-B02). "Aksi" shows only when a screen has a bulk action |
| Header | A sort button with an arrow and `aria-sort`. Each click changes: up, down. A column without a sort has plain text. A column that can move has a grip and a pin button; a drag moves it, also to the other side (owner, 2027-01-02) |
| Column panel | A popover: a checkbox per column, a drag handle, and "Reset ke Default". The pin and the move by a button are in the header (owner, 2027-01-02). It loads when it opens (FA16) |
| Fixed parts | The checkbox and the columns up to the identifier stay left. "Detail" stays right. A line marks the edge. All stay in view while the table scrolls sideways. They cannot be hidden or moved |
| Pins | A pin is refused, with a text, when the table scrolls sideways and less than 200 px stay free for the other columns. On a narrow window only the checkbox, the identifier, and "Detail" stay pinned. A bar in the frame of the table scrolls the columns between the fixed ones; the mouse can also pull their cells (owner, 2027-01-02) |
| Saved choice | `localStorage`, key `hris-table:<table>`, with column ids only (FS14). An unknown id is ignored. It is read after the first render, so the server and the browser render the same |
| Detail | `detail` of the component is a link, or an action for a sheet. The button is an arrow with the name "Buka detail Budi Santoso" and a tooltip |
| Identifier | The name is a link in `text-primary`, so a person sees that it opens. In the list of people the username stands below the name; the CSV and the print keep two columns (owner, 2027-01-02) |
| Pager | Range, total, rows per page (10, 20, 50, 100), page of pages, four icon buttons with names |
| Row order by drag | `plain` takes an optional row wrapper, so the positions keep their drag, "Naik", and "Turun" |
| Infinite mode | Not built here. The pager is one replaceable part, so the plan of the work locations adds its own |

The arrow opens the page, not a sheet, for people and Companies. Both already have an object page with its own address, edit form, and actions. A second
short view would show the same data twice. A record without a page uses the sheet.

### Lists of `hr-web`

- The address holds `page`, `limit`, and `sort`. The search text of people stays out of it (FS11).
- A new search, filter, sort, or row count goes to page 1. Each of them except the row count clears the selection.
- The selection holds ids in the memory of the page. It is never in the address or in a browser store.
- Without the export right, the checkboxes, "CSV", and "Cetak" are absent, because the selection has no other use.
- "Cetak" opens `/c/$companyId/print/accounts`, `/group/print/accounts`, or `/group/print/companies` in a new tab. It is a plain link
  with `target="_blank"` and `rel="noopener"`, so no pop-up blocker stops it (`print-report`).
- The hash of the address holds the random name of a `BroadcastChannel`. The print tab opens the channel and sends "ready". Only then the list sends the
  filters, the search text, the sort, the ids, and the columns. The print tab checks them with a Zod schema, and the API checks them again.
- Without an answer in 5 s, for example after the list tab closed, the print tab shows a text and asks for no data.
- The print is A4 landscape, in grayscale, with the Company or the Group, the filter in words, the time, and the person who prints.

### Copy

| Place | Text | Shows when |
|---|---|---|
| Toolbar | "Pengguna (45)", "Muat Ulang", "Kolom" | always |
| Report buttons | "CSV", "Cetak"; with a selection "CSV (2)", "Cetak (2)" | with the export right |
| Selection | "2 terpilih", "Batalkan Pilihan", "Pilih semua di halaman ini", "Pilih Budi Santoso" | with the export right |
| Column panel | "Urutan & Visibilitas", "Reset ke Default" | the panel is open |
| Pin menu of a header | "Atur pin: Jabatan", "Pin Kiri", "Pin Kanan", "Lepas Pin", "Geser Kiri", "Geser Kanan" | the column can move |
| Scroll bar | "Gulir kolom", "Gulir ke kiri", "Gulir ke kanan" | columns are outside the view |
| Pin refused | "Ruang tabel tidak cukup. Lebarkan jendela atau lepas pin lain." | the table scrolls and less than 200 px are free |
| Header | "Detail" | always |
| Pager | "Menampilkan 1-20 dari 45", "Baris", "1 / 3", "Halaman pertama", "Halaman sebelumnya", "Halaman berikutnya", "Halaman terakhir" | always |
| Page after the last one | "Halaman ini tidak ada lagi." · [Ke Halaman Pertama] | `page` is above the last page and `total` is above 0 |
| Print without its list | "Data cetak tidak tersedia. Buka lagi dari daftar." | no answer in 5 s |
| Report without rows | "Tidak ada data untuk diunduh.", "Tidak ada data untuk dicetak." | `total` is 0 |
| Over the cap | "Ada 5.001 baris. Batasnya 5.000 baris. Persempit filter." | 422 with the count |
| Selection is old | "Sebagian baris terpilih sudah berubah. Pilih ulang barisnya." | 404 or 409 |
| Too many reports | "Terlalu banyak unduhan. Coba lagi sebentar lagi." | 429 or 503 |
| Rights editor | "Unduh dan cetak" · "Mengunduh daftar sebagai CSV dan mencetaknya. Berkas berisi data orang." For Companies: "Mengunduh daftar sebagai CSV dan mencetaknya." | the three new keys |

### Docs that change after the approval

- `docs/DESIGN.md`: DS-F07, DS-G04, DS-B02, "Lists", and "Data table". `AGENTS.md`: the list primitives.
- ADR 0004 and ADR 0008: a link to ADR 0028. Rule D10: both list shapes.
- Skills: `export-csv` and its `table-report.md`, `print-report`, `frontend-ui` `data-table.md`, `frontend-design` `list-and-table.md`, `frontend-route` and
  its `list-modes.md`, `backend-database`, `backend-module`, `platform-data.md`, and the example of `frontend-dev-flow`.

### SOP decisions

| Rule | Decision | Reason |
|---|---|---|
| D10 | A numbered list beside the keyset list | owner, ADR 0028 |
| S09 | The Group report reads Accounts of every Company with an own Group key | owner, ADR 0028 |
| S18 | Three export keys; cap 5 000; audit per report; escaped cells | sensitive action |
| H06 | The breaking change of two lists ships with `hr-web` | one caller |
| D11, D12, S11 | Not touched | no record changes |

## Change brief

Each table of `hr-web` uses one complete `DataTable`. The lists of people and Companies get a total, page numbers, a sort, column settings, a visible
"Detail", a selection, a CSV, and a print.

- Ready: 2027-01-02, user. No `ASSUMPTION` row is open.
- Decision: [ADR 0028](../architecture/0028-numbered-lists-and-reports.md).
- Three new keys: `account:export`, `account_setup:export`, `company_setup:export`. A role gets one only when somebody gives it.
- Non-goals: see `Discovery`. The plan of the work locations continues after this merge.

## Tasks

The track `fe` means the app `hr-web` and the shared package `packages/ui`. `employee-web` gets no change. Modules folder means `apps/api/internal/modules/`. Feature folder means `apps/hr-web/src/features/`.

| # | Track | Layer | Files | REQUIRED SKILL | Rules | Verification | Depends |
|---|---|---|---|---|---|---|---|
| T1 | contract | platform: numbered page, report writer, keys | `apps/api/internal/platform/pagination/`, a new folder `report` beside it, `apps/api/internal/platform/permission/`, `apps/api/cmd/seed/`, the tests of the organization folder in the modules folder | `backend-database`, `export-csv`, `rbac`, `backend-testing` | D05, D10, S18, S22, G16 | `go -C apps/api test ./internal/platform/pagination/... ./internal/platform/report/... ./internal/platform/permission/... ./cmd/seed/... ./internal/modules/organization/...` (new tests fail first), see N1, N2, N7 | – |
| T2 | contract | people: list, CSV, print | auth folder in the modules folder; `apps/api/internal/app/` | `backend-endpoint`, `export-csv`, `print-report`, `rbac`, `backend-testing` | D05, D09, S01, S02, S09, S15, S18, S20, S28, H08 | `go -C apps/api test ./internal/modules/auth/... ./internal/app/...` (fails first), see N3 | T1 |
| T3 | contract | Companies: list, CSV, print | company folder in the modules folder | `backend-endpoint`, `export-csv`, `print-report`, `rbac`, `backend-testing` | D05, S01, S02, S15, S18, S28, H08 | `go -C apps/api test ./internal/modules/company/...` (fails first), see N3 | T1 |
| T4 | contract | openapi | `apps/api/openapi.json` | `frontend-api-client` | H06, H07 | `bun turbo run openapi --filter=@hris/api` and `bun turbo run build --filter=@hris/api-client`; the check of `hr-web` fails until T7 | T2, T3 |
| T5 | fe | shared table | `packages/ui/src/components/data-table*` (`.ts`, `.tsx`), a new `checkbox.tsx` beside it that `checkbox-field.tsx` uses too, `packages/ui/test/data-table*.test.tsx`, `packages/ui/test/status-stepper-tree.test.tsx`, `packages/ui/package.json`, `bun.lock` | `frontend-ui`, `frontend-design`, `frontend-testing` | FU01, FU05, FU06, FT08, FA08 | `bun run --cwd packages/ui test test/data-table.test.tsx test/status-stepper-tree.test.tsx` (the first one fails first); `bun turbo run check --filter=./apps/*-web`: `employee-web` passes, `hr-web` fails until T7, see N4 | T4 |
| T6 | fe | column settings | new files `table-columns*`, `popover.tsx`, and `sortable.tsx` in `packages/ui/src/components/`, a new `table-columns.test.tsx` in `packages/ui/test/`, the `data-table*` files of T5, `packages/ui/package.json`, `bun.lock` | `frontend-ui`, `frontend-testing` | FU05, FS14, FA16 | `bun run --cwd packages/ui test test/table-columns.test.tsx` (fails first); the same check of both apps as T5, see N5 | T5 |
| T7 | fe | lists of people and Companies | account and company folders in the feature folder; `apps/hr-web/src/app/(app)/c/$companyId/accounts/`, `apps/hr-web/src/app/(app)/group/accounts/`, `apps/hr-web/src/app/(app)/group/companies/`, new files `list-place.ts` and `use-selection.ts` in `apps/hr-web/src/lib/`, `apps/hr-web/test/mock-api.ts`, one type export in `data-table.tsx` | `frontend-api-client`, `frontend-route`, `frontend-ui`, `frontend-testing` | FD04, FD05, FA06, FS01, FS11, FS12, FU06 | `bun run --cwd apps/hr-web test src/features/account src/features/company` (fails first); `bun turbo run check --filter=./apps/*-web` passes for both apps | T6 |
| T8 | fe | CSV and print | the two feature folders of T7; a new folder `print` in `apps/hr-web/src/components/`; a new route group `(print)` in `apps/hr-web/src/app/`; `report.ts` in `apps/hr-web/src/server/`; `signed-in.tsx` in `apps/hr-web/src/components/layout/`; `apps/hr-web/src/styles.css`; `packages/web-core/src/messages.ts`; `table.tsx` and the `data-table*` files of T5 | `export-csv`, `print-report`, `frontend-api-client`, `frontend-route`, `frontend-testing` | FS01, FS03, FS11, FS12, FD02, FD03, FA04 | `bun run --cwd apps/hr-web test src/features/account src/features/company src/components/print` (fails first); `visual: print of 45 people`, see N6 | T7 |
| T9 | fe | positions, copy | organization folder in the feature folder; `.agents/skills/frontend-verify/scripts/`; the `data-table*` files of T5; `apps/hr-web/package.json`, `bun.lock` | `frontend-ui`, `frontend-testing` | FU01, FU05 | `bun run --cwd apps/hr-web test src/features/organization`; AC1: `bun .agents/skills/frontend-verify/scripts/verify-greps.ts`, see N8 | T6 |
| T10 | docs | docs | `docs/`, `AGENTS.md`, `.agents/skills/` without the scripts of T9 | `module-documentation` | – | `bun run check:refs`, `bun run check:workflow`, `bun run check:skills`, `bun run check:lessons`; status `implemented` | T8, T9 |
| T11 | fe | pins and drag in the header, edge line, scroll bar, denser rows, and one column for the name and the username of a person (owner, 2027-01-02) | the files of T5 and T6, new files `data-table-head.tsx`, `data-table-rail.tsx`, `data-table-scroll.ts`, and `table-columns-motion.ts` beside them, `table.tsx`, `people-page.tsx` and `company-list.tsx` of T7, `docs/DESIGN.md`, `docs/modules/organization/ui.md`, `.agents/skills/frontend-ui/references/data-table.md` | `frontend-ui`, `frontend-design`, `frontend-testing` | FU01, FU05, FS14, FA16 | `bun run --cwd packages/ui test test/table-columns.test.tsx test/data-table.test.tsx`, `bun run --cwd apps/hr-web test src/features/account` (fail first); `visual: list of people` | T10 |

Notes:

- N1: `NumberedPage` sits beside `CursorPage`. One function adds the order, the limit, and the offset; a second one wraps the filter in a count. A page
  after the last one reads the count only.
- N2: `report` holds the CSV writer with the escaped cells, the cap, and the gate of 2 reports at once. It knows no module.
- N3: one test per row: 401, 403 with the read key only, 403 with the key of the other mode (AB2), 404 for a foreign id (AB1), 409 for a row outside the
  filter, 422 for a sort, a page, or a column outside the list (AC7, AB6, AB7), the cap with no row read (AC15), 429 (AB5), one audit entry without a
  value (AC14), an escaped name (AB4), an employee session (AB3), the order down and up across three pages with equal names (AC6, one test per sort key), 45 rows from two Companies (AC16), and the number of statements (D09).
- N4: the parts are files of their own: toolbar, header, grid, pager. The form `plain` keeps the drag of the positions. Tests: AC2, AC5, AC8 to AC11, the
  names of the buttons, `aria-sort`, and the arrow keys of the scroll box.
- N5: the panel loads when it opens. It uses `@dnd-kit`, which `hr-web` already has. Tests: AC3, AC4, "Naik" and "Turun", an unknown id in the browser
  store, a refused pin, and the same first render on the server and in the browser.
- N6: tests: AC12, AC13, "ready" before the data, no data in 5 s, a wrong message on the channel, and no name in the address.
- N7: the tests of the seed and of the organization count the keys from the registry. They need no new number. They run here, because a new key changes what
  the seed gives and what the rights editor lists.
- N8: the script gets a check "table parts in an app". Its own test plants an import of `@hris/ui/table` in a fixture and expects a hit. The run over the
  apps expects none.

## Ownership

| Track | Owner | Worktree / branch | May write | Must not write |
|---|---|---|---|---|
| contract | claude:claude-opus-5-6 (this session) | `feature/data-table` | the paths of T1 to T4 | `apps/hr-web/`, `packages/` |
| fe (`hr-web`) | claude:claude-opus-5-6 (this session) | `feature/data-table`, after T4 | the paths of T5 to T9 | `apps/api/`, `apps/employee-web/` |
| docs | claude:claude-opus-5-6 (this session) | `feature/data-table`, last | the paths of T10 | `apps/`, `packages/` |

## Execution Context

- Plan approved: user, 2027-01-02
- Execution mode: 1 (user, 2027-01-02)
- Session environment: Env: local-dev · Harness: orca 1.4.328 · Session: claude:claude-opus-5-6
- Transport: `orca` (the reviewer); the tracks run inline
- Orchestrator: none
- Doc author: claude:claude-opus-5-6
- Doc reviewer: codex:gpt-6-luna, effort medium
- Main executor: claude:claude-opus-5-6, this session (user, 2027-01-02)
- Parallel executors: fe = the same session, after the contract (user, 2027-01-02)
- Code reviewer: codex:gpt-6-luna, effort medium
- Review cap: 5
- Finish: push and a draft PR to `dev`, then the CI check; the merge waits for the user (user, 2027-01-02)
- GitHub tracking: no (user, 2027-01-02)
- UAT: runs
- Team mode: solo
- Positions: n/a
- QA report: n/a — solo mode
- Contract SHA: fafd822
- Fork SHA (track worktrees start here): n/a — one worktree
- Base commit: 609729a
- Environment per track (database, Redis index, API port, web port per app): all tracks `hris_core_data_table`, Redis 8 (tests 7), API 3210, `hr-web` 3211, `employee-web` not run

## Ledger

| Stage | Task | Agent:model | Commit in → out | Command | Exit | Evidence |
|---|---|---|---|---|---|---|
| review-DESIGN | – | codex:gpt-6-luna | 825d128 → dacb98b | – | r1–r2 APPROVED dacb98b | `docs/reviews/2027-01-02-data-table-design-r1.md`, `docs/reviews/2027-01-02-data-table-design-r2.md` |
| review-PLAN | – | codex:gpt-6-luna | de7534f → 0017d71 | – | r1–r2 APPROVED 0017d71 | `docs/reviews/2027-01-02-data-table-plan-r1.md`, `docs/reviews/2027-01-02-data-table-plan-r2.md` |
| preflight | – | claude:claude-opus-5-6 | 00dc425 | all Go tests; `check`; ui 171 and `hr-web` 976 tests | 0 | Incident: zsh expanded an unquoted `--filter` glob. Quote it |
| build | T1 | claude:claude-opus-5-6 | 00dc425 → c45a13f | tests of T1; lint; `FuzzCells` 10 s | 0 | 10 of 10 planted faults fail a test |
| build | T2 | claude:claude-opus-5-6 | c45a13f → b2f6f91 | tests of auth and app; lint | 0 | 4 of 5 planted faults fail a test. The fifth removed the key check of the handler only; the route group still refuses. Incident: the access matrix reads `openapi.json`, so T2 and T3 commit it |
| build | T3 | claude:claude-opus-5-6 | b2f6f91 → fafd822 | tests of company, app, archtest; lint | 0 | 3 of 3 planted faults fail a test. The wiring in `internal/app` needed one line here |
| build | T4 | claude:claude-opus-5-6 | fafd822 | `openapi`; api-client build; `tsc` of both apps | 0 | No diff after T3. `employee-web` passes; `hr-web` has 6 type errors until T7, as planned. Contract SHA |
| build | T5 | claude:claude-opus-5-6 | fafd822 → 3e9d18e | tests of `packages/ui`; eslint; `tsc` of both apps | 0 | 182 tests pass. `hr-web` fails the type check until T7, as planned |
| build | T6 | claude:claude-opus-5-6 | 3e9d18e → 49364f1 | tests of `packages/ui`; eslint; `tsc` of both apps | 0 | 196 tests pass. The columns up to the identifier are fixed, as in the approved wireframe |
| build | T7 | claude:claude-opus-5-6 | 49364f1 → 6376152 | tests of `hr-web`; eslint; `tsc` of both apps | 0 | 49 tests failed first, then 987 pass |
| build | T8 | claude:claude-opus-5-6 | 6376152 → 4cafdaa | tests of `hr-web` and `packages/ui`; eslint; `tsc`; bundle; rule script; visual check of 16 cases | 0 | 1039 and 196 tests pass. Incidents that only the browser showed: an empty fourth print page, a print in color, and the fixed header above the Company filter. All fixed |
| build | T9 | claude:claude-opus-5-6 | 4cafdaa → this commit | tests of `hr-web`, `packages/ui`, and the rule script | 0 | The check `6y` failed 3 planted hits first; the run over the apps finds none (AC1). `hr-web` needs no drag library any more |
| security | be, fe | claude:claude-opus-5-6 | 442c6a3 | `backend-security-review`, `frontend-security-review`; `govulncheck`; `bun audit` | 0 | No finding: `docs/reviews/2027-01-02-data-table-be-security.md`, `…-fe-security.md` |
| build | T10 | claude:claude-opus-5-6 | 442c6a3 → this commit | `check:refs`, `check:workflow`, `check:skills`, `check:lessons`; the script tests | 0 | 295 script tests pass. The runnable example of `frontend-dev-flow` stays as it is; the skill names the real list instead. Lesson L006 |
| build | T11 | claude:claude-opus-5-6 | ba007c0 → this commit | tests of `packages/ui` and `hr-web`; eslint; `tsc`; `lint:web` | 0 | 210 tests of the package pass; the new tests failed first. No server code changes, so the security gate stays valid. Incident: the owner found that pins and scroll did not match the wanted table; a read of its requirements line by line found five gaps. Incident: a browser check showed a hidden name during a drag, and a bar 8 px too wide |
| review-CODE | T1 to T11 | codex:gpt-6-luna | 1d0babb → 98cb4b1 | – | r1 REVISE, r2–r3 APPROVED | `docs/reviews/2027-01-02-data-table-code-branch-r1.md` to `…-r3.md`. Incident: a pipe hid a failed `check:refs` before a commit (L004); fixed in ba007c0 |
| uat | – | claude:claude-haiku-5-5 | 98cb4b1 | 7a in 3 runs, 7b | 0 | `docs/uat/2027-01-02-data-table.md`. Incident: two reported defects came from a script that is faster than a person (50 ms and below). Measure with a pause before you accept such a defect |
| review-CODE | T11 | codex:gpt-6-luna | 98cb4b1 → 19fb110 | – | r4 APPROVED 19fb110 | `docs/reviews/2027-01-02-data-table-code-branch-r4.md` |
| final | – | claude:claude-opus-5-6 | 19fb110 | `backend-verify`, `frontend-verify`, script checks, `bun audit`, `govulncheck` | 0 | Go tests with `-race` in 23 packages; 1039 `hr-web`, 211 ui, 168 web-core, 218 `employee-web`, and 295 script tests pass; no contract drift |

## Record

UAT: `docs/uat/2027-01-02-data-table.md`, passed
UAT sign-off: owner, 2027-01-02
