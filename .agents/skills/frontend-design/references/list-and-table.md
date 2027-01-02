# Lists, filters, and tables

Rules: DS-G01 to DS-G06, DS-B02, DS-B06. `frontend-ui` owns how the `DataTable` is built, `frontend-route` the URL state.

## Filter row

- Order: search, filters, reset. Show the filters that are used often or that reduce the list strongly.
- Preset a value that makes sense, above all for a date range.
- A filter applies at once. Many filters may sit in a dialog behind "Filter (2)", with "Terapkan" and "Hapus Filter".
- Clear the row selection when the search, a filter, or the sort changes.
- Search waits 300ms after typing, matches "contains", and ignores case. The API owns the match (FU06).
- A search that can hold a name or an identity number stays out of the URL (FS11). The page says nothing about it; after a
  reload the box is empty.

## Tabs

- Use them for a predefined view of one data set. Use a compact switch for 2 or 3 display modes.
- Show a count only when the API returns it: "Menunggu (4)". Never show a row with one tab.
- The active tab is in the URL. Its row scrolls inside its own container.

## Toolbar

- One toolbar directly above the header, with one control height.
- Left: the table title with the total, "Pengguna (45)", then "12 terpilih" with a clear button, then the menu "Aksi" with the bulk actions.
- Right: reload, columns, "CSV", "Cetak", "Lainnya". "Lainnya" holds import and other data actions.
- With selected rows, the export buttons read "CSV (12)" and "Cetak (12)" and report those rows only.
- The total comes from the API (ADR 0028). An infinite list has none: do not invent one from the loaded rows.

## Row actions

| Scope | Place |
|---|---|
| The table or the selected rows | Toolbar |
| One record with a detail | Last column "Detail": one arrow button. Its actions are on the page or in the sheet of the record |
| One row without a detail | Last column: one `DropdownMenu`, or at most two buttons |
| One cell | Inside the cell |

- The trigger has the tooltip "Pilih Aksi" and an accessible name with the row: "Aksi untuk Budi Santoso".
- The main action is first. A destructive one is last, after a separator, and opens an `AlertDialog`.
- Close the menu before its dialog opens. After the dialog, focus returns to the trigger of the same row.
- Hide an action that the user cannot use for this row.

## Selection and bulk actions

- Show checkboxes only when the person can use a selection: a bulk action, or the export right.
- The checkbox column is first. Never disable a checkbox (DS-G05).
- Before a partial run, warn: "2 dari 5 karyawan tidak dapat diproses. Proses sisanya?"
- A full success is a toast. A partial result shows the failed rows with their reason.
- The count sits on the action: "Hapus (3)".

## Columns

- Identifier first, bold, never hidden. A second code sits below it or beside it.
- Text, code, and status left. Numbers right. The header aligns like its cells.
- Plan about 8 columns at full width, 3 to 5 in a narrow panel, 1 or 2 on a phone. Drop low-priority columns first.
- An empty cell shows "—". Never "N/A", "null", or 0 for a missing value.
- Never wrap or cut a number. Cut only secondary text, with the full text one step away, also with the keyboard.
- A list never shows an identity number, a bank account, or a salary as a default column.

## Sort

- Set a meaningful first sort. Offer both directions. The API sorts (FU06).
- Sort a status by its order in the work, not by its label.

## Loading more

The user chooses the mode per screen (`AGENTS.md` → Open decisions). Record it in `ui.md`.

| Mode | Footer |
|---|---|
| `paged` | "1-20 dari 45", rows per page, "1 / 3", four page buttons |
| `infinite` | loaded count, "Muat Lagi" |
| `infinite-virtual` | as `infinite`, with rows of one fixed height |

## Empty and loading

| Case | Show |
|---|---|
| No record yet | "Belum ada <objek>", one line, and the create action when allowed |
| No match | "<Objek> tidak ditemukan" and "Ubah pencarian atau filter." |
| Load failed | "<Objek> tidak dapat dimuat" and "Coba Lagi" |
| Filter needed | "Pilih <filter> untuk menampilkan <objek>" |

- Show a table skeleton at the first load. Keep header and filters usable.
- During a filter change, keep the old rows dimmed. Never show old rows as the result of the new filter.

## Deleted records

A view of deleted records follows DS-B06. Use it only when the module keeps deleted rows (D11). It clears the selection
when the user enters or leaves it.
