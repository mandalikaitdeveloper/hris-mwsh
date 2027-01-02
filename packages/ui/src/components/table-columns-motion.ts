import { type RefObject, useMemo } from "react";

const TIMING = { duration: 180, easing: "cubic-bezier(0.2, 0, 0, 1)" };
type Shift = { from: number; to: number };

const headsOf = (table: HTMLTableElement) => [...table.querySelectorAll<HTMLElement>("th[data-column]")];
const idOf = (cell: HTMLElement) => cell.dataset.column ?? "";
const still = () => window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;

/** The way that the content of a header is from its own place now. Only the content slides, so a drop target never moves. */
function shiftOf(head: HTMLElement) {
    const content = head.firstElementChild;
    if (!(content instanceof HTMLElement)) return 0;
    return (
        content.getBoundingClientRect().left - head.getBoundingClientRect().left - head.clientLeft - content.offsetLeft
    );
}

/** The shift of each column when `from` takes the place of `to`. */
function preview(heads: HTMLElement[], from: string, to: string) {
    const start = heads.findIndex((head) => idOf(head) === from);
    const end = heads.findIndex((head) => idOf(head) === to);
    const [source, target] = [heads[start], heads[end]];
    const shifts = new Map<string, number>();
    if (!source || !target) return shifts;
    const [a, b] = [source.getBoundingClientRect(), target.getBoundingClientRect()];
    const right = start < end;
    for (const head of heads.slice(Math.min(start, end), Math.max(start, end) + 1))
        shifts.set(idOf(head), right ? -a.width : a.width);
    return shifts.set(from, right ? b.right - a.right : b.left - a.left);
}

function makeSlide(ref: RefObject<HTMLTableElement | null>) {
    let running: Animation[] = [];
    let shown: string | undefined;
    const slide = (table: HTMLTableElement, shifts: Map<string, Shift>, hold: boolean) => {
        for (const animation of running) animation.cancel();
        running = [];
        for (const cell of table.querySelectorAll<HTMLElement>("[data-column]")) {
            const shift = shifts.get(idOf(cell));
            const target = cell.tagName === "TH" ? cell.firstElementChild : cell;
            if (!shift || (!shift.from && !shift.to)) continue;
            const frames = [shift.from, shift.to].map((x) => ({ transform: `translateX(${x}px)` }));
            const animation = target?.animate?.(frames, { ...TIMING, fill: hold ? "forwards" : "none" });
            if (animation) running.push(animation);
        }
    };
    return {
        /** `to` is undefined when the drag ends, or stands where nothing makes room. */
        show(from: string, to: string | undefined) {
            const table = ref.current;
            if (!table || shown === to || still()) return;
            shown = to;
            const heads = headsOf(table);
            const next = to === undefined ? new Map<string, number>() : preview(heads, from, to);
            const shifts = heads.map((head) => {
                return [idOf(head), { from: shiftOf(head), to: next.get(idOf(head)) ?? 0 }] as const;
            });
            slide(table, new Map(shifts), true);
        },
        /** Runs `save`. Each column then slides from where it was on the screen. */
        change(save: () => void) {
            const table = ref.current;
            shown = undefined;
            if (!table || still()) return save();
            const leftOf = (head: HTMLElement) => head.getBoundingClientRect().left;
            const before = new Map(headsOf(table).map((head) => [idOf(head), leftOf(head) + shiftOf(head)]));
            save();
            // The browser calls this before it paints the new order.
            requestAnimationFrame(() => {
                const room = table.parentElement?.clientWidth ?? 0;
                const shifts = headsOf(table).map((head) => {
                    const way = (before.get(idOf(head)) ?? leftOf(head)) - leftOf(head);
                    // A column can come from far outside the box. Its visible way ends at the edge.
                    return [idOf(head), { from: Math.max(-room, Math.min(room, way)), to: 0 }] as const;
                });
                slide(table, new Map(shifts), false);
            });
        },
    };
}

export type ColumnSlide = ReturnType<typeof makeSlide>;

/** The columns slide to their places: while a header is over another one (`show`), and after a change (`change`). */
export const useColumnSlide = (ref: RefObject<HTMLTableElement | null>) => useMemo(() => makeSlide(ref), [ref]);
