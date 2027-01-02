import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { LocationList } from "#/features/location/components/location-list";
import { LOCATION_TEXT } from "#/features/location/location.labels";
import { startLocations } from "#/features/location/location.route";
import { locationSearch } from "#/features/location/location.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/locations/")({
    validateSearch: locationSearch,
    loaderDeps: ({ search }) => search,
    loader: ({ context, params: { companyId }, deps }) =>
        startLocations(context.queryClient, { mode: "company", companyId }, deps),
    head: ({ matches }) => pageHead(LOCATION_TEXT.title, matches),
    component: LocationsPage,
});

function LocationsPage() {
    const { companyId } = Route.useParams();
    const context = company(companyId);
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate context={context} operation="GET /hr/locations">
            <LocationList
                key={companyId} // another Company starts without the search text of this one
                context={context}
                search={search}
                onSearch={(next, replace) =>
                    void navigate({ search: (prev) => ({ ...prev, ...next }), replace, resetScroll: false })
                }
            />
        </OperationGate>
    );
}
