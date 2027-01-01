import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { CopyWizard } from "#/features/organization/components/copy-wizard";
import { COPY_TEXT } from "#/features/organization/copy.labels";
import { organizationQueries } from "#/features/organization/organization.queries";
import { companySearch } from "#/features/organization/organization.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/organization/copy")({
    validateSearch: companySearch,
    loader: ({ context }) => startQuery(context.queryClient, organizationQueries.companies("")),
    head: ({ matches }) => pageHead(COPY_TEXT.title, matches),
    component: CopyPage,
});

function CopyPage() {
    const search = Route.useSearch();
    return (
        <OperationGate context={group} operation="POST /hr/group/organization/copy/preview">
            <CopyWizard search={search} />
        </OperationGate>
    );
}
