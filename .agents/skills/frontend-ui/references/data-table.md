# Data table: TanStack Table 9, driven by the API

Rules: FU01, FU04, FU06, FT08, DS-G01 to DS-G06, DS-B02, DS-T02. Used in `hr-web`; `employee-web` shows cards or rows.
Working code: `../../frontend-dev-flow/templates/example/packages/ui/src/components/data-table.tsx` and
`../../frontend-dev-flow/templates/example/apps/hr-web/src/features/division/components/division-list.tsx`.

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

## Props of `DataTable`

| Prop | Meaning |
|---|---|
| `label` | the accessible name of the table |
| `columns`, `rows` | stable references: module scope, `useMemo`, or the query result. `rows` is `undefined` until the first answer |
| `getRowId` | the id of the record (FT08) |
| `sort`, `onSort` | from the URL, and back into it |
| `busy` | dims the old rows while the next ones load: `query.isPlaceholderData` |
| `error` | a text and "Coba Lagi". It shows only when there are no rows |
| `empty` | the text of this empty case (DS-G06) |

`manualSorting: true` and no row model for sort, filter, or page: the table never changes the order itself.

## Columns

```tsx
const column = columnHelper<DivisionRow>();

const columns = useMemo(
    () =>
        column.columns([
            column.accessor("name", {
                header: "Nama",
                cell: ({ getValue }) => <span className="font-bold">{getValue()}</span>,
            }),
            column.accessor("employee_count", {
                header: "Karyawan",
                enableSorting: false,
                meta: { align: "right" },
                cell: ({ getValue }) => formatNumber(getValue()),
            }),
        ]),
    [],
);
```

- Do not annotate the array: `helper.columns` keeps the type of each value.
- The `id` of a sortable column is the sort value of the API. Set `enableSorting: false` on every other column.
- The identifier is first and bold. Numbers are right-aligned with `tabular-nums` (digits of one width: ADR 0021). The actions are last (DS-G02 to DS-G04).
- An enum shows through `<feature>.labels.ts` (FU07). An empty value is "—".
- A list with more than about ten columns moves them to `components/<feature>-columns.tsx`.

## Around the table

| Part | Rule |
|---|---|
| Toolbar | title, selection count, and "Aksi" left; reload, columns, "CSV", "Cetak", "Lainnya" right (DS-B02) |
| Footer of `paged` | the row count of the page, "Halaman Pertama", "Berikutnya". No total and no page number (ADR 0004) |
| Wide table | scrolls in its own container; the header stays; the first column may stay |
| First load | a skeleton in the shape of the table |
| Reload that failed | keep the rows and show an `Alert` above the table |

## Add a part when a screen needs it

- **Selection:** `rowSelectionFeature` with controlled state. The key is the row id. A filter change clears it; a page change
  keeps it. Never disable a row checkbox (DS-G05).
- **Column choice and order:** `columnVisibilityFeature`, `columnOrderingFeature`. The choice may go into `localStorage` below
  a stable table name. It holds column ids only.
- **Many rows:** the mode `infinite-virtual` (`../../frontend-route/references/list-modes.md`).
- **Editing in a cell:** not planned. Ask the user first: it needs its own save, error, and version rules.

## Tests (FQ02)

- [ ] A header click and a page button call back with the new URL state, and the rows keep their order.
- [ ] Loading, empty, no match, error, and an error during a reload.
- [ ] `aria-sort` on the sorted header.
- [ ] A person without the right sees no action.
