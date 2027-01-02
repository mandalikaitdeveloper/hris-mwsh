import { useCallback, useMemo, useSyncExternalStore } from "react";

/** How a person arranged the columns of one table. It holds ids of columns only (FS14). */
export type Layout = { order: string[]; hidden: string[]; left: string[]; right: string[] };
export type Side = "left" | "right";

export const emptyLayout: Layout = { order: [], hidden: [], left: [], right: [] };

/** Reads a saved choice. An unknown id is ignored, and a new column comes last. */
export function parseLayout(raw: string | null, ids: string[]): Layout {
    const saved = read(raw);
    const known = (key: keyof Layout) => {
        const list = saved[key];
        return Array.isArray(list) ? [...new Set(list)].filter((id): id is string => ids.includes(id as string)) : [];
    };
    const order = known("order");
    const left = known("left");
    return {
        order: [...order, ...ids.filter((id) => !order.includes(id))],
        hidden: known("hidden"),
        left,
        right: known("right").filter((id) => !left.includes(id)),
    };
}

function read(raw: string | null): Record<string, unknown> {
    try {
        const value: unknown = JSON.parse(raw ?? "{}");
        return typeof value === "object" && value !== null ? (value as Record<string, unknown>) : {};
    } catch {
        return {};
    }
}

export const sideOf = (layout: Layout, id: string): Side | undefined => {
    if (layout.left.includes(id)) return "left";
    return layout.right.includes(id) ? "right" : undefined;
};

/** The ids from left to right: the left pins, the free ones, the right pins. */
export function arrange(ids: string[], layout: Layout, visibleOnly = false): string[] {
    const ordered = layout.order.filter((id) => ids.includes(id));
    const at = (side?: Side) => ordered.filter((id) => sideOf(layout, id) === side);
    return [...at("left"), ...at(), ...at("right")].filter((id) => !visibleOnly || !layout.hidden.includes(id));
}

/** The list after `id` took the place of `over`. */
export function movedTo(list: string[], id: string, over: string): string[] {
    const from = list.indexOf(id);
    const to = list.indexOf(over);
    if (from < 0 || to < 0) return list;
    const next = [...list];
    next.splice(to, 0, ...next.splice(from, 1));
    return next;
}

/** The layout after `id` went to `side`. With `over` it takes the place of that column. */
export function placedAt(layout: Layout, ids: string[], id: string, side: Side | undefined, over?: string): Layout {
    const next = {
        ...layout,
        left: layout.left.filter((other) => other !== id),
        right: layout.right.filter((other) => other !== id),
    };
    if (side) next[side] = [...next[side], id];
    if (over) next.order = movedTo(arrange(ids, layout), id, over);
    return next;
}

const listeners = new Set<() => void>();
function subscribe(listener: () => void) {
    listeners.add(listener);
    window.addEventListener("storage", listener); // another tab
    return () => {
        listeners.delete(listener);
        window.removeEventListener("storage", listener);
    };
}

/** The saved choice of the table `name`. The first render in the browser equals the one of the server: no choice. */
export function useLayout(name: string, ids: string[]) {
    const key = `hris-table:${name}`;
    const raw = useSyncExternalStore(
        subscribe,
        () => localStorage.getItem(key),
        () => null,
    );
    const save = useCallback(
        (layout: Layout | undefined) => {
            if (layout) localStorage.setItem(key, JSON.stringify(layout));
            else localStorage.removeItem(key);
            for (const listener of listeners) listener();
        },
        [key],
    );
    return { layout: useMemo(() => parseLayout(raw, ids), [raw, ids]), save };
}
