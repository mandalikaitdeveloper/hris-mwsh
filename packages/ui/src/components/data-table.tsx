import type { RowData } from "@tanstack/react-table";
import { RotateCw } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { cn } from "../cn";
import { Alert } from "./alert";
import { Button } from "./button";
import { columnId } from "./data-table-columns";
import { ListGrid, type ListGridProps, PlainGrid } from "./data-table-grid";
import { type Pager, PagerBar } from "./data-table-pager";
import { Toolbar } from "./data-table-toolbar";
import { Skeleton } from "./skeleton";

export { columnHelper, type Columns } from "./data-table-columns";
export type { Selection } from "./data-table-grid";
/** The row that a `Row` of the form `plain` renders. */
export { TableRow as DataTableRow } from "./table";

/** A list of records: toolbar, header with the sort, rows with the detail, and pager (DS-F07). */
type ListProps<T extends RowData> = Omit<ListGridProps<T>, "rows"> & {
    form?: "list";
    /** Undefined until the first answer. Keep `rows` and `columns` stable: module scope, `useMemo`, or the query result. */
    rows: T[] | undefined;
    total: number | undefined;
    onReload: () => void;
    pager: Pager;
    /** "CSV" and "Cetak". They get the ids of the columns on the screen, in their order. */
    reports?: (columns: string[]) => ReactNode;
    /** The old rows stay, dimmed, while the next ones load (DS-M04). */
    busy?: boolean;
    error?: { text: string; onRetry: () => void };
    empty: ReactNode;
};

type Props<T extends RowData> = ListProps<T> | ({ form: "plain" } & ComponentProps<typeof PlainGrid<T>>);

/** The one table of the web apps (FU01). */
export function DataTable<T extends RowData>(props: Props<T>) {
    if (props.form === "plain") {
        const { form: _, ...plain } = props;
        return <PlainGrid {...plain} />;
    }
    return <ListTable {...props} />;
}

function ListTable<T extends RowData>(props: ListProps<T>) {
    const { label, columns, rows, total, selection, onReload, pager, reports, busy = false, error, empty } = props;
    const shown = columns.map(columnId);
    return (
        <div className="flex min-w-0 flex-col gap-3">
            <Toolbar label={label} total={total} selection={selection} onReload={onReload}>
                {reports?.(shown)}
            </Toolbar>
            {error && (
                <Alert>
                    {error.text}
                    <Button variant="outline" onClick={error.onRetry}>
                        <RotateCw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            )}
            {!rows && !error && <TableSkeleton />}
            {rows && (
                <div aria-busy={busy} className={cn(busy && "opacity-60")}>
                    {rows.length > 0 ? (
                        <ListGrid {...props} rows={rows} />
                    ) : (
                        <div className="rounded-md border border-border bg-card p-8 text-center text-body">
                            {total ? <PageGone onFirst={() => pager.onPage(1)} /> : empty}
                        </div>
                    )}
                </div>
            )}
            {rows && rows.length > 0 && total !== undefined && <PagerBar label={label} total={total} pager={pager} />}
        </div>
    );
}

/** The address asks for a page after the last one, for example after a delete. */
function PageGone({ onFirst }: { onFirst: () => void }) {
    return (
        <div className="flex flex-col items-center gap-3">
            <p className="font-bold">Halaman ini tidak ada lagi.</p>
            <Button variant="outline" onClick={onFirst}>
                Ke Halaman Pertama
            </Button>
        </div>
    );
}

const TableSkeleton = () => (
    <div role="status" aria-label="Memuat data" className="flex flex-col gap-2">
        {["a", "b", "c", "d"].map((key) => (
            <Skeleton key={key} className="h-10" />
        ))}
    </div>
);
