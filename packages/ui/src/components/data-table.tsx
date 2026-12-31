import {
    type ColumnDef,
    createColumnHelper,
    metaHelper,
    type RowData,
    tableFeatures,
    useTable,
} from "@tanstack/react-table";
import { ArrowRight, ChevronsLeft, RotateCw } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "../cn";
import { Alert } from "./alert";
import { Button } from "./button";
import { Skeleton } from "./skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "./table";

/** No feature for sort, filter, or page is registered: the API does that work (FU06). */
const features = tableFeatures({ columnMeta: metaHelper<{ align?: "right" }>() });

export const columnHelper = <T extends RowData>() => createColumnHelper<typeof features, T>();
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- reason: each column has its own value type (FT01)
export type Columns<T extends RowData> = ColumnDef<typeof features, T, any>[];

/** A keyset list has no total and no page number (ADR 0004). */
export type Pager = {
    /** The list shows a later page: its URL holds a cursor. */
    hasPrevious: boolean;
    nextCursor?: string | null;
    onFirst: () => void;
    onNext: (cursor: string) => void;
};

type Props<T extends RowData> = {
    label: string;
    /** Keep both stable: module scope, `useMemo`, or the query result. */
    columns: Columns<T>;
    rows: T[] | undefined;
    getRowId: (row: T) => string;
    pager?: Pager;
    /** The old rows stay, dimmed, while the next ones load (DS-M04). */
    busy?: boolean;
    error?: { text: string; onRetry: () => void };
    empty: ReactNode;
};

export function DataTable<T extends RowData>(props: Props<T>) {
    const { label, columns, rows, getRowId, pager, busy = false, error, empty } = props;
    const failed = error && (
        <Alert>
            {error.text}
            <Button variant="outline" onClick={error.onRetry}>
                <RotateCw aria-hidden />
                Coba Lagi
            </Button>
        </Alert>
    );
    if (!rows) return failed || <TableSkeleton />;
    return (
        <div className="flex min-w-0 flex-col gap-3">
            {failed}
            <div aria-busy={busy} className={cn(busy && "opacity-60")}>
                {rows.length === 0 ? (
                    <div className="rounded-md border border-border bg-card p-8 text-center text-body">{empty}</div>
                ) : (
                    <Grid {...{ label, columns, rows, getRowId }} />
                )}
            </div>
            {pager && (rows.length > 0 || pager.hasPrevious) && (
                <PagerBar label={label} count={rows.length} busy={busy} {...pager} />
            )}
        </div>
    );
}

type GridProps<T extends RowData> = Pick<Props<T>, "label" | "columns" | "getRowId"> & { rows: T[] };

function Grid<T extends RowData>({ label, columns, rows, getRowId }: GridProps<T>) {
    const table = useTable({ features, columns, data: rows, getRowId });
    return (
        <Table label={label}>
            <TableHeader>
                {table.getHeaderGroups().map((group) => (
                    <TableRow key={group.id}>
                        {group.headers.map((header) => (
                            <TableHead key={header.id} className={align(header.column.columnDef.meta)}>
                                {header.isPlaceholder ? null : <table.FlexRender header={header} />}
                            </TableHead>
                        ))}
                    </TableRow>
                ))}
            </TableHeader>
            <TableBody>
                {table.getRowModel().rows.map((row) => (
                    <TableRow key={row.id}>
                        {row.getAllCells().map((cell) => (
                            <TableCell key={cell.id} className={align(cell.column.columnDef.meta)}>
                                <table.FlexRender cell={cell} />
                            </TableCell>
                        ))}
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

const align = (meta?: { align?: "right" }) =>
    meta?.align === "right" ? "text-right font-mono tabular-nums" : undefined;

function PagerBar({
    label,
    count,
    busy,
    hasPrevious,
    nextCursor,
    onFirst,
    onNext,
}: Pager & { label: string; count: number; busy: boolean }) {
    return (
        <nav aria-label={`Halaman ${label}`} className="flex flex-wrap items-center justify-end gap-2">
            <p className="mr-auto text-help text-muted-foreground">{count} baris</p>
            <Button variant="outline" size="sm" disabled={!hasPrevious} onClick={onFirst}>
                <ChevronsLeft aria-hidden />
                Halaman Pertama
            </Button>
            <Button
                variant="outline"
                size="sm"
                // While the old rows show, their cursor belongs to the page before.
                disabled={!nextCursor || busy}
                onClick={() => nextCursor && onNext(nextCursor)}
            >
                Berikutnya
                <ArrowRight aria-hidden />
            </Button>
        </nav>
    );
}

const TableSkeleton = () => (
    <div role="status" aria-label="Memuat data" className="flex flex-col gap-2">
        {["a", "b", "c", "d"].map((key) => (
            <Skeleton key={key} className="h-10" />
        ))}
    </div>
);
