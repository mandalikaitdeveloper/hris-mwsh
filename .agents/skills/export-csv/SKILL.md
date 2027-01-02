---
name: export-csv
description: 'Export a list as CSV end to end, API and hr-web: permission, row cap, all rows or selected rows, columns, Excel-safe escaping, audit, download, export button. Use for a CSV or Excel download: "unduh CSV", "export karyawan", "CSV rusak di Excel".'
---

# Export CSV (API and hr-web)

The API builds the file. It owns the filter, the row cap, the columns, the escaping, and the audit. The browser never builds
a file from the rows on screen: it holds one page only. An export of employees takes personal data out of the system, so it is
a sensitive action. Rules: S01, S02, S09, S15, S18, S22, D05, D09, FS11.

**State on 2027-01-02:** built for the people and the Companies (ADR 0028). API: `apps/api/internal/platform/report/` owns the cap, the limits, the audit
entry, and the CSV; a module gives its query and its columns (`apps/api/internal/modules/company/service_report.go`). Web app:
`apps/hr-web/src/components/print/use-reports.tsx`. Copy from there. Fix this skill when the code differs.

| Reference | Read when |
|---|---|
| `references/table-report.md` | You add the request, the service, or the button. `print-report` shares it |
| `../import-pipeline/references/csv.md` | Encoding, separator, escaping |

## Which path

| Need | Path |
|---|---|
| Up to the row cap of 5 000 (owner, 2027-01-02) | `POST <base>/export` answers `text/csv` |
| More rows, or longer than the request timeout | a stored run and a job (`../backend-jobs/references/long-running.md`) |
| A printed page or a PDF | `print-report` |
| XLSX | not planned; CSV opens in Excel |
| Own data of an employee in `employee-web` | not an export of a list: its own `/me/*` operation, designed with `docs/conventions/privacy.md` §6 |

An export belongs to one Company. The exception is setup data in the Group mode: Accounts and
Companies, with a Group key (ADR 0028). An export of operational data across Companies is out of scope (ADR 0008).

## CSV rules

| Point | Rule |
|---|---|
| Format | UTF-8 with a BOM, `;`, CRLF |
| Text | `report.NewFile` escapes each text cell (S18) |
| Numbers | raw, without a thousands sign |
| Dates | `YYYY-MM-DD` |
| Enum | the Indonesian label when the module has an import, so the file imports again |
| Headers | from the column list of the import when the module has one |
| Sensitive columns | identity number, bank account, salary, health data: only with their own key, never in the default set, and named in the audit entry |
| Answer | `Content-Type: text/csv; charset=utf-8`, `Content-Disposition: attachment`, `Cache-Control: no-store`, `nosniff` |

Before a design promises that an export imports again, list the source of each column.

## Writing the answer

A stream that fails in the middle looks like a complete file. With the cap, build the file in a buffer first, then send it with
its length. A larger export is a job. At most 2 reports run at once per API process, CSV and print together
(S22). `report.Maker` holds both limits.

## Tests

- [ ] Each formula sign, a quote, a line break, a `;`, the BOM, an empty list.
- [ ] The cases of `references/table-report.md`.
- [ ] The exported file imports again without a change, when an import exists: values with `'`, `=`, `-`, and `+62`.
- [ ] A sensitive column without its key is refused, not left out silently.
- [ ] Open one file in Excel with Indonesian settings: columns, accents, and zeros at the start.
