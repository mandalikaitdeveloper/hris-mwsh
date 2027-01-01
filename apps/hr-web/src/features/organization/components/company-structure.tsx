import { FolderTree, SearchX } from "lucide-react";
import { CHART_TEXT } from "../chart.labels";
import { foldableIds, hitsOf, isFolded, totalsById } from "../organization.chart";
import { ORGANIZATION_TEXT } from "../organization.labels";
import type { Structure } from "../organization.server";
import { buildTree, filterTree } from "../organization.tree";
import { ChartFrame } from "./chart-frame";
import { EmptyState } from "./data-states";
import { divisionNodes, type Opening } from "./division-box";
import { OrgChart } from "./org-chart";
import { StructureTree } from "./structure-tree";
import { type ChartState, useWide } from "./use-chart-state";

/** The "Lipat Semua" of the chart of one Company. */
export function foldOfCompany(data: Structure | undefined, chart: ChartState) {
    const ids = data ? foldableIds(buildTree(data)) : [];
    if (ids.length === 0 || chart.searching) return undefined;
    const all = ids.every((id) => isFolded(chart.folds, id, false));
    return { all, run: () => chart.setFolded(ids, !all) };
}

type Props = Opening & {
    data: Structure;
    chart: ChartState;
    /** What the empty state says. Undefined without the right to add. */
    emptyHint: string | undefined;
};

/** The chart of the Divisions of one Company, or the indented list below `md` (L6, L7). */
export function CompanyStructure({ data, chart, emptyHint, onDivision, onRole }: Props) {
    const wide = useWide();
    if (data.divisions.length === 0)
        return <EmptyState icon={FolderTree} title={ORGANIZATION_TEXT.empty} hint={emptyHint} />;
    const tree = buildTree(data);
    const nodes = filterTree(tree, chart.text);
    if (nodes.length === 0)
        return <EmptyState icon={SearchX} title={ORGANIZATION_TEXT.noMatch} hint={ORGANIZATION_TEXT.noMatchHint} />;
    const hits = hitsOf(nodes, chart.text);
    const totals = totalsById(tree);
    const view = { chart, hits, totals, onDivision, onRole };
    if (!wide)
        return <StructureTree nodes={nodes} hits={hits} totals={totals} onDivision={onDivision} onRole={onRole} />;
    return (
        <ChartFrame>
            <OrgChart label={CHART_TEXT.chartTab} nodes={divisionNodes(nodes, view)} />
        </ChartFrame>
    );
}
