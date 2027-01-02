import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { NewLocationPage } from "#/features/location/components/location-page";
import { LOCATION_TEXT } from "#/features/location/location.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/locations/new")({
    head: ({ matches }) => pageHead(LOCATION_TEXT.add, matches),
    component: NewLocationRoute,
});

function NewLocationRoute() {
    const { companyId } = Route.useParams();
    return (
        <OperationGate context={company(companyId)} operation="POST /hr/locations">
            <NewLocationPage place={{ mode: "company", companyId }} />
        </OperationGate>
    );
}
