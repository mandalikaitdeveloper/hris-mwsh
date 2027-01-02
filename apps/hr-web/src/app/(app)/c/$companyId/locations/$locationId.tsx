import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { LocationPage } from "#/features/location/components/location-page";
import { LocationSkeleton } from "#/features/location/components/location-skeleton";
import { LOCATION_TEXT } from "#/features/location/location.labels";
import { loadLocation } from "#/features/location/location.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/locations/$locationId")({
    loader: ({ context, params: { companyId, locationId } }) =>
        loadLocation(context.queryClient, { mode: "company", companyId }, locationId),
    head: ({ matches }) => pageHead(LOCATION_TEXT.title, matches),
    pendingComponent: LocationSkeleton,
    component: LocationRoute,
});

function LocationRoute() {
    const { companyId, locationId } = Route.useParams();
    return (
        <OperationGate context={company(companyId)} operation="GET /hr/locations/{location_id}">
            <LocationPage place={{ mode: "company", companyId }} id={locationId} />
        </OperationGate>
    );
}
