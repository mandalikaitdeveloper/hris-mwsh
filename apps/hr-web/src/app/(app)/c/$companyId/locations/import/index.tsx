import { company } from "@hris/web-core/active-context";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { UploadPage } from "#/features/location/import/components/upload-page";
import { IMPORT_TEXT } from "#/features/location/import/import.labels";
import { runLink } from "#/features/location/import/import.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/locations/import/")({
    head: ({ matches }) => pageHead(IMPORT_TEXT.title, matches),
    component: ImportRoute,
});

function ImportRoute() {
    const { companyId } = Route.useParams();
    const navigate = useNavigate();
    const context = company(companyId);
    return (
        <OperationGate context={context} operation="POST /hr/locations/imports">
            <UploadPage
                key={companyId} // another Company starts without the file of this one
                context={context}
                onUploaded={(importId) => void navigate(runLink(context, importId))}
            />
        </OperationGate>
    );
}
