import { Button } from "@hris/ui/button";
import { SearchChoice } from "@hris/ui/search-choice";
import { Tabs } from "@hris/ui/tabs";
import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Building2, Copy } from "lucide-react";
import { type ReactNode, type RefObject, Suspense, useRef, useState } from "react";
import { ListCard } from "#/components/layout/list-card";
import { useRights } from "#/components/layout/use-rights";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { useRefresh } from "#/features/session/use-refresh";
import { CHART_TEXT, PANEL_TEXT } from "../chart.labels";
import { ORGANIZATION_TEXT } from "../organization.labels";
import { organizationQueries, structureKeys } from "../organization.queries";
import type { PanelSearch, StructureSearch } from "../organization.schema";
import { ChartToolbar } from "./chart-toolbar";
import { CompanyStructure, foldOfCompany } from "./company-structure";
import { DataStates, EmptyState } from "./data-states";
import { GroupBox } from "./group-box";
import { FOLD_ABOVE, foldOfGroup, GroupChart } from "./group-chart";
import { GroupOverlays } from "./group-overlays";
import { DivisionSheet, GroupDivisionSheet, PositionsTab } from "./lazy-overlays";
import { PageHeader } from "./page-header";
import { StructureOverlays } from "./structure-overlays";
import { idsOf } from "./structure-page";
import { useChartState } from "./use-chart-state";
import { useCompanySearch } from "./use-company-search";
import { useCompanyStructures } from "./use-company-structures";
import { useDeletedFocus } from "./use-deleted-focus";

type Props = {
    search: StructureSearch;
    /** Writes the filter, the tab, and the open panel to the URL. */
    onSearch: (next: StructureSearch, replace?: boolean) => void;
};

const EVERY = "every";
/** The API gives at most this many Companies for a choice. */
const OPTIONS_LIMIT = 20;

/** The Group mode: the structure of every Company in one chart, and the Positions (L5, L13). */
export function GroupStructurePage({ search, onSearch }: Props) {
    const { rights } = useRights(group);
    const mayPositions = rights !== undefined && can(rights, "GET /hr/group/positions");
    const titleRef = useRef<HTMLHeadingElement>(null);
    // Without the right for the structure the chart holds the box of the Group only, and asks for nothing else (L14).
    const mayStructure = rights !== undefined && can(rights, "GET /hr/group/companies/{company_id}/organization");
    const first = useQuery({ ...organizationQueries.companies(""), enabled: mayStructure });
    const copy = mayStructure && rights !== undefined && can(rights, "POST /hr/group/organization/copy/preview");
    const tab = mayPositions && search.tab ? search.tab : "chart";
    const chartTab = mayStructure ? (
        <ChartTab search={search} onSearch={onSearch} titleRef={titleRef} />
    ) : (
        <ListCard>
            <div className="flex justify-center">
                <GroupBox
                    companies={undefined}
                    onOpen={() => onSearch({ of: "group" })}
                    onRole={(id) => onSearch({ group_role: id })}
                />
            </div>
        </ListCard>
    );
    return (
        <div className="flex w-full flex-col gap-5">
            <PageHeader title={ORGANIZATION_TEXT.title} hint={ORGANIZATION_TEXT.hint} titleRef={titleRef}>
                {copy && (
                    <Button asChild variant="outline">
                        <Link to="/group/organization/copy" search={{ company: search.company }}>
                            <Copy aria-hidden />
                            {PANEL_TEXT.copy}
                        </Link>
                    </Button>
                )}
            </PageHeader>
            {mayPositions ? (
                <Tabs
                    label={CHART_TEXT.tabs}
                    tabs={[
                        { value: "chart", label: CHART_TEXT.chartTab },
                        { value: "positions", label: CHART_TEXT.positionsTab },
                    ]}
                    value={tab}
                    onChange={(next) =>
                        onSearch({ company: search.company, tab: next === "positions" ? "positions" : undefined })
                    }
                >
                    {tab === "positions" ? (
                        <Suspense>
                            <PositionsTab />
                        </Suspense>
                    ) : (
                        chartTab
                    )}
                </Tabs>
            ) : (
                chartTab
            )}
            <GroupOverlays companies={first.data?.length} search={search} onSearch={onSearch} />
        </div>
    );
}

