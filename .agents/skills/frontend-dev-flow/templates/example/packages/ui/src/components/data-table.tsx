import {
    type ColumnDef,
    createColumnHelper,
    metaHelper,
    type RowData,
    rowSortingFeature,
    tableFeatures,
    useTable,
} from "@tanstack/react-table";
import { ArrowDown, ArrowUp } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "../cn";
import { Alert } from "./alert";
import { Button } from "./button";

export type Sort<K extends string = string> = { sort: K; dir: "asc" | "desc" };

/** Server-driven: no row model for sort, filter, or page is registered. The API does that work (FU06). */
const features = tableFeatures({ rowSortingFeature, columnMeta: metaHelper<{ align?: "right" }>() });

export const columnHelper = <T extends RowData>() => createColumnHelper<typeof features, T>();
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- reason: each column has its own value type (FT01)
export type Columns<T extends RowData> = ColumnDef<typeof features, T, any>[];

type Props<T extends RowData> = {
    label: string;
    /** Keep both stable: module scope or `useMemo`. */
    columns: Columns<T>;
    rows: T[] | undefined;
    getRowId: (row: T) => string;
    sort: Sort;
    onSort: (sort: Sort) => void;
    /** The old rows stay, dimmed, while the next ones load (DS-M04). */
    busy?: boolean;
    error?: { text: string; onRetry: () => void };
    empty: ReactNode;
};

export function DataTable<T extends RowData>(props: Props<T>) {
    const { label, columns, rows, getRowId, sort, onSort, busy = false, error, empty } = props;
    if (error && !rows) {
        return (
            <Alert>
                {error.text}
                <Button variant="outline" onClick={error.onRetry}>
                    Coba Lagi
                </Button>
            </Alert>
        );
    }
    if (!rows) return <TableSkeleton />;
    if (rows.length === 0)
        return <div className="rounded-md border border-border bg-card p-8 text-center">{empty}</div>;
    return <Grid {...{ label, columns, rows, getRowId, sort, onSort, busy }} />;
}

type GridProps<T extends RowData> = Omit<Props<T>, "rows" | "error" | "empty"> & { rows: T[] };

function Grid<T extends RowData>({ label, columns, rows, getRowId, sort, onSort, busy }: GridProps<T>) {
    const table = useTable({
        features,
        columns,
        data: rows,
        getRowId,
        manualSorting: true,
        state: { sorting: [{ id: sort.sort, desc: sort.dir === "desc" }] },
    });
    return (
        <div className="overflow-x-auto rounded-md border border-border bg-card" aria-busy={busy}>
            <table aria-label={label} className={cn("w-full text-sm", busy && "opacity-60")}>
                <thead className="border-b border-border bg-muted text-[11px] font-black tracking-wider text-muted-foreground uppercase">
                    {table.getHeaderGroups().map((group) => (
                        <tr key={group.id}>
                            {group.headers.map(({ id, column, isPlaceholder }, index) => {
                                const sorted = column.getIsSorted();
                                const text = isPlaceholder ? null : <table.FlexRender header={group.headers[index]!} />;
                                return (
                                    <th
                                        key={id}
                                        scope="col"
                                        aria-sort={sorted ? (sorted === "asc" ? "ascending" : "descending") : undefined}
                                        className={cn("px-4 py-3", align(column.columnDef.meta))}
                                    >
                                        {column.getCanSort() ? (
                                            <Button
                                                variant="ghost"
                                                className="min-h-0 px-0 text-[11px] font-black tracking-wider uppercase"
                                                onClick={() =>
                                                    onSort({ sort: id, dir: sorted === "asc" ? "desc" : "asc" })
                                                }
                                            >
                                                {text}
                                                {sorted === "asc" && <ArrowUp aria-hidden className="size-4" />}
                                                {sorted === "desc" && <ArrowDown aria-hidden className="size-4" />}
                                            </Button>
                                        ) : (
                                            text
                                        )}
                                    </th>
                                );
                            })}
                        </tr>
                    ))}
                </thead>
                <tbody>
                    {table.getRowModel().rows.map((row) => (
                        <tr key={row.id} className="border-b border-border last:border-0">
                            {row.getAllCells().map((cell) => (
                                <td key={cell.id} className={cn("px-4 py-3", align(cell.column.columnDef.meta))}>
                                    <table.FlexRender cell={cell} />
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

const align = (meta?: { align?: "right" }) => (meta?.align === "right" ? "text-right font-mono tabular-nums" : "text-left");

const TableSkeleton = () => (
    <div role="status" aria-label="Memuat data" className="flex flex-col gap-2">
        {["a", "b", "c", "d"].map((key) => (
            <div key={key} className="h-10 animate-pulse rounded-md bg-muted" />
        ))}
    </div>
);
