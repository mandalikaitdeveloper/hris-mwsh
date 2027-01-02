import { type RefObject, useEffect, useState } from "react";
import { type Layout, sideOf } from "./table-columns";

/** The width that stays for the columns without a pin. */
const MIN_FREE = 200;

/** The header cells of the table, by their `data-column`. The fixed parts carry `data-fixed` with their side. */
function measure(table: HTMLTableElement) {
    const cells = [...table.querySelectorAll<HTMLElement>("th[data-column]")];
    const fixed = (side: string) => cells.filter((cell) => cell.dataset.fixed === side);
    const sum = (list: HTMLElement[]) => list.reduce((total, cell) => total + cell.offsetWidth, 0);
    const pinned = (list: string[]) => cells.filter((cell) => list.includes(cell.dataset.column ?? ""));
    return { room: table.parentElement?.clientWidth ?? 0, sum, fixed, pinned };
}

/** Enough room stays when the column `id` is pinned too. Without a table on the screen nothing is known, so it fits. */
export function fitsPin(table: HTMLTableElement | null, layout: Layout, id: string): boolean {
    if (!table) return true;
    const { room, sum, fixed, pinned } = measure(table);
    if (room === 0) return true; // the table is not laid out yet
    const taken = sum(fixed("left")) + sum(fixed("right")) + sum(pinned([...layout.left, ...layout.right, id]));
    return room - taken >= MIN_FREE;
}

/** The distance of each pinned column from its side. None on a narrow window: only the fixed parts stay then. */
export function usePinOffsets(ref: RefObject<HTMLTableElement | null>, layout: Layout, shown: string[]) {
    const [offsets, setOffsets] = useState<Record<string, number>>({});
    const columns = shown.join(" ");
    useEffect(() => {
        const table = ref.current;
        if (!table) return;
        const update = () => {
            const next = offsetsOf(table, layout);
            setOffsets((old) => (JSON.stringify(old) === JSON.stringify(next) ? old : next));
        };
        update();
        // The widths follow the window, the font, and the rows.
        const observer = new ResizeObserver(update);
        observer.observe(table);
        for (const cell of table.querySelectorAll("th")) observer.observe(cell);
        return () => observer.disconnect();
    }, [ref, layout, columns]);
    return offsets;
}

function offsetsOf(table: HTMLTableElement, layout: Layout): Record<string, number> {
    const { room, sum, fixed, pinned } = measure(table);
    const left = pinned(layout.left);
    const right = pinned(layout.right).reverse();
    if (room - sum([...fixed("left"), ...fixed("right"), ...left, ...right]) < MIN_FREE) return {};
    const offsets: Record<string, number> = {};
    for (const [side, cells] of [
        ["left", left],
        ["right", right],
    ] as const) {
        let taken = sum(fixed(side));
        for (const cell of cells) {
            const id = cell.dataset.column ?? "";
            if (sideOf(layout, id) === side) offsets[id] = taken;
            taken += cell.offsetWidth;
        }
    }
    return offsets;
}
