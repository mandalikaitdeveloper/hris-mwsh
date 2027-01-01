import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { GroupStructurePage } from "#/features/organization/components/group-structure-page";
import { ORGANIZATION_TEXT } from "#/features/organization/organization.labels";
import { organizationQueries } from "#/features/organization/organization.queries";
import { structureSearch } from "#/features/organization/organization.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/organization/")({
    validateSearch: structureSearch,
    loader: ({ context }) => startQuery(context.queryClient, organizationQueries.companies("")),
    head: ({ matches }) => pageHead(ORGANIZATION_TEXT.title, matches),
    component: GroupOrganizationPage,
});

function GroupOrganizationPage() {
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate context={group} operation="GET /hr/group/companies/{company_id}/organization">
            <GroupStructurePage
                search={search}
                onSearch={(next, replace) => void navigate({ search: next, replace, resetScroll: false })}
            />
        </OperationGate>
    );
}
