import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { NewLocationPage } from "#/features/location/components/location-page";
import { LocationSkeleton } from "#/features/location/components/location-skeleton";
import { LOCATION_TEXT } from "#/features/location/location.labels";
import { loadPreparedCompany } from "#/features/location/location.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/locations/$companyId/new")({
    loader: ({ context, params }) => loadPreparedCompany(context.queryClient, params.companyId),
    head: ({ matches }) => pageHead(LOCATION_TEXT.add, matches),
    pendingComponent: LocationSkeleton,
    component: NewGroupLocationRoute,
});

function NewGroupLocationRoute() {
    const { companyId } = Route.useParams();
    return (
        <OperationGate context={group} operation="POST /hr/group/companies/{company_id}/locations">
            <NewLocationPage place={{ mode: "group", companyId }} />
        </OperationGate>
    );
}