function ChartTab({ search, onSearch, titleRef }: Props & { titleRef: RefObject<HTMLHeadingElement | null> }) {
    const [adding, setAdding] = useState(false);
    const chart = useChartState();
    const { rights } = useRights(group);
    const refreshKeys = useRefresh();
    const first = useQuery(organizationQueries.companies(""));
    const named = useQuery({
        ...organizationQueries.company(search.company ?? ""),
        enabled: search.company !== undefined,
    });
    const chosen = search.company
        ? [...(named.data ?? []), ...(first.data ?? [])].find(({ id }) => id === search.company)
        : undefined;
    const choice = useCompanySearch(chosen);
    const companies = (first.data ?? []).map(({ id, label }) => ({ id, name: label }));
    const ids = search.company ? [search.company] : companies.map(({ id }) => id);
    const lazy = !search.company && ids.length > FOLD_ABOVE;
    const reads = useCompanyStructures(ids, (id) => !lazy || chart.searching || chart.folds[id] === false);
    const one = search.company ? reads[0] : undefined;

    // The Company of the open panel: the filtered one, else the one of the address.
    const of = search.of === "group" ? undefined : search.of;
    const openId = search.company ?? of;
    const panelName = openId === search.company ? chosen?.label : companies.find(({ id }) => id === openId)?.name;
    const showPanel = openId !== undefined && Boolean(of ?? search.division ?? search.role);
    const { onDeleted } = useDeletedFocus(new Set(reads.flatMap(({ data }) => [...idsOf(data)])), titleRef);

    const mayAdd = rights !== undefined && can(rights, "POST /hr/group/companies/{company_id}/organization/divisions");
    // A Group action names its Company before it runs (DS-HR05).
    const canName = search.company ? chosen !== undefined : companies.length > 0;
    const open = (companyId: string, panel: PanelSearch) =>
        onSearch(search.company ? { company: search.company, ...panel } : { of: companyId, ...panel });
    const select = (
        <SearchChoice
            {...choice}
            label={PANEL_TEXT.company}
            searchLabel="Cari perusahaan"
            placeholder="Pilih perusahaan"
            emptyText={COMPANY_TEXT.noMatch}
            pinned={{ value: EVERY, label: CHART_TEXT.every }}
            value={search.company ?? EVERY}
            onChange={(next) => onSearch({ company: next === EVERY ? undefined : next })}
            className="md:w-72"
        />
    );
    const hasDivision = !search.company || (one?.data?.divisions.length ?? 0) > 0;
    const groupBox = (
        <GroupBox
            companies={first.data ? companies.length : undefined}
            onOpen={() => onSearch({ of: "group" })}
            onRole={(id) => onSearch({ group_role: id })}
        />
    );
    let body: ReactNode;
    if (one)
        body = (
            <DataStates read={one}>
                {(data) => (
                    <CompanyStructure
                        data={data}
                        chart={chart}
                        emptyHint={mayAdd ? ORGANIZATION_TEXT.emptyHintGroup : undefined}
                        onDivision={(id) => open(search.company ?? "", { division: id })}
                        onRole={(id) => open(search.company ?? "", { role: id })}
                    />
                )}
            </DataStates>
        );
    else
        body = (
            <>
                <DataStates read={first}>
                    {() =>
                        companies.length === 0 ? (
                            <EmptyState icon={Building2} title={COMPANY_TEXT.empty} hint={COMPANY_TEXT.emptyHint} />
                        ) : (
                            <>
                                {companies.length >= OPTIONS_LIMIT && (
                                    <p className="text-help text-muted-foreground">
                                        {CHART_TEXT.atMost(OPTIONS_LIMIT)}
                                    </p>
                                )}
                                <GroupChart
                                    groupBox={groupBox}
                                    companies={companies}
                                    reads={reads}
                                    chart={chart}
                                    onOpen={open}
                                />
                            </>
                        )
                    }
                </DataStates>
                {/* The roles of the Group need no Company: without a chart the box stands by itself. */}
                {(first.data?.length === 0 || (first.error !== null && !first.data)) && (
                    <div className="flex justify-center">{groupBox}</div>
                )}
            </>
        );
    return (
        <>
            <ListCard
                filters={
                    <ChartToolbar
                        choice={select}
                        search={
                            hasDivision
                                ? {
                                      label: search.company ? ORGANIZATION_TEXT.search : CHART_TEXT.searchEvery,
                                      text: chart.text,
                                      onChange: chart.setText,
                                  }
                                : undefined
                        }
                        fold={search.company ? foldOfCompany(one?.data, chart) : foldOfGroup(companies, reads, chart)}
                        onAdd={mayAdd && canName ? () => setAdding(true) : undefined}
                    />
                }
            >
                {body}
            </ListCard>
            {showPanel && (
                <StructureOverlays
                    key={openId}
                    place={{ mode: "group", companyId: openId }}
                    companyName={panelName}
                    panel={{ division: search.division, role: search.role }}
                    onOpen={(panel) => open(openId, panel)}
                    onClose={() => onSearch({ company: search.company }, true)}
                    onDeleted={onDeleted}
                />
            )}
            <Suspense>
                {adding && search.company && one?.data && (
                    <DivisionSheet
                        place={{ mode: "group", companyId: search.company }}
                        scope={chosen && ORGANIZATION_TEXT.scope(chosen.label)}
                        divisions={one.data.divisions}
                        refresh={() => refreshKeys(...structureKeys(search.company ?? ""))}
                        onClose={() => setAdding(false)}
                    />
                )}
                {adding && !search.company && (
                    <GroupDivisionSheet companies={companies} onClose={() => setAdding(false)} />
                )}
            </Suspense>
        </>
    );
}
