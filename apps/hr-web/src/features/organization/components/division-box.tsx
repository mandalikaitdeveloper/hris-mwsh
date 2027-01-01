import { Button } from "@hris/ui/button";
import { cn } from "@hris/ui/cn";
import { ChevronDown, ChevronRight } from "lucide-react";
import { CHART_TEXT } from "../chart.labels";
import { descendantsOf, hitsIn, isFolded, totalsById } from "../organization.chart";
import { count } from "../organization.labels";
import { type DivisionNode, roleName } from "../organization.tree";
import type { ChartNode } from "./org-chart";
import type { ChartState } from "./use-chart-state";

export type Opening = { onDivision: (id: string) => void; onRole: (id: string) => void };
type View = Opening & { chart: ChartState; hits: ReadonlySet<string>; totals: ReturnType<typeof totalsById> };

/** The label of a button of the chart. A hit says so in words, not by its color alone (DS-A05). */
export const chartLabel = (text: string, hit: boolean) => (hit ? `${text}, ${CHART_TEXT.hit}` : text);

export function FoldButton({ name, folded, onToggle }: { name: string; folded: boolean; onToggle: () => void }) {
    const Icon = folded ? ChevronRight : ChevronDown;
    return (
        <Button
            variant="ghost"
            size="icon"
            aria-label={folded ? CHART_TEXT.open(name) : CHART_TEXT.close(name)}
            aria-expanded={!folded}
            onClick={onToggle}
        >
            <Icon aria-hidden />
        </Button>
    );
}

/** The box of a Division: its name and sums, the fold, and each Jabatan with its people (L6). */
function DivisionBox({ node, folded, view }: { node: DivisionNode; folded: boolean; view: View }) {
    const { division, roles, children } = node;
    const { roles: own = 0, people = 0 } = view.totals.get(division.id) ?? {};
    const summary = own === 0 ? CHART_TEXT.noRole : CHART_TEXT.division(own, people);
    const hit = view.hits.has(division.id);
    const found = hitsIn(node, view.hits);
    const label = [division.name, summary, found > 0 && CHART_TEXT.hits(found)].filter(Boolean).join(", ");
    return (
        <div className={cn("w-56 rounded-md border border-border bg-card", hit && "border-primary bg-primary/10")}>
            <div className="flex items-start gap-1 p-1">
                <Button
                    variant="ghost"
                    size="sm"
                    className="flex-1 flex-col items-start gap-0 text-left"
                    aria-label={chartLabel(label, hit)}
                    onClick={() => view.onDivision(division.id)}
                >
                    <span className="text-body font-bold">{division.name}</span>
                    <span className="text-help font-normal text-muted-foreground">{summary}</span>
                    {found > 0 && <span className="text-help text-primary">{CHART_TEXT.hits(found)}</span>}
                </Button>
                {children.length > 0 && !view.chart.searching && (
                    <FoldButton
                        name={division.name}
                        folded={folded}
                        onToggle={() => view.chart.setFolded([division.id], !folded)}
                    />
                )}
            </div>
            {roles.length > 0 && (
                <ul className="border-t border-border p-1">
                    {roles.map((role) => (
                        <li key={role.id}>
                            <Button
                                variant="ghost"
                                size="xs"
                                className={cn(
                                    "w-full justify-between text-left",
                                    view.hits.has(role.id) && "bg-primary/10 text-primary",
                                )}
                                aria-label={chartLabel(
                                    `${roleName(division.name, role.position_name)}, ${count.people(role.people_count)}`,
                                    view.hits.has(role.id),
                                )}
                                onClick={() => view.onRole(role.id)}
                            >
                                <span>{role.position_name}</span>
                                <span className="font-normal text-muted-foreground">
                                    {count.people(role.people_count)}
                                </span>
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
            {folded && (
                <p className="border-t border-border p-2 text-help text-muted-foreground">
                    {CHART_TEXT.hidden(descendantsOf(node))}
                </p>
            )}
        </div>
    );
}

/** A search shows everything that it found, so it opens every box. */
export const divisionNodes = (nodes: DivisionNode[], view: View): ChartNode[] =>
    nodes.map((node) => {
        const folded =
            node.children.length > 0 && !view.chart.searching && isFolded(view.chart.folds, node.division.id, false);
        return {
            key: node.division.id,
            box: <DivisionBox node={node} folded={folded} view={view} />,
            children: folded ? [] : divisionNodes(node.children, view),
        };
    });
