/** The tree of a structure. The answer is complete, so a search needs no request (ui.md → Structure). */
import type { CompanyRole, Division, Structure } from "./organization.server";

export type DivisionNode = { division: Division; roles: CompanyRole[]; children: DivisionNode[] };

/** The name of a Jabatan (BR4). */
export const roleName = (divisionName: string, positionName: string) => `${divisionName} · ${positionName}`;

export function buildTree({ divisions, roles }: Pick<Structure, "divisions" | "roles">): DivisionNode[] {
    const nodes = new Map<string, DivisionNode>(
        divisions.map((division) => [division.id, { division, roles: [], children: [] }]),
    );
    for (const role of roles) nodes.get(role.division_id)?.roles.push(role);
    const top: DivisionNode[] = [];
    for (const node of nodes.values()) {
        const { parent_id } = node.division;
        if (parent_id === null) top.push(node);
        else nodes.get(parent_id)?.children.push(node);
    }
    return top;
}

/** A match keeps the Divisions above it. A matching Division keeps everything below it. */
export function filterTree(nodes: DivisionNode[], text: string): DivisionNode[] {
    const wanted = text.trim().toLowerCase();
    if (!wanted) return nodes;
    const matches = (name: string) => name.toLowerCase().includes(wanted);
    return nodes.flatMap((node) => {
        const { division } = node;
        if (matches(division.name)) return [node];
        const roles = node.roles.filter(({ position_name }) => matches(roleName(division.name, position_name)));
        const children = filterTree(node.children, text);
        return roles.length > 0 || children.length > 0 ? [{ division, roles, children }] : [];
    });
}
