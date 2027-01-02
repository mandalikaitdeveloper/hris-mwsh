import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { RunPage } from "#/features/location/import/components/run-page";
import { IMPORT_TEXT } from "#/features/location/import/import.labels";
import { checkImportId } from "#/features/location/import/import.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/locations/import/$importId")({
    loader: ({ params }) => checkImportId(params.importId),
    head: ({ matches }) => pageHead(IMPORT_TEXT.title, matches),
    component: GroupImportRunRoute,
});

function GroupImportRunRoute() {
    const { importId } = Route.useParams();
    return (
        <OperationGate context={group} operation="POST /hr/group/locations/imports">
            <RunPage key={importId} context={group} importId={importId} />
        </OperationGate>
    );
}
