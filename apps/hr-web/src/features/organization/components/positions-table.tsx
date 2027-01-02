import { Button } from "@hris/ui/button";
import { columnHelper, DataTable, DataTableRow } from "@hris/ui/data-table";
import { Sortable, useSortableItem } from "@hris/ui/sortable";
import { ArrowDown, ArrowUp } from "lucide-react";
import { createContext, type MouseEvent, type ReactNode, use, useMemo } from "react";
import { POSITION_TEXT } from "../organization.labels";
import type { Position } from "../organization.server";
import { type RowAction, RowMenu } from "./row-menu";

type Props = {
    rows: Position[];
    mayOrder: boolean;
    mayRemove: boolean;
    saving: boolean;
    /** The row `id` was dropped on the place of `over`. */
    onDrop: (id: string, over: string) => void;
    onStep: (index: number, step: -1 | 1) => (event: MouseEvent<HTMLButtonElement>) => void;
    actionsOf: (position: Position) => RowAction[];
};

/** The cells read the state from here, so the columns stay the same: a new column would drop the focus of its buttons. */
const TableContext = createContext<Props | null>(null);
const HandleContext = createContext<ReactNode>(null);

function useTableState() {
    const state = use(TableContext);
    if (!state) throw new Error("a cell of the positions needs PositionsTable");
    return state;
}

const column = columnHelper<Position>();
const ranked = column.columns([
    column.display({
        id: "rank",
        header: "Urutan",
        meta: { align: "right", narrow: true },
        cell: ({ row }) => <Rank rank={row.index + 1} />,
    }),
    column.accessor("name", {
        header: "Posisi",
        cell: ({ getValue }) => <span className="text-sm font-bold wrap-anywhere">{getValue()}</span>,
    }),
]);
const withActions = [
    ...ranked,
    ...column.columns([
        column.display({
            id: "actions",
            header: "Aksi",
            meta: { narrow: true },
            cell: ({ row }) => <Actions position={row.original} index={row.index} />,
        }),
    ]),
];

/** The ranked list, in an order that a person can change by a drag or with "Naik" and "Turun". */
export function PositionsTable(props: Props) {
    const { rows, mayOrder, mayRemove, onDrop } = props;
    const items = useMemo(() => rows.map(({ id, name }) => ({ id, name })), [rows]);
    return (
        <TableContext value={props}>
            <Sortable items={items} onMove={onDrop}>
                <DataTable
                    form="plain"
                    label={POSITION_TEXT.title}
                    columns={mayOrder || mayRemove ? withActions : ranked}
                    rows={rows}
                    getRowId={(row) => row.id}
                    Row={PositionRow}
                />
            </Sortable>
        </TableContext>
    );
}

function PositionRow({ row: { id, name }, children }: { row: Position; children: ReactNode }) {
    const { mayOrder, saving } = useTableState();
    const { row, handle, isDragging } = useSortableItem({ id, name, disabled: !mayOrder || saving });
    return (
        <DataTableRow {...row} className={isDragging ? "bg-muted" : undefined}>
            <HandleContext value={handle}>{children}</HandleContext>
        </DataTableRow>
    );
}

function Rank({ rank }: { rank: number }) {
    return (
        <span className="flex items-center justify-end gap-2">
            {use(HandleContext)}
            {rank}
        </span>
    );
}

function Actions({ position, index }: { position: Position; index: number }) {
    const { rows, mayOrder, saving, onStep, actionsOf } = useTableState();
    return (
        <div className="flex items-center gap-1">
            {mayOrder && (
                <span className="flex gap-1">
                    <Button
                        variant="outline"
                        size="sm"
                        aria-label={`Naik: ${position.name}`}
                        disabled={index === 0 || saving}
                        onClick={onStep(index, -1)}
                    >
                        <ArrowUp aria-hidden />
                        Naik
                    </Button>
                    <Button
                        variant="outline"
                        size="sm"
                        aria-label={`Turun: ${position.name}`}
                        disabled={index === rows.length - 1 || saving}
                        onClick={onStep(index, 1)}
                    >
                        <ArrowDown aria-hidden />
                        Turun
                    </Button>
                </span>
            )}
            <RowMenu name={position.name} actions={actionsOf(position)} />
        </div>
    );
}
