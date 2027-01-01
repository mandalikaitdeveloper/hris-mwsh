import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { GroupStructurePage } from "#/features/organization/components/group-structure-page";
import { ORGANIZATION_TEXT } from "#/features/organization/organization.labels";
import { loadCompanies } from "#/features/organization/organization.route";
import { structureSearch } from "#/features/organization/organization.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/organization/")({
    validateSearch: structureSearch,
    loader: ({ context }) => loadCompanies(context.queryClient, context.session),
    head: ({ matches }) => pageHead(ORGANIZATION_TEXT.title, matches),
    component: GroupOrganizationPage,
});

function GroupOrganizationPage() {
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate
            context={group}
            operation={["GET /hr/group/companies/{company_id}/organization", "GET /hr/group/roles"]}
        >
            <GroupStructurePage
                search={search}
                onSearch={(next, replace) => void navigate({ search: next, replace, resetScroll: false })}
            />
        </OperationGate>
    );
}
