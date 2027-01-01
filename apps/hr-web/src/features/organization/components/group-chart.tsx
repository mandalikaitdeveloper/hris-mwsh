import { SearchX } from "lucide-react";
import { useSession } from "#/components/layout/session-context";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { CHART_TEXT } from "../chart.labels";
import { foldableIds, hitsOf, isFolded, matchesName } from "../organization.chart";
import { ORGANIZATION_TEXT } from "../organization.labels";
import type { PanelSearch } from "../organization.schema";
import { buildTree, filterTree } from "../organization.tree";
import { ChartFrame } from "./chart-frame";
import { CompanyBox } from "./company-box";
import { EmptyState } from "./data-states";
import { divisionNodes } from "./division-box";
import { OrgChart } from "./org-chart";
import { StructureTree } from "./structure-tree";
import { type ChartState, useWide } from "./use-chart-state";
import type { useCompanyStructures } from "./use-company-structures";

export type ChartCompany = { id: string; name: string };
type Reads = ReturnType<typeof useCompanyStructures>;

/** Above this number each Company starts folded, and loads when it opens or when a search starts (L13). */
export const FOLD_ABOVE = 10;

/** The "Lipat Semua" of the chart of the Group: each Company and each Division with a Division below. */
export function foldOfGroup(companies: ChartCompany[], reads: Reads, chart: ChartState) {
    if (chart.searching || companies.length === 0) return undefined;
    const lazy = companies.length > FOLD_ABOVE;
    const divisions = reads.flatMap(({ data }) => (data ? foldableIds(buildTree(data)) : []));
    const all =
        companies.every(({ id }) => isFolded(chart.folds, id, lazy)) &&
        divisions.every((id) => isFolded(chart.folds, id, false));
    return { all, run: () => chart.setFolded([...companies.map(({ id }) => id), ...divisions], !all) };
}

type Props = {
    companies: ChartCompany[];
    reads: Reads;
    chart: ChartState;
    /** Opens a panel of one Company. */
    onOpen: (companyId: string, panel: PanelSearch) => void;
};

/** One chart: the Group, each active Company, its Divisions, and their Jabatan (L13). */
export function GroupChart({ companies, reads, chart, onOpen }: Props) {
    const wide = useWide();
    const { group_name } = useSession();
    const lazy = companies.length > FOLD_ABOVE;
    const shown = companies.flatMap((company, at) => {
        const read = reads[at];
        if (!read) return [];
        const hit = matchesName(company.name, chart.text);
        const tree = read.data ? buildTree(read.data) : [];
        // A Company whose name matches keeps everything below it.
        const nodes = hit ? tree : filterTree(tree, chart.text);
        // A Company that still loads, or failed, can hold a hit, so it stays.
        if (chart.searching && !hit && read.data && nodes.length === 0) return [];
        const folded = !chart.searching && isFolded(chart.folds, company.id, lazy);
        return [{ company, read, nodes, hit, folded, hits: hitsOf(nodes, chart.text) }];
    });
    if (shown.length === 0)
        return <EmptyState icon={SearchX} title={ORGANIZATION_TEXT.noMatch} hint={ORGANIZATION_TEXT.noMatchHint} />;

    const boxes = shown.map(({ company, read, nodes, hit, folded, hits }) => {
        const view = {
            chart,
            hits,
            onDivision: (id: string) => onOpen(company.id, { division: id }),
            onRole: (id: string) => onOpen(company.id, { role: id }),
        };
        const foldable = !chart.searching && (read.data === undefined || nodes.length > 0);
        return {
            company,
            nodes,
            folded,
            view,
            box: (
                <CompanyBox
                    name={company.name}
                    read={read}
                    folded={folded}
                    hit={hit}
                    onToggle={foldable ? () => chart.setFolded([company.id], !folded) : undefined}
                    onOpen={() => onOpen(company.id, {})}
                />
            ),
        };
    });
    if (!wide)
        return (
            <ul className="flex flex-col gap-3">
                {boxes.map(({ company, nodes, folded, view, box }) => (
                    <li key={company.id} className="flex flex-col gap-2">
                        {box}
                        {!folded && nodes.length > 0 && (
                            <StructureTree
                                label={company.name}
                                nodes={nodes}
                                hits={view.hits}
                                onDivision={view.onDivision}
                                onRole={view.onRole}
                            />
                        )}
                    </li>
                ))}
            </ul>
        );
    const root = {
        key: "group",
        box: (
            <div className="w-60 rounded-md border border-primary bg-card p-3 text-center">
                <p className="text-body font-bold">{group_name ?? SHELL_TEXT.group}</p>
                <p className="text-help text-muted-foreground">{CHART_TEXT.companies(companies.length)}</p>
            </div>
        ),
        children: boxes.map(({ company, nodes, folded, view, box }) => ({
            key: company.id,
            box,
            children: folded ? [] : divisionNodes(nodes, view),
        })),
    };
    return (
        <ChartFrame>
            <OrgChart label={CHART_TEXT.chartTab} nodes={[root]} />
        </ChartFrame>
    );
}
