import { RotateCcw } from "lucide-react";
import { cn } from "../cn";
import { Button } from "./button";
import { Checkbox } from "./checkbox";
import type { MoveColumn } from "./data-table-head";
import { Sortable, useSortableItem } from "./sortable";
import { arrange, type Layout, sideOf } from "./table-columns";

type Column = { id: string; name: string };
export type PanelProps = {
    /** The columns that nobody hides or moves. */
    fixed: Column[];
    columns: Column[];
    layout: Layout;
    /** Undefined forgets the choice. */
    onChange: (layout: Layout | undefined) => void;
    move: MoveColumn;
};

/** Order and visibility of the columns (BR3). Every change applies at once. The header of a column holds its pin. */
export function ColumnPanel({ fixed, columns, layout, onChange, move }: PanelProps) {
    const shown = arrange(
        columns.map(({ id }) => id),
        layout,
    );
    const nameOf = (id: string) => columns.find((column) => column.id === id)?.name ?? id;
    const setVisible = (id: string, on: boolean) => {
        const others = layout.hidden.filter((other) => other !== id);
        onChange({ ...layout, hidden: on ? others : [...others, id] });
    };
    return (
        <div className="flex flex-col gap-1">
            <p className="border-b border-border px-2 pb-2 text-label font-bold text-muted-foreground">
                Urutan &amp; Visibilitas
            </p>
            <Sortable
                items={shown.map((id) => ({ id, name: nameOf(id) }))}
                onMove={(id, over) => move(id, sideOf(layout, over), over)}
            >
                <ul aria-label="Kolom" className="flex flex-col">
                    {fixed.map(({ id, name }) => (
                        <li key={id} className="flex min-h-9 items-center gap-2 pl-8 text-xs font-semibold">
                            <Checkbox checked disabled aria-label={name} />
                            <span className="min-w-0 wrap-anywhere text-muted-foreground">{name}</span>
                        </li>
                    ))}
                    {shown.map((id) => (
                        <ColumnRow
                            key={id}
                            id={id}
                            name={nameOf(id)}
                            visible={!layout.hidden.includes(id)}
                            onVisible={(on) => setVisible(id, on)}
                        />
                    ))}
                </ul>
            </Sortable>
            <div className="border-t border-border pt-1">
                <Button variant="ghost" size="sm" className="w-full text-primary" onClick={() => onChange(undefined)}>
                    <RotateCcw aria-hidden />
                    Reset ke Default
                </Button>
            </div>
        </div>
    );
}

type RowProps = Column & { visible: boolean; onVisible: (on: boolean) => void };

function ColumnRow({ id, name, visible, onVisible }: RowProps) {
    const { row, handle, isDragging } = useSortableItem({ id, name });
    return (
        <li
            {...row}
            className={cn(
                "flex min-h-9 items-center rounded-md text-xs font-semibold hover:bg-muted",
                isDragging && "bg-muted",
            )}
        >
            {handle}
            <label className="flex min-w-0 flex-1 items-center gap-2 self-stretch pr-2">
                <Checkbox checked={visible} onCheckedChange={(on) => onVisible(on === true)} aria-label={name} />
                <span className="min-w-0 wrap-anywhere">{name}</span>
            </label>
        </li>
    );
}
