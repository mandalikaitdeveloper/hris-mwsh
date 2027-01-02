import {
    ArrowDown,
    ArrowLeft,
    ArrowLeftToLine,
    ArrowRight,
    ArrowRightToLine,
    ArrowUp,
    Check,
    ChevronsUpDown,
    GripVertical,
    Pin,
    PinOff,
} from "lucide-react";
import { type ComponentProps, type ReactNode, useId, useRef, useState } from "react";
import { cn, focusRing } from "../cn";
import { Button } from "./button";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";
import { TableHead } from "./table";
import type { Side } from "./table-columns";
import type { ColumnSlide } from "./table-columns-motion";
import { Tooltip } from "./tooltip";

/** Puts a column at a side, or among the free ones. With `over` it takes the place of that column. */
export type MoveColumn = (id: string, side: Side | undefined, over?: string) => void;

const dropLine =
    "data-drop:before:absolute data-drop:before:inset-y-0 data-drop:before:w-1 data-drop:before:bg-primary data-[drop=left]:before:left-0 data-[drop=right]:before:right-0";

/** The cell and the side of the drop line. Behind a fixed column, the line stands at the edge of that column. */
function lineAt(head: HTMLElement, side: Side | undefined, after: boolean): [HTMLElement, Side] {
    const edge = !side && head.parentElement?.querySelector<HTMLElement>(`[data-edge=${after ? "right" : "left"}]`);
    if (edge) {
        const [own, fixed] = [head.getBoundingClientRect(), edge.getBoundingClientRect()];
        if (after ? own.right > fixed.left : own.left < fixed.right) return [edge, after ? "left" : "right"];
    }
    return [head, after ? "right" : "left"];
}

/** The drag of a header. `order` holds the columns that can move, from left to right. */
export function useColumnDrag(order: string[], move: MoveColumn, slide: ColumnSlide) {
    const source = useRef<{ id: string; side: Side | undefined }>(undefined);
    const line = useRef<HTMLElement>(undefined);
    const clear = () => {
        delete line.current?.dataset.drop;
        line.current = undefined;
    };
    /** The props of one header. A column that cannot move still takes a drop: it pins to its side. */
    return (id: string, side: Side | undefined): ComponentProps<"th"> => {
        const movable = order.includes(id);
        return {
            draggable: movable,
            onDragStart: (event) => {
                if (!movable) return;
                source.current = { id, side };
                event.dataTransfer.setData("text/plain", id); // Firefox starts no drag without data
            },
            onDragOver: (event) => {
                const from = source.current;
                if (!from) return;
                event.preventDefault();
                clear();
                slide.show(from.id, movable && from.id !== id && from.side === side ? id : undefined);
                if (from.id === id) return;
                const after = movable ? order.indexOf(from.id) < order.indexOf(id) : side === "left";
                const [cell, edge] = lineAt(event.currentTarget, side, after);
                line.current = cell;
                cell.dataset.drop = edge;
            },
            onDragLeave: (event) => {
                const inside = event.relatedTarget instanceof Node && event.currentTarget.contains(event.relatedTarget);
                if (!inside) clear();
            },
            onDrop: (event) => {
                clear();
                const from = source.current;
                if (!from) return;
                event.preventDefault();
                if (from.id !== id) move(from.id, side, movable ? id : undefined);
            },
            onDragEnd: () => {
                clear();
                if (source.current) slide.show(source.current.id, undefined);
                source.current = undefined;
            },
        };
    };
}

type HeadProps = ComponentProps<"th"> & {
    /** The sort of the list and the way to change it, for a column that the API sorts. */
    sorting?: { id: string; sort: string; onSort: (sort: string) => void };
    /** The menu of a column that can move. */
    menu?: ReactNode;
};

/** One header: a grip, the name with its sort, and the pin. */
export function HeadCell({ sorting, menu, className, children, ...props }: HeadProps) {
    const name = useId();
    return (
        <TableHead
            aria-labelledby={name}
            aria-sort={sorting && orderOf(sorting.sort, sorting.id)}
            className={cn("py-2 whitespace-nowrap", dropLine, menu && "cursor-grab active:cursor-grabbing", className)}
            {...props}
        >
            <div className={cn("flex items-center gap-1", menu && "-mx-2")}>
                {menu && <GripVertical aria-hidden className="size-3.5 shrink-0 opacity-70" />}
                <span id={name} className="min-w-0 flex-1">
                    {sorting ? <SortButton {...sorting}>{children}</SortButton> : children}
                </span>
                {menu}
            </div>
        </TableHead>
    );
}

function orderOf(sort: string, id: string) {
    if (sort === id) return "ascending";
    return sort === `-${id}` ? "descending" : "none";
}

function SortButton({ id, sort, onSort, children }: NonNullable<HeadProps["sorting"]> & { children: ReactNode }) {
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

const PINS = [
    { side: "left", label: "Pin Kiri", icon: ArrowLeftToLine },
    { side: "right", label: "Pin Kanan", icon: ArrowRightToLine },
    { side: undefined, label: "Lepas Pin", icon: PinOff },
] as const;

type MenuProps = {
    id: string;
    name: string;
    side: Side | undefined;
    /** The columns beside it at the same side. */
    before: string | undefined;
    after: string | undefined;
    move: MoveColumn;
};

/** The pin of one column, and its move without a drag (DS-A02). */
export function PinMenu({ id, name, side, before, after, move }: MenuProps) {
    const [open, setOpen] = useState(false);
    const steps = [
        { label: "Geser Kiri", icon: ArrowLeft, over: before },
        { label: "Geser Kanan", icon: ArrowRight, over: after },
    ];
    const item = "w-full justify-start aria-disabled:cursor-default aria-disabled:opacity-50";
    const act = (to: Side | undefined, over?: string) => {
        setOpen(false);
        move(id, to, over);
    };
    return (
        <Popover open={open} onOpenChange={setOpen}>
            <Tooltip label={PINS.find((pin) => side && pin.side === side)?.label ?? "Atur pin"}>
                <PopoverTrigger asChild>
                    <Button
                        variant="ghost"
                        size="icon"
                        aria-label={`Atur pin: ${name}`}
                        className={cn(
                            "size-6 hover:bg-primary/10 hover:text-primary",
                            side && "bg-primary/10 text-primary",
                        )}
                    >
                        <Pin aria-hidden className={cn("size-3.5!", side === "right" && "-rotate-90")} />
                    </Button>
                </PopoverTrigger>
            </Tooltip>
            <PopoverContent aria-label={`Pin kolom ${name}`} className="w-44 p-1">
                {PINS.map(({ side: to, label, icon: Icon }) => (
                    <Button
                        key={label}
                        variant="ghost"
                        size="sm"
                        aria-pressed={side === to}
                        className={item}
                        onClick={() => act(to)}
                    >
                        <Icon aria-hidden />
                        {label}
                        {side === to && <Check aria-hidden className="ml-auto text-primary" />}
                    </Button>
                ))}
                {steps.map(({ label, icon: Icon, over }) => (
                    <Button
                        key={label}
                        variant="ghost"
                        size="sm"
                        aria-disabled={!over}
                        className={item}
                        onClick={() => over && act(side, over)}
                    >
                        <Icon aria-hidden />
                        {label}
                    </Button>
                ))}
            </PopoverContent>
        </Popover>
    );
}
