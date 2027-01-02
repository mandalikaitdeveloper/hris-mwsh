import { type RowData, useTable } from "@tanstack/react-table";
import { ChevronRight } from "lucide-react";
import {
    type ComponentType,
    type CSSProperties,
    type ReactElement,
    type ReactNode,
    type RefObject,
    useId,
} from "react";
import { cn } from "../cn";
import { Button } from "./button";
import { Checkbox } from "./checkbox";
import { columnId, type ColumnMeta, type Columns, features } from "./data-table-columns";
import { HeadCell, type MoveColumn, PinMenu, useColumnDrag } from "./data-table-head";
import { ScrollRail } from "./data-table-rail";
import { useSideScroll } from "./data-table-scroll";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "./table";
import { type Layout, type Side, sideOf } from "./table-columns";
import type { ColumnSlide } from "./table-columns-motion";
import { usePins } from "./table-columns-pins";
import { Tooltip } from "./tooltip";

/** How a row opens: a link for a record with a page, an action for a sheet. */
export type Detail<T> =
    { link: (row: T, icon: ReactNode) => ReactElement; onOpen?: never } | { onOpen: (row: T) => void; link?: never };

export type Selection = {
    /** The ids of `getRowId`, also those of other pages. */
    ids: string[];
    onChange: (ids: string[]) => void;
};

type PlainProps<T extends RowData> = {
    label: string;
    columns: Columns<T>;
    rows: T[];
    getRowId: (row: T) => string;
    /** Wraps the cells of one row, for example for a drag. It renders a `DataTableRow`. */
    Row?: ComponentType<{ row: T; children: ReactNode }>;
};

const look = (meta?: ColumnMeta) =>
    cn(meta?.align === "right" && "text-right", meta?.narrow && "w-px whitespace-nowrap");
const cellLook = (meta?: ColumnMeta) => cn(look(meta), meta?.align === "right" && "font-mono tabular-nums");

/** The header and the rows only. */
export function PlainGrid<T extends RowData>({ label, columns, rows, getRowId, Row }: PlainProps<T>) {
    const table = useTable({ features, columns, data: rows, getRowId });
    return (
        <Table label={label}>
            <TableHeader>
                {table.getHeaderGroups().map((group) => (
                    <TableRow key={group.id}>
                        {group.headers.map((header) => (
                            <TableHead key={header.id} className={look(header.column.columnDef.meta)}>
                                <table.FlexRender header={header} />
                            </TableHead>
                        ))}
                    </TableRow>
                ))}
            </TableHeader>
            <TableBody>
                {table.getRowModel().rows.map((row) => {
                    const cells = row.getAllCells().map((cell) => (
                        <TableCell key={cell.id} className={cellLook(cell.column.columnDef.meta)}>
                            <table.FlexRender cell={cell} />
                        </TableCell>
                    ));
                    return Row ? (
                        <Row key={row.id} row={row.original}>
                            {cells}
                        </Row>
                    ) : (
                        <TableRow key={row.id}>{cells}</TableRow>
                    );
                })}
            </TableBody>
        </Table>
    );
}

export type ListGridProps<T extends RowData> = Omit<PlainProps<T>, "Row"> & {
    /** The name of the record, for its checkbox and its detail button. */
    nameOf: (row: T) => string;
    /** The sort key of the API, with "-" for the descending order. */
    sort: string;
    onSort: (sort: string) => void;
    /** Without one the list has no "Detail" column: its records have no page (DS-G04). */
    detail?: Detail<T>;
    selection?: Selection;
};

type GridProps<T extends RowData> = ListGridProps<T> & {
    tableRef: RefObject<HTMLTableElement | null>;
    layout: Layout;
    move: MoveColumn;
    slide: ColumnSlide;
};

// Separate borders: a collapsed border does not move with a fixed cell. Each background is opaque, so nothing shows
// through a fixed cell.
const cellBase = "border-b py-1.5 [tbody>tr:last-child>&]:border-b-0";
const fixedCell = "sticky z-10 bg-card group-hover/row:bg-background group-data-[selected=true]/row:bg-muted";
const fixedHead = "z-30";
// No background and no layer of its own: during a drag the names slide over the headers beside them.
const freeHead = "relative bg-transparent";
const rowLook = "group/row border-0 [tbody>&]:hover:bg-background data-[selected=true]:bg-muted";
const boxCell = "left-0 w-12 min-w-12 px-3";
const detailCell = "right-0 w-20 border-l text-center";

// A value stays on one line, so the table grows and scrolls. Only a very long one breaks.
const cellContent = "w-max max-w-80";
/** Holds the scroll box and its bar. It shows the focus of the box. */
const frame =
    "overflow-hidden rounded-md border border-border bg-card has-[>[role=region]:focus-visible]:border-primary has-[>[role=region]:focus-visible]:ring-2 has-[>[role=region]:focus-visible]:ring-ring";

// The line between the fixed columns and the ones that scroll.
const edgeLine = {
    left: "after:pointer-events-none after:absolute after:inset-y-0 after:right-0 after:w-0.5 after:bg-primary/50",
    right: "after:pointer-events-none after:absolute after:inset-y-0 after:left-0 after:w-0.5 after:bg-primary/50",
};

/** Where a column stands. `edge`: it is the last one before the columns that scroll. */
type Place = { fixed: boolean; edge?: Side; className?: string; style?: CSSProperties };

