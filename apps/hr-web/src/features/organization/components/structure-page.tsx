import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Suspense, useState } from "react";
import { ListCard } from "#/components/layout/list-card";
import { useRights } from "#/components/layout/use-rights";
import { useRefresh } from "#/features/session/use-refresh";
import { ORGANIZATION_TEXT } from "../organization.labels";
import { contextOf, operationsOf, type Place } from "../organization.mode";
import { organizationQueries, structureKeys } from "../organization.queries";
import type { Structure } from "../organization.server";
import type { PanelSearch } from "../organization.schema";
import { ChartToolbar } from "./chart-toolbar";
import { CompanyStructure, foldOfCompany } from "./company-structure";
import { DataStates } from "./data-states";
import { DivisionSheet } from "./lazy-overlays";
import { PageHeader } from "./page-header";
import { StructureOverlays } from "./structure-overlays";
import { useChartState } from "./use-chart-state";
import { useDeletedFocus } from "./use-deleted-focus";

type Props = {
    place: Place;
    companyName: string | undefined;
    /** The open panel, from the address (L5). */
    search: PanelSearch;
    onSearch: (next: PanelSearch, replace?: boolean) => void;
};

export const idsOf = (data: Structure | undefined) =>
    new Set([...(data?.divisions ?? []), ...(data?.roles ?? [])].map((row) => row.id));

/** The structure of one Company as a chart. `place` decides the operations. */
export function StructurePage({ place, companyName, search, onSearch }: Props) {
    const [adding, setAdding] = useState(false);
    const chart = useChartState();
    const { rights } = useRights(contextOf(place));
    const structure = useQuery(organizationQueries.structure(place));
    const refreshKeys = useRefresh();
    const { titleRef, onDeleted } = useDeletedFocus(idsOf(structure.data));
    const data = structure.data;
    const mayAdd = rights !== undefined && can(rights, operationsOf(place).addDivision);
    return (
        <div className="flex w-full flex-col gap-5">
            <PageHeader title={ORGANIZATION_TEXT.title} hint={ORGANIZATION_TEXT.hint} titleRef={titleRef} />
            <ListCard
                filters={
                    data && (
                        <ChartToolbar
                            search={
                                data.divisions.length > 0
                                    ? { label: ORGANIZATION_TEXT.search, text: chart.text, onChange: chart.setText }
                                    : undefined
                            }
                            fold={foldOfCompany(data, chart)}
                            onAdd={mayAdd ? () => setAdding(true) : undefined}
                        />
                    )
                }
            >
                <DataStates read={structure}>
                    {(read) => (
                        <CompanyStructure
                            data={read}
                            chart={chart}
                            emptyHint={mayAdd ? ORGANIZATION_TEXT.emptyHint : undefined}
                            onDivision={(id) => onSearch({ division: id })}
                            onRole={(id) => onSearch({ role: id })}
                        />
                    )}
                </DataStates>
            </ListCard>
            {(search.division || search.role) && (
                <StructureOverlays
                    place={place}
                    companyName={companyName}
                    panel={search}
                    onOpen={(next) => onSearch(next)}
                    onClose={() => onSearch({}, true)}
                    onDeleted={onDeleted}
                />
            )}
            <Suspense>
                {adding && data && (
                    <DivisionSheet
                        place={place}
                        divisions={data.divisions}
                        refresh={() => refreshKeys(...structureKeys(place.companyId))}
                        onClose={() => setAdding(false)}
                    />
                )}
            </Suspense>
        </div>
    );
}
