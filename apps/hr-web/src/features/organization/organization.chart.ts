/** What the chart computes from a loaded structure. The browser adds up nothing else (FA12: display only). */
import { type DivisionNode, roleName } from "./organization.tree";

export const ZOOM = { min: 50, max: 150, step: 10, full: 100 } as const;

/** The own Jabatan of a Division, not the ones of the Divisions below. */
export const totalsOf = ({ roles }: DivisionNode) => ({
    roles: roles.length,
    people: roles.reduce((sum, { people_count }) => sum + people_count, 0),
});

/** The totals of every Division of the whole structure. A search hides rows, and it changes no total. */
export function totalsById(nodes: DivisionNode[], found = new Map<string, ReturnType<typeof totalsOf>>()) {
    for (const node of nodes) {
        found.set(node.division.id, totalsOf(node));
        totalsById(node.children, found);
    }
    return found;
}

/** The hits that the box of a Division shows itself: its name and its own Jabatan. */
export const hitsIn = ({ division, roles }: DivisionNode, hits: ReadonlySet<string>) =>
    [division, ...roles].filter(({ id }) => hits.has(id)).length;

/** Every Division below this one, at every depth. A folded box hides all of them. */
export const descendantsOf = ({ children }: DivisionNode): number =>
    children.reduce((sum, child) => sum + 1 + descendantsOf(child), 0);

export const foldableIds = (nodes: DivisionNode[]): string[] =>
    nodes.flatMap(({ division, children }) => (children.length > 0 ? [division.id, ...foldableIds(children)] : []));

/** The boxes that the person folded or opened. A box without a choice keeps its start state. */
export type Folds = Readonly<Record<string, boolean>>;
export const isFolded = (folds: Folds, id: string, start: boolean) => folds[id] ?? start;

export function matchesName(name: string, text: string): boolean {
    const wanted = text.trim().toLowerCase();
    return wanted !== "" && name.toLowerCase().includes(wanted);
}

/** The ids of the Divisions and the Jabatan that a search marks. */
export function hitsOf(nodes: DivisionNode[], text: string): Set<string> {
    const hits = new Set<string>();
    const visit = ({ division, roles, children }: DivisionNode) => {
        if (matchesName(division.name, text)) hits.add(division.id);
        for (const { id, position_name } of roles)
            if (matchesName(roleName(division.name, position_name), text)) hits.add(id);
        children.forEach(visit);
    };
    nodes.forEach(visit);
    return hits;
}

/** The next step of the zoom. A value between two steps, after "Pas Layar", goes to the nearer one in that direction. */
export function stepZoom(zoom: number, direction: -1 | 1): number {
    const { min, max, step } = ZOOM;
    const next = direction === 1 ? Math.floor(zoom / step) + 1 : Math.ceil(zoom / step) - 1;
    return Math.min(max, Math.max(min, next * step));
}

/** The names from the top of the tree to a Division. */
export function pathOf(divisions: { id: string; parent_id: string | null; name: string }[], id: string): string[] {
    const byId = new Map(divisions.map((division) => [division.id, division]));
    const names: string[] = [];
    for (let at = byId.get(id); at; at = at.parent_id === null ? undefined : byId.get(at.parent_id))
        names.unshift(at.name);
    return names;
}

type Size = { width: number; height: number };

/** The zoom at which the whole chart shows. It never enlarges. `content` is the size at 100%. */
export function fitZoom(view: Size, content: Size): number {
    if (content.width <= 0 || content.height <= 0) return ZOOM.full;
    const fit = Math.floor(Math.min(view.width / content.width, view.height / content.height) * 100);
    return Math.min(ZOOM.full, Math.max(ZOOM.min, fit));
}