export function ListGrid<T extends RowData>(props: GridProps<T>) {
    const tableId = useId();
    const { label, columns, rows, getRowId, nameOf, sort, onSort, detail, selection, layout, tableRef, move, slide } =
        props;
    const table = useTable({ features, columns, data: rows, getRowId });
    const selected = new Set(selection?.ids);
    const ids = columns.map(columnId);
    const { offsets, center } = usePins(tableRef, layout, ids);
    useSideScroll(tableRef, center.overflow > 0);
    const identifier = columns.findIndex((column) => column.meta?.identifier);
    const movable = ids.slice(identifier + 1);
    const drag = useColumnDrag(movable, move, slide);
    /** The columns up to the identifier are at the left. */
    const sideAt = (id: string): Side | undefined => (movable.includes(id) ? sideOf(layout, id) : "left");
    const fixedAt = (side: Side) => ids.filter((id) => sideAt(id) === side && offsets[id] !== undefined);
    const leftEdge = fixedAt("left").at(-1);
    const rightEdge = fixedAt("right")[0];
    const place = (id: string): Place => {
        const offset = offsets[id];
        if (offset === undefined) return { fixed: false };
        const edge = id === leftEdge ? "left" : id === rightEdge ? "right" : undefined;
        return { fixed: true, edge, className: edge && edgeLine[edge], style: { [sideAt(id) ?? "left"]: offset } };
    };
    const menuOf = (id: string, name: string) => {
        if (!movable.includes(id)) return;
        const side = sideOf(layout, id);
        const beside = movable.filter((other) => sideOf(layout, other) === side);
        const at = beside.indexOf(id);
        return <PinMenu id={id} name={name} side={side} before={beside[at - 1]} after={beside[at + 1]} move={move} />;
    };
    const toggle = (ids: string[], on: boolean) => {
        const next = new Set(selected);
        for (const id of ids) {
            if (on) next.add(id);
            else next.delete(id);
        }
        selection?.onChange([...next]);
    };
    const pageIds = rows.map(getRowId);
    const onPage = pageIds.filter((id) => selected.has(id)).length;
    return (
        <div className={frame}>
            <Table rail={center} id={tableId} ref={tableRef} label={label} className="border-separate border-spacing-0">
                <TableHeader className="sticky top-0 z-30 bg-muted">
                    {table.getHeaderGroups().map((group) => (
                        <TableRow key={group.id} className="border-0">
                            {selection && (
                                <TableHead data-column="" data-fixed="left" className={cn(fixedHead, boxCell)}>
                                    <Checkbox
                                        aria-label="Pilih semua di halaman ini"
                                        checked={onPage > 0 && (onPage === pageIds.length || "indeterminate")}
                                        onCheckedChange={(on) => toggle(pageIds, on === true)}
                                    />
                                </TableHead>
                            )}
                            {group.headers.map((header) => {
                                const { meta, header: name } = header.column.columnDef;
                                const id = header.column.id;
                                const { fixed, edge, className, style } = place(id);
                                return (
                                    <HeadCell
                                        key={header.id}
                                        data-column={id}
                                        data-fixed={
                                            meta?.identifier ? "left" : movable.includes(id) ? undefined : "lead"
                                        }
                                        data-edge={edge}
                                        style={style}
                                        className={cn(look(meta), fixed ? fixedHead : freeHead, className)}
                                        sorting={meta?.sortable ? { id, sort, onSort } : undefined}
                                        menu={menuOf(id, typeof name === "string" ? name : id)}
                                        {...drag(id, sideAt(id))}
                                    >
                                        <table.FlexRender header={header} />
                                    </HeadCell>
                                );
                            })}
                            {detail && (
                                <HeadCell
                                    data-column=""
                                    data-fixed="right"
                                    data-edge={rightEdge ? undefined : "right"}
                                    className={cn(fixedHead, detailCell, !rightEdge && edgeLine.right)}
                                    {...drag("", "right")}
                                >
                                    Detail
                                </HeadCell>
                            )}
                        </TableRow>
                    ))}
                </TableHeader>
                <TableBody>
                    {table.getRowModel().rows.map((row) => (
                        <TableRow key={row.id} className={rowLook} data-selected={selected.has(row.id)}>
                            {selection && (
                                <TableCell className={cn(cellBase, fixedCell, boxCell)}>
                                    <Checkbox
                                        aria-label={`Pilih ${nameOf(row.original)}`}
                                        checked={selected.has(row.id)}
                                        onCheckedChange={(on) => toggle([row.id], on === true)}
                                    />
                                </TableCell>
                            )}
                            {row.getAllCells().map((cell) => {
                                const meta = cell.column.columnDef.meta;
                                const { fixed, className, style } = place(cell.column.id);
                                return (
                                    <TableCell
                                        key={cell.id}
                                        data-column={cell.column.id}
                                        data-scrolls={fixed ? undefined : ""}
                                        style={style}
                                        className={cn(cellBase, cellLook(meta), fixed && fixedCell, className)}
                                    >
                                        <div className={cn(cellContent, meta?.align === "right" && "ml-auto")}>
                                            <table.FlexRender cell={cell} />
                                        </div>
                                    </TableCell>
                                );
                            })}
                            {detail && (
                                <TableCell
                                    className={cn(cellBase, fixedCell, detailCell, !rightEdge && edgeLine.right)}
                                >
                                    <DetailButton row={row.original} name={nameOf(row.original)} detail={detail} />
                                </TableCell>
                            )}
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
            <ScrollRail table={tableRef} tableId={tableId} center={center} />
        </div>
    );
}

function DetailButton<T>({ row, name, detail }: { row: T; name: string; detail: Detail<T> }) {
    const icon = <ChevronRight aria-hidden />;
    const button = { variant: "outline", size: "icon", "aria-label": `Buka detail ${name}` } as const;
    return (
        <Tooltip label="Buka detail" side="left">
            {detail.link ? (
                <Button asChild {...button}>
                    {detail.link(row, icon)}
                </Button>
            ) : (
                <Button {...button} onClick={() => detail.onOpen(row)}>
                    {icon}
                </Button>
            )}
        </Tooltip>
    );
}
