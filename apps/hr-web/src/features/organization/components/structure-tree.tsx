import { Button } from "@hris/ui/button";
import { TreeItem, TreeList } from "@hris/ui/tree-list";
import { useState } from "react";
import { count, ORGANIZATION_TEXT } from "../organization.labels";
import { type DivisionNode, roleName } from "../organization.tree";
import { chartLabel, type Opening } from "./division-box";

type Props = Opening & { label?: string; nodes: DivisionNode[]; hits: ReadonlySet<string> };

/** Above this number of rows a Division starts closed, so a large Company opens fast. */
const OPEN_ROWS = 200;
const rowsOf = (nodes: DivisionNode[]): number =>
    nodes.reduce((sum, { roles, children }) => sum + 1 + roles.length + rowsOf(children), 0);

/** The indented list below `md`, in place of the chart (DS-F08). Its names open the same panels. */
export function StructureTree({ label = ORGANIZATION_TEXT.title, nodes, hits, onDivision, onRole }: Props) {
    const [toggled, setToggled] = useState<Record<string, boolean>>({});
    const [startsOpen] = useState(() => rowsOf(nodes) <= OPEN_ROWS);
    // A search leaves a few rows, and each of them must show.
    const open = startsOpen || rowsOf(nodes) <= OPEN_ROWS;

    const divisionRow = ({ division, roles, children }: DivisionNode) => (
        <TreeItem
            key={division.id}
            name={division.name}
            toggleTexts={ORGANIZATION_TEXT.toggle}
            expanded={toggled[division.id] ?? open}
            onExpandedChange={(expanded) => setToggled((before) => ({ ...before, [division.id]: expanded }))}
            row={
                <>
                    <Button
                        variant="ghost"
                        size="sm"
                        className="font-bold"
                        aria-label={chartLabel(`Divisi ${division.name}`, hits.has(division.id))}
                        onClick={() => onDivision(division.id)}
                    >
                        {division.name}
                    </Button>
                    <span className="text-help text-muted-foreground">{count.roles(roles.length)}</span>
                </>
            }
        >
            {[
                ...roles.map((role) => (
                    <TreeItem
                        key={role.id}
                        name={roleName(division.name, role.position_name)}
                        toggleTexts={ORGANIZATION_TEXT.toggle}
                        row={
                            <>
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    aria-label={chartLabel(
                                        `${roleName(division.name, role.position_name)}, ${count.people(role.people_count)}`,
                                        hits.has(role.id),
                                    )}
                                    onClick={() => onRole(role.id)}
                                >
                                    {role.position_name}
                                </Button>
                                <span className="text-help text-muted-foreground">
                                    {count.people(role.people_count)}
                                </span>
                            </>
                        }
                    />
                )),
                ...children.map(divisionRow),
            ]}
        </TreeItem>
    );
    return <TreeList label={label}>{nodes.map(divisionRow)}</TreeList>;
}
