import { type RowData, useTable } from "@tanstack/react-table";
import { ArrowDown, ArrowUp, ChevronRight, ChevronsUpDown } from "lucide-react";
import type { ComponentType, ReactElement, ReactNode, RefObject } from "react";
import { cn, focusRing } from "../cn";
import { Button } from "./button";
import { Checkbox } from "./checkbox";
import { columnId, type ColumnMeta, type Columns, features } from "./data-table-columns";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "./table";
import { type Layout, sideOf } from "./table-columns";
import { usePinOffsets } from "./table-columns-pins";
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
    detail: Detail<T>;
    selection?: Selection;
};

type GridProps<T extends RowData> = ListGridProps<T> & { tableRef: RefObject<HTMLTableElement | null>; layout: Layout };

// Separate borders: a collapsed border does not move with a fixed cell. Each background is opaque, so nothing shows
// through a fixed cell.
const cellBorder = "border-b [tbody>tr:last-child>&]:border-b-0";
const fixedCell = "sticky z-10 bg-card group-hover/row:bg-background group-data-[selected=true]/row:bg-muted";
const fixedHead = "z-30";
const rowLook = "group/row border-0 [tbody>&]:hover:bg-background data-[selected=true]:bg-muted";
const boxCell = "left-0 w-12 min-w-12 px-3";
const detailCell = "right-0 w-20 border-l text-center";

export function ListGrid<T extends RowData>(props: GridProps<T>) {
    const { label, columns, rows, getRowId, nameOf, sort, onSort, detail, selection, layout, tableRef } = props;
    const table = useTable({ features, columns, data: rows, getRowId });
    const selected = new Set(selection?.ids);
    const offsets = usePinOffsets(tableRef, layout, columns.map(columnId));
    const place = (id: string, meta?: ColumnMeta) => {
        // A width of its own, so a name breaks between its words.
        if (meta?.identifier) return { className: cn("min-w-40", selection ? "left-12" : "left-0") };
        const offset = offsets[id];
        return offset === undefined ? undefined : { style: { [sideOf(layout, id) ?? "left"]: offset } };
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
        <Table ref={tableRef} label={label} className="border-separate border-spacing-0">
            <TableHeader>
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
                            const meta = header.column.columnDef.meta;
                            const fixed = place(header.column.id, meta);
                            return (
                                <TableHead
                                    key={header.id}
                                    data-column={header.column.id}
                                    data-fixed={meta?.identifier && "left"}
                                    style={fixed?.style}
                                    aria-sort={meta?.sortable ? orderOf(sort, header.column.id) : undefined}
                                    className={cn(
                                        "z-20 whitespace-nowrap",
                                        look(meta),
                                        fixed && [fixedHead, fixed.className],
                                    )}
                                >
                                    {meta?.sortable ? (
                                        <SortButton id={header.column.id} sort={sort} onSort={onSort}>
                                            <table.FlexRender header={header} />
                                        </SortButton>
                                    ) : (
                                        <table.FlexRender header={header} />
                                    )}
                                </TableHead>
                            );
                        })}
                        <TableHead data-column="" data-fixed="right" className={cn(fixedHead, detailCell)}>
                            Detail
                        </TableHead>
                    </TableRow>
                ))}
            </TableHeader>
            <TableBody>
                {table.getRowModel().rows.map((row) => (
                    <TableRow key={row.id} className={rowLook} data-selected={selected.has(row.id)}>
                        {selection && (
                            <TableCell className={cn(cellBorder, fixedCell, boxCell)}>
                                <Checkbox
                                    aria-label={`Pilih ${nameOf(row.original)}`}
                                    checked={selected.has(row.id)}
                                    onCheckedChange={(on) => toggle([row.id], on === true)}
                                />
                            </TableCell>
                        )}
                        {row.getAllCells().map((cell) => {
                            const meta = cell.column.columnDef.meta;
                            const fixed = place(cell.column.id, meta);
                            return (
                                <TableCell
                                    key={cell.id}
                                    style={fixed?.style}
                                    className={cn(cellBorder, cellLook(meta), fixed && [fixedCell, fixed.className])}
                                >
                                    <table.FlexRender cell={cell} />
                                </TableCell>
                            );
                        })}
                        <TableCell className={cn(cellBorder, fixedCell, detailCell)}>
                            <DetailButton row={row.original} name={nameOf(row.original)} detail={detail} />
                        </TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}

function orderOf(sort: string, id: string) {
    if (sort === id) return "ascending";
    return sort === `-${id}` ? "descending" : "none";
}

type SortProps = { id: string; sort: string; onSort: (sort: string) => void; children: ReactNode };

function SortButton({ id, sort, onSort, children }: SortProps) {
    const order = orderOf(sort, id);
    const Icon = { ascending: ArrowUp, descending: ArrowDown, none: ChevronsUpDown }[order];
    return (
        <button
            type="button"
            onClick={() => onSort(order === "ascending" ? `-${id}` : id)}
            className={cn(
                "-mx-1 inline-flex min-h-6 cursor-pointer items-center gap-1.5 rounded-md border border-transparent px-1 uppercase hover:text-foreground",
                order !== "none" && "text-foreground",
                focusRing,
            )}
        >
            {children}
            <Icon aria-hidden className="size-3.5 shrink-0" />
        </button>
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
