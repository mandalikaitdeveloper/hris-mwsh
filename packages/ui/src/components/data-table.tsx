import { UI_TEXT } from "@hris/web-core/messages";
import type { RowData } from "@tanstack/react-table";
import { RotateCw } from "lucide-react";
import { type ComponentProps, type ReactNode, useMemo, useRef, useState } from "react";
import { cn } from "../cn";
import { Alert } from "./alert";
import { Button } from "./button";
import { columnId, type Columns } from "./data-table-columns";
import { type Feed, FeedBar } from "./data-table-feed";
import { ListGrid, type ListGridProps, PlainGrid } from "./data-table-grid";
import type { MoveColumn } from "./data-table-head";
import { type Pager, PagerBar } from "./data-table-pager";
import { Toolbar } from "./data-table-toolbar";
import { Skeleton } from "./skeleton";
import { arrange, type Layout, placedAt, sideOf, useLayout } from "./table-columns";
import { ColumnsButton } from "./table-columns-button";
import { useColumnSlide } from "./table-columns-motion";
import { fitsPin } from "./table-columns-pins";

export { columnHelper, type Columns } from "./data-table-columns";
export type { Feed } from "./data-table-feed";
export type { Selection } from "./data-table-grid";
export type { Pager } from "./data-table-pager";
/** The row that a `Row` of the form `plain` renders. */
export { TableRow as DataTableRow } from "./table";

/** A list of records: toolbar, header with the sort, rows with the detail, and pager (DS-F07). */
type CommonProps<T extends RowData> = Omit<ListGridProps<T>, "rows" | "selection"> & {
    form?: "list";
    /** Names the saved choice of the columns in this browser. Stable and unique. */
    name: string;
    /** Undefined until the first answer. Keep `rows` and `columns` stable: module scope, `useMemo`, or the query result. */
    rows: T[] | undefined;
    onReload: () => void;
    /** "CSV" and "Cetak". They get the ids of the columns on the screen, in their order. */
    reports?: (columns: string[]) => ReactNode;
    /** The old rows stay, dimmed, while the next ones load (DS-M04). */
    busy?: boolean;
    error?: { text: string; onRetry: () => void };
    empty: ReactNode;
};

/** The pager has two forms (DS-F07): page numbers with a total, or an infinite list, which has no selection (ADR 0004). */
type ListProps<T extends RowData> = CommonProps<T> &
    (
        | { total: number | undefined; pager: Pager; selection?: ListGridProps<T>["selection"]; feed?: never }
        | { feed: Feed; total?: never; pager?: never; selection?: never }
    );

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
    const { label, columns, rows, total, selection, onReload, pager, feed, reports } = props;
    const { busy = false, error, empty } = props;
    const tableRef = useRef<HTMLTableElement>(null);
    const { fixed, movable, ids } = useMemo(() => splitColumns(columns), [columns]);
    const { layout, save } = useLayout(props.name, ids);
    const arranged = useMemo(() => {
        const byId = new Map(movable.map((column) => [columnId(column), column]));
        return [...fixed, ...arrange(ids, layout, true).flatMap((id) => byId.get(id) ?? [])];
    }, [fixed, movable, ids, layout]);
    const slide = useColumnSlide(tableRef);
    const [refused, setRefused] = useState(false);
    const change = (next: Layout | undefined) => {
        setRefused(false);
        slide.change(() => save(next));
    };
    const move: MoveColumn = (id, side, over) => {
        // A change of the side needs no more room.
        if (side && !sideOf(layout, id) && !fitsPin(tableRef.current, layout, id)) return setRefused(true);
        change(placedAt(layout, ids, id, side, over));
    };
    return (
        <div className="flex min-w-0 flex-col gap-3">
            <Toolbar label={label} total={total} selection={selection} onReload={onReload}>
                <ColumnsButton
                    fixed={fixed.map(named)}
                    columns={movable.map(named)}
                    layout={layout}
                    onChange={change}
                    move={move}
                />
                {reports?.(arranged.flatMap((column) => column.meta?.reports ?? columnId(column)))}
            </Toolbar>
            <p role="status" className={cn("text-help text-warning", !refused && "sr-only")}>
                {refused && UI_TEXT.pinRefused}
            </p>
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
                        <ListGrid
                            {...props}
                            columns={arranged}
                            rows={rows}
                            tableRef={tableRef}
                            layout={layout}
                            move={move}
                            slide={slide}
                        />
                    ) : (
                        <div className="rounded-md border border-border bg-card p-8 text-center text-body">
                            {pager && total ? <PageGone onFirst={() => pager.onPage(1)} /> : empty}
                        </div>
                    )}
                </div>
            )}
            {pager && rows && rows.length > 0 && total !== undefined && (
                <PagerBar label={label} total={total} pager={pager} />
            )}
            {feed && rows && rows.length > 0 && (
                <FeedBar feed={feed} rows={rows} paused={busy || !!error} table={tableRef} />
            )}
        </div>
    );
}

/** The identifier and the columns before it keep their place. The person arranges the others. */
function splitColumns<T extends RowData>(columns: Columns<T>) {
    const end = columns.findIndex((column) => column.meta?.identifier) + 1;
    const movable = columns.slice(end);
    return { fixed: columns.slice(0, end), movable, ids: movable.map(columnId) };
}

const named = <T extends RowData>(column: Columns<T>[number]) => ({
    id: columnId(column),
    name: typeof column.header === "string" ? column.header : columnId(column),
});

/** The address asks for a page after the last one, for example after a delete. */
function PageGone({ onFirst }: { onFirst: () => void }) {
    return (
        <div className="flex flex-col items-center gap-3">
            <p className="font-bold">{UI_TEXT.listPageGone}</p>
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
