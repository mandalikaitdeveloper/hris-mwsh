import { UI_TEXT } from "@hris/web-core/messages";
import { ArrowDown, ArrowUp, PanelLeft, PanelRight, PinOff, RotateCcw } from "lucide-react";
import { type ReactElement, useState } from "react";
import { cn } from "../cn";
import { Button } from "./button";
import { Checkbox } from "./checkbox";
import { Sortable, useSortableItem } from "./sortable";
import { arrange, type Layout, movedTo, type Side, sideOf } from "./table-columns";
import { Tooltip } from "./tooltip";

type Column = { id: string; name: string };
export type PanelProps = {
    /** The columns that nobody hides or moves. */
    fixed: Column[];
    columns: Column[];
    layout: Layout;
    /** Undefined forgets the choice. */
    onChange: (layout: Layout | undefined) => void;
    /** Enough room stays for the other columns when this one is pinned too. */
    fits: (id: string) => boolean;
};

const without = (list: string[], id: string) => list.filter((other) => other !== id);

/** Order, visibility, and pins of the columns (BR3). Every change applies at once. */
export function ColumnPanel({ fixed, columns, layout, onChange, fits }: PanelProps) {
    const [refused, setRefused] = useState(false);
    const ids = columns.map(({ id }) => id);
    const shown = arrange(ids, layout);
    const nameOf = (id: string) => columns.find((column) => column.id === id)?.name ?? id;
    const change = (next: Partial<Layout>) => {
        setRefused(false);
        onChange({ ...layout, ...next });
    };
    const move = (id: string, over: string) => change({ order: movedTo(shown, id, over) });
    const pin = (id: string, side: Side) => {
        const off = sideOf(layout, id) === side;
        // A change of the side needs no more room.
        if (!off && !sideOf(layout, id) && !fits(id)) return setRefused(true);
        const next = { left: without(layout.left, id), right: without(layout.right, id) };
        if (!off) next[side] = [...next[side], id];
        change(next);
    };
    return (
        <div className="flex flex-col gap-2">
            <p className="text-label font-bold text-muted-foreground">Urutan &amp; Visibilitas</p>
            <p role="alert" className={cn("text-help text-destructive", !refused && "hidden")}>
                {refused && UI_TEXT.pinRefused}
            </p>
            <Sortable items={shown.map((id) => ({ id, name: nameOf(id) }))} onMove={move}>
                <ul aria-label="Kolom" className="flex flex-col">
                    {fixed.map(({ id, name }) => (
                        <li key={id} className="flex min-h-9 items-center gap-2 pl-8 text-body">
                            <Checkbox checked disabled aria-label={name} />
                            <span className="min-w-0 wrap-anywhere text-muted-foreground">{name}</span>
                        </li>
                    ))}
                    {shown.map((id, index) => {
                        const side = sideOf(layout, id);
                        // "Naik" and "Turun" stay among the columns of the same side.
                        const beside = (step: -1 | 1) => {
                            const other = shown[index + step];
                            return other !== undefined && sideOf(layout, other) === side ? other : undefined;
                        };
                        return (
                            <ColumnRow
                                key={id}
                                id={id}
                                name={nameOf(id)}
                                side={side}
                                visible={!layout.hidden.includes(id)}
                                onVisible={(on) =>
                                    change({ hidden: on ? without(layout.hidden, id) : [...layout.hidden, id] })
                                }
                                before={beside(-1)}
                                after={beside(1)}
                                onMove={(over) => move(id, over)}
                                onPin={(to) => pin(id, to)}
                            />
                        );
                    })}
                </ul>
            </Sortable>
            <Button
                variant="ghost"
                size="sm"
                onClick={() => {
                    setRefused(false);
                    onChange(undefined);
                }}
            >
                <RotateCcw aria-hidden />
                Reset ke Default
            </Button>
        </div>
    );
}

type RowProps = Column & {
    side: Side | undefined;
    visible: boolean;
    onVisible: (on: boolean) => void;
    before: string | undefined;
    after: string | undefined;
    onMove: (over: string) => void;
    onPin: (side: Side) => void;
};

function ColumnRow({ id, name, side, visible, onVisible, before, after, onMove, onPin }: RowProps) {
    const { row, handle, isDragging } = useSortableItem({ id, name });
    return (
        <li {...row} className={cn("flex min-h-9 items-center gap-1 rounded-md text-body", isDragging && "bg-muted")}>
            {handle}
            <label className="flex min-w-0 flex-1 items-center gap-2 self-stretch">
                <Checkbox checked={visible} onCheckedChange={(on) => onVisible(on === true)} aria-label={name} />
                <span className="min-w-0 wrap-anywhere">{name}</span>
            </label>
            <Tool label="Naik" name={name} off={!before} onClick={() => before && onMove(before)}>
                <ArrowUp aria-hidden />
            </Tool>
            <Tool label="Turun" name={name} off={!after} onClick={() => after && onMove(after)}>
                <ArrowDown aria-hidden />
            </Tool>
            {(["left", "right"] as const).map((to) => {
                const on = side === to;
                const Icon = to === "left" ? PanelLeft : PanelRight;
                const label = to === "left" ? "Pin Kiri" : "Pin Kanan";
                return (
                    <Tool
                        key={to}
                        label={on ? "Lepas Pin" : label}
                        name={name}
                        on={on}
                        off={!visible}
                        onClick={() => onPin(to)}
                    >
                        {on ? <PinOff aria-hidden /> : <Icon aria-hidden />}
                    </Tool>
                );
            })}
        </li>
    );
}

type ToolProps = {
    label: string;
    name: string;
    on?: boolean;
    off: boolean;
    onClick: () => void;
    children: ReactElement;
};

/** `aria-disabled` and not `disabled`, so the focus stays at the end of the list (DS-A07). */
function Tool({ label, name, on = false, off, onClick, children }: ToolProps) {
    return (
        <Tooltip label={label}>
            <Button
                variant={on ? "secondary" : "ghost"}
                size="icon"
                aria-label={`${label}: ${name}`}
                aria-disabled={off}
                className="aria-disabled:cursor-default aria-disabled:opacity-40 aria-disabled:hover:bg-transparent"
                onClick={() => !off && onClick()}
            >
                {children}
            </Button>
        </Tooltip>
    );
}
