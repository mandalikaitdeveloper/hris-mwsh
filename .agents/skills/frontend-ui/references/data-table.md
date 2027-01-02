# Data table: TanStack Table 9, driven by the API

Rules: FU01, FU04, FU06, FT08, DS-G01 to DS-G06, DS-B02, DS-T02. Used in `hr-web`; `employee-web` shows cards or rows.
Working code: `packages/ui/src/components/data-table.tsx` and its `data-table-*` and `table-columns*` files. Lists:
`apps/hr-web/src/features/company/components/company-list.tsx` and `apps/hr-web/src/features/account/components/people-page.tsx`.

It is the only table of the web apps. An app never imports `@hris/ui/table` (grep 6y). When a screen needs a new part, extend `DataTable` for every list.

| Form | Use for | Parts |
|---|---|---|
| `list` (default) | records: one row opens one record | toolbar, sort, selection, columns, reports, "Detail", and one of two paging parts: `pager` or `feed` |
| `plain` | a small fixed table inside a page or a wizard | header and rows; an optional `Row` wraps the cells, for example for a drag |

## Version 9 differs from version 8

| Version 8 | Version 9 |
|---|---|
| `useReactTable({ ... })` | `useTable({ features, ... })` |
| `getCoreRowModel()` | gone: the core row model is automatic |
| every feature is there | register it: `tableFeatures({ rowSortingFeature })`. An API without its feature does not exist |
| `ColumnDef<Row>` | `ColumnDef<typeof features, Row, Value>` |
| `createColumnHelper<Row>()` | `createColumnHelper<typeof features, Row>()`, then `helper.columns([...])` |
| `flexRender(def, context)` | `<table.FlexRender cell={cell} />` and `<table.FlexRender header={header} />` |
| `declare module` for the column meta | `columnMeta: metaHelper<{ align?: "right" }>()` in the features |
| `row.getVisibleCells()` | `row.getAllCells()`, or the first one with `columnVisibilityFeature` |

Never use `useLegacyTable`. The package ships its own guide: `node_modules/@tanstack/table-core/skills/`.

## Props of the form `list`

| Prop | Meaning |
|---|---|
| `name` | stable and unique. It names the saved choice of the columns: `localStorage`, key `hris-table:<name>`, column ids only (FS14) |
| `label` | the title of the toolbar and the accessible name of the table |
| `columns`, `rows` | stable references: module scope, `useMemo`, or the query result. `rows` is `undefined` until the first answer |
| `getRowId`, `nameOf` | the id of the record (FT08), and its name for the checkbox and the detail button |
| `total`, `pager` | the numbered list: from the answer of the API, and `pagerOf(query, onSearch)` |
| `feed` | the infinite list, in place of `total` and `pager`: `count`, `hasMore`, `loading`, `failed`, `onMore`, `text`. It has no selection (ADR 0004) |
| `sort`, `onSort` | the sort key of the API, with "-" for the descending order, from the URL and back into it |
| `detail` | `{ link }` for a record with a page, `{ onOpen }` for a sheet |
| `selection`, `reports` | `useSelection(...)` and `useReports(...).buttons`. Give both only with the export right |
| `onReload`, `busy` | `query.refetch`, and `query.isPlaceholderData`: the old rows stay, dimmed |
| `error` | a text and "Coba Lagi", above the rows that are still there |
| `empty` | the text of this empty case (DS-G06) |

The table has no row model for sort, filter, or page: the API does that work (FU06).

## Columns

```tsx
const column = columnHelper<CompanyRow>();
const columns = column.columns([
    column.accessor("name", { header: "Nama", meta: { sortable: true, identifier: true }, cell: … }),
    column.accessor("employee_count", { header: "Karyawan", meta: { align: "right" }, cell: … }),
]);
```

| `meta` | Effect |
|---|---|
| `identifier` | exactly one column. It stays in view. It and the columns before it cannot be moved, hidden, or pinned |
| `sortable` | the header is a button. The `id` of the column is the sort key of the API |
| `align: "right"` | a number: right, in the font for digits (DS-T02, ADR 0021) |
| `narrow` | as wide as its content |
| `reports` | the ids in the CSV and the print, for a column that shows more than one value, for example the name with the username below it |

- Do not annotate the array: `helper.columns` keeps the type of each value.
- The `id` is also the key of the column in the CSV and the print. Keep the three equal.
- The component adds the checkbox and "Detail". Never write them as a column.
- An enum shows through `<feature>.labels.ts` (FU07). An empty value is "—".
- A list with more than about ten columns moves them to `components/<feature>-columns.tsx`.
- With a changing value in the cells, for example a drag, keep the columns at module scope and read the value from a context
  (`positions-table.tsx`). New columns mount each cell again and lose the focus.

## Fixed parts

- The header of each other column has a grip, its name with the sort, and a pin button (`data-table-head.tsx`). "Kolom" holds the order and the
  visibility only.
- A pin is refused only when the table scrolls sideways and less than 200 px stay free. A narrow window drops the pins first, then the columns before
  the identifier (`table-columns-pins.ts`).
- A value stays on one line, so the table grows and scrolls. Only a value wider than `max-w-80` breaks.
- `data-table-rail.tsx` is the bar inside the frame, below the columns that scroll. It shows only when columns are outside the view. It takes the pointer,
  the wheel, and the keyboard. The mouse can also pull the cells that are not fixed (`data-table-scroll.ts`).
- During the drag of a header, the other columns of that side make room (`table-columns-motion.ts`). Only the content of a header slides, so the drop
  targets stay.
- The header, the pinned columns, and "Detail" are `sticky` with a `z-index`. The scroll box is `isolate`, so they never cover a popover (L006).
- A fixed cell needs an opaque background, also on hover and when selected. Borders are separate: a collapsed border does not move with the cell.

## Not built

- **Bulk actions** ("Aksi"): add them to the toolbar with the first screen that needs them. Never disable a row checkbox (DS-G05).
- **The mode `infinite-virtual`** (`../../frontend-route/references/list-modes.md`): the body draws each loaded row.
- **Editing in a cell:** not planned. Ask the user first: it needs its own save, error, and version rules.

## Tests (FQ02)

- [ ] A header click and a page button call back with the new URL state, and the rows keep their order.
- [ ] Loading, empty, no match, error, and an error during a reload.
- [ ] `aria-sort` on the sorted header.
- [ ] A person without the right sees no action.
