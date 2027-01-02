import { type RefObject, useLayoutEffect, useState } from "react";
import type { Layout } from "./table-columns";

/** The width that stays for the columns without a pin. */
const MIN_FREE = 200;

export type Pins = {
    /** The distance of each fixed column from its side. A column without one scrolls. */
    offsets: Record<string, number>;
    /** The part that scrolls: the widths of the fixed parts beside it, its own width, the width outside the view, and the bar of the rows. */
    center: { left: number; right: number; width: number; overflow: number; bar: number };
};
const noPins: Pins = { offsets: {}, center: { left: 0, right: 0, width: 0, overflow: 0, bar: 0 } };

const sum = (cells: HTMLElement[]) => cells.reduce((total, cell) => total + cell.offsetWidth, 0);
const idOf = (cell: HTMLElement) => cell.dataset.column ?? "";

/**
 * The header cells carry `data-column`. `data-fixed` marks the parts that nobody moves: "left", "right", and "lead" for a
 * column before the identifier.
 */
function measure(table: HTMLTableElement) {
    const cells = [...table.querySelectorAll<HTMLElement>("th[data-column]")];
    const room = table.parentElement?.clientWidth ?? 0;
    return {
        room,
        bar: Math.max(0, (table.parentElement?.offsetWidth ?? 0) - room),
        overflow: Math.max(0, table.offsetWidth - room),
        /** The cells at one side: the fixed parts of these kinds, and the pins. */
        at: (kinds: string[], pins: string[]) =>
            cells.filter((cell) => kinds.includes(cell.dataset.fixed ?? "") || pins.includes(idOf(cell))),
    };
}

/** Enough room stays when the column `id` is pinned too. A table that does not scroll always has room. */
export function fitsPin(table: HTMLTableElement | null, layout: Layout, id: string): boolean {
    if (!table) return true;
    const { room, overflow, at } = measure(table);
    if (overflow === 0) return true;
    return room - sum(at(["left", "lead", "right"], [...layout.left, ...layout.right, id])) >= MIN_FREE;
}

/** A narrow window drops the pins first, and then the columns before the identifier. */
function pinsOf(table: HTMLTableElement, layout: Layout): Pins {
    const { room, bar, overflow, at } = measure(table);
    const steps = [
        { left: at(["left", "lead"], layout.left), right: at(["right"], layout.right) },
        { left: at(["left", "lead"], []), right: at(["right"], []) },
    ];
    const { left, right } = steps.find((step) => !overflow || room - sum(step.left) - sum(step.right) >= MIN_FREE) ?? {
        left: at(["left"], []),
        right: at(["right"], []),
    };
    const offsets: Record<string, number> = {};
    for (const cells of [left, [...right].reverse()]) {
        let taken = 0;
        for (const cell of cells) {
            if (idOf(cell)) offsets[idOf(cell)] = taken;
            taken += cell.offsetWidth;
        }
    }
    const center = { left: sum(left), right: sum(right) };
    return { offsets, center: { ...center, width: room - center.left - center.right, overflow, bar } };
}

/** Measures the fixed columns again when the window, the font, the rows, or the arrangement changes. */
export function usePins(ref: RefObject<HTMLTableElement | null>, layout: Layout, shown: string[]): Pins {
    const [pins, setPins] = useState(noPins);
    const columns = shown.join(" ");
    useLayoutEffect(() => {
        const table = ref.current;
        if (!table) return;
        const update = () => {
            const next = pinsOf(table, layout);
            setPins((old) => (JSON.stringify(old) === JSON.stringify(next) ? old : next));
        };
        update();
        const observer = new ResizeObserver(update);
        observer.observe(table);
        if (table.parentElement) observer.observe(table.parentElement);
        for (const cell of table.querySelectorAll("th")) observer.observe(cell);
        return () => observer.disconnect();
    }, [ref, layout, columns]);
    return pins;
}
