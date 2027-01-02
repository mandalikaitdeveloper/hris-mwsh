import { type ColumnDef, createColumnHelper, metaHelper, type RowData, tableFeatures } from "@tanstack/react-table";

export type ColumnMeta = {
    align?: "right";
    /** As wide as its content, so the other columns get the room. */
    narrow?: boolean;
    /** The API sorts by this column. Its id is the sort key. */
    sortable?: boolean;
    /** The link of the record. It stays in view. The columns before it keep their place, and scroll away below it. */
    identifier?: boolean;
    /** The ids in the CSV and the print, for a column that shows more than one value. Without it: its own id. */
    reports?: string[];
};

/** No feature for sort, filter, or page is registered: the API does that work (FU06). */
export const features = tableFeatures({ columnMeta: metaHelper<ColumnMeta>() });

export const columnHelper = <T extends RowData>() => createColumnHelper<typeof features, T>();
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- reason: each column has its own value type (FT01)
export type Columns<T extends RowData> = ColumnDef<typeof features, T, any>[];

/** The id that TanStack Table gives: the `id`, or the key of the accessor. */
export function columnId<T extends RowData>(column: Columns<T>[number]): string {
    return column.id ?? ("accessorKey" in column ? String(column.accessorKey) : "");
}
