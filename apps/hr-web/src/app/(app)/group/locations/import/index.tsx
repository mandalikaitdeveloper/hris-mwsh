import { group } from "@hris/web-core/active-context";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { UploadPage } from "#/features/location/import/components/upload-page";
import { IMPORT_TEXT } from "#/features/location/import/import.labels";
import { runLink } from "#/features/location/import/import.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/locations/import/")({
    head: ({ matches }) => pageHead(IMPORT_TEXT.title, matches),
    component: GroupImportRoute,
});

function GroupImportRoute() {
    const navigate = useNavigate();
    return (
        <OperationGate context={group} operation="POST /hr/group/locations/imports">
            <UploadPage context={group} onUploaded={(importId) => void navigate(runLink(group, importId))} />
        </OperationGate>
    );
}
