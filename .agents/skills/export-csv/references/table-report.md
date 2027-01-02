# Table report: shared by CSV and print

One request shape serves the CSV file and the print data. Built: `platform/report` in the API and `src/components/print/` in `hr-web`. `export-csv` adds the writer. `print-report` adds the layout.

## Contract

| Operation | Answer | Key |
|---|---|---|
| `POST <base>/export` | the CSV file | `<module>:export` |
| `POST <base>/print` | JSON: columns, rows, count, time | `<module>:export`, because it also takes the data out |

Request body:

| Field | Rule |
|---|---|
| filters and sort | the same fields and checks as the list. The sort column comes from a fixed list (D05) |
| `ids` | optional, unique, at most the row cap: only the selected rows |
| `columns` | optional, unique, from a fixed list, in the order of the table |

- No cursor and no limit field. The body is POST, because a filter can hold a name (FS11).
- 422 `validation_failed` with the count and the cap when there are too many rows.
- 404 when one of the `ids` is not in this Company. 409 `invalid_state` when a selected row no longer matches the filter.
- 429 `rate_limited` above the limit of the operation (S15).

## API

`report.Maker.Make` counts the call, takes one of the two places, and writes the audit entry. `report.Read` does steps 2 to 5. `report.Fill` picks the columns.

1. `Require` the key, and the key of each sensitive column.
2. Open one transaction with `db.ListRead`: one snapshot, so count and rows agree.
3. Count first. Refuse above the cap before you read a row (S18).
4. Read with the repository filter of the list, the sort, and `id` as the last sort column.
5. Selected rows: compare the count with the number of `ids`.
6. Write one audit entry: who, which report, which columns, the filter names, and the row count. Never the filter values that name a
   person, and never the rows (S02, S28). It commits before the file leaves the API.

`db.ListRead` is read-only, so the audit entry needs its own transaction after it. When the audit fails, send no file.

## hr-web

- "CSV" and "Cetak" sit at the right of the toolbar (DS-B02). With selected rows they read "CSV (12)" and "Cetak (12)".
- They show only with the right (`rbac`). Without it the checkboxes are absent too. "CSV" is disabled while the file is made.
- `useReports` gives both buttons and the message. The request comes from the query of the list, so the file equals the screen. It drops the page and
  sends the visible columns in their order.
- A filter change clears the selection. A page change keeps it.
- Zero rows: "Tidak ada data untuk diunduh." Over the cap: the text of the API holds the count and the cap.
- The web server takes a body of 64 KB (S06), so about 1 600 selected rows. More answers 413: "Terlalu banyak baris terpilih. Kurangi pilihan, atau pakai
  filter."

A server function can return a `Response`, and the call gives it to the browser
(<https://tanstack.com/start/latest/docs/framework/react/guide/server-functions>).

`csvFile` of `src/server/report.ts` makes that `Response`, and `save` of `use-reports.tsx` writes the file. Send bytes (`parseAs: "arrayBuffer"`): a text loses
the BOM.

- The server function copies the body and only the headers that the browser needs. It maps an API error to `ApiError` before it
  returns a `Response`.
- The file name is Indonesian, in kebab case, with the date and without a name of a person: `karyawan-2027-01-15.csv`.

## Tests

- [ ] All rows of the filter, not one page. Selected rows across two pages.
- [ ] The order equals the list, also with equal sort values.
- [ ] One row over the cap: refused, and no row was read.
- [ ] 401, 403, another Company, an id of another Company among valid ones.
- [ ] One audit entry with the count and without values.
- [ ] Web app: hidden without the right, one request per click, the text over the cap, the selection after a filter change.

## Plan rows

`contract` (request, columns, key) → `be` service and operation → `fe` server function and button → `docs` → `qa`. A new export key is
Standard at least; with the button and a new contract it is Full.
