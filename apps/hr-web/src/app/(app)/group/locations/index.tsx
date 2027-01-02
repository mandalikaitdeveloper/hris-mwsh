import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { LocationList } from "#/features/location/components/location-list";
import { LOCATION_TEXT } from "#/features/location/location.labels";
import { startLocations } from "#/features/location/location.route";
import { locationSearch } from "#/features/location/location.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/locations/")({
    validateSearch: locationSearch,
    loaderDeps: ({ search }) => search,
    loader: ({ context, deps }) =>
        deps.company && startLocations(context.queryClient, { mode: "group", companyId: deps.company }, deps),
    head: ({ matches }) => pageHead(LOCATION_TEXT.title, matches),
    component: GroupLocationsPage,
});

function GroupLocationsPage() {
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate context={group} operation="GET /hr/group/companies/{company_id}/locations">
            <LocationList
                context={group}
                search={search}
                onSearch={(next, replace) =>
                    void navigate({ search: (prev) => ({ ...prev, ...next }), replace, resetScroll: false })
                }
            />
        </OperationGate>
    );
}
