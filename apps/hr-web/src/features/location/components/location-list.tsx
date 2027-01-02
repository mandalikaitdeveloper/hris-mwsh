import { Button } from "@hris/ui/button";
import type { ActiveContext } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { Link, useRouterState } from "@tanstack/react-router";
import { Building2, Plus, Upload } from "lucide-react";
import { useEffect, useRef } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { ListCard } from "#/components/layout/list-card";
import { PageTitle } from "#/components/layout/page-title";
import { useRights } from "#/components/layout/use-rights";
import { EmptyState } from "#/features/organization/components/data-states";
import { IMPORT_TEXT } from "../import/import.labels";
import { IMPORT_OPERATION, importLink } from "../import/import.route";
import { LOCATION_TEXT } from "../location.labels";
import { newLocationLink, operationsOf, type Place } from "../location.mode";
import type { LocationSearch } from "../location.schema";
import { CompanyChoice } from "./company-choice";
import { LocationFilterRow } from "./location-filters";
import { LocationTable } from "./location-table";

export type ListProps = {
    context: ActiveContext;
    search: LocationSearch;
    /** Writes the list state to the URL. `replace` keeps typed text out of the history. */
    onSearch: (next: Partial<LocationSearch>, replace?: boolean) => void;
};

declare module "@tanstack/react-router" {
    interface HistoryState {
        /** The page that sent the person here is gone, so the title takes the focus (DS-A07). */
        focusTitle?: boolean;
    }
}

function useTitleAfterDelete() {
    const title = useRef<HTMLHeadingElement>(null);
    const asked = useRouterState({ select: ({ location }) => location.state.focusTitle });
    useEffect(() => {
        if (!asked) return;
        // After the task in which the closing dialog gives the focus back to its button, which is gone.
        const later = setTimeout(() => title.current?.focus());
        return () => clearTimeout(later);
    }, [asked]);
    return title;
}

/** The Locations of one Company, in both modes. The Group mode chooses the Company first (ADR 0025). */
export function LocationList({ context, search, onSearch }: ListProps) {
    const inGroup = context.kind === "group";
    const companyId = inGroup ? search.company : context.companyId;
    const place: Place | undefined = companyId ? { mode: context.kind, companyId } : undefined;
    const { rights } = useRights(context);
    const mayAdd = !!place && rights !== undefined && can(rights, operationsOf(place).write);
    // The file of the Group mode names its Companies, so it needs no chosen one (ui.md → Import).
    const mayImport = rights !== undefined && can(rights, IMPORT_OPERATION[context.kind]);
    const title = useTitleAfterDelete();
    return (
        <div className="flex w-full flex-col gap-5">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <PageTitle
                    titleRef={title}
                    title={LOCATION_TEXT.title}
                    badge={<ContextBadge />}
                    hint={inGroup ? LOCATION_TEXT.hintGroup : LOCATION_TEXT.hintCompany}
                />
                <div className="flex flex-wrap gap-2">
                    {mayImport && (
                        <Button asChild variant="outline">
                            <Link {...importLink(context)}>
                                <Upload aria-hidden />
                                {IMPORT_TEXT.button}
                            </Link>
                        </Button>
                    )}
                    {mayAdd && place && (
                        <Button asChild>
                            <Link {...newLocationLink(place)}>
                                <Plus aria-hidden />
                                {LOCATION_TEXT.add}
                            </Link>
                        </Button>
                    )}
                </div>
            </div>
            <ListCard
                filters={
                    <>
                        {inGroup && (
                            <CompanyChoice value={search.company} onChange={(company) => onSearch({ company })} />
                        )}
                        {place && <LocationFilterRow search={search} onSearch={onSearch} />}
                    </>
                }
            >
                {place ? (
                    // Another Company starts a new table, so it never shows the rows of the one before.
                    <LocationTable
                        key={place.companyId}
                        place={place}
                        search={search}
                        onSearch={onSearch}
                        mayAdd={mayAdd}
                    />
                ) : (
                    <EmptyState
                        icon={Building2}
                        title={LOCATION_TEXT.chooseCompany}
                        hint={LOCATION_TEXT.chooseCompanyHint}
                    />
                )}
            </ListCard>
        </div>
    );
}
