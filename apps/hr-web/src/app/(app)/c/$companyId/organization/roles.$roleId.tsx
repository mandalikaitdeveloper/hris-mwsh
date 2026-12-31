import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { RoleRightsPage } from "#/features/organization/components/rights-page";
import { RightsSkeleton } from "#/features/organization/components/rights-skeleton";
import { ORGANIZATION_TEXT } from "#/features/organization/organization.labels";
import { organizationQueries } from "#/features/organization/organization.queries";
import { loadRecord } from "#/features/organization/organization.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/organization/roles/$roleId")({
    loader: ({ context, params: { companyId, roleId } }) =>
        loadRecord(context.queryClient, roleId, organizationQueries.role({ mode: "company", companyId }, roleId)),
    head: ({ matches }) => pageHead(ORGANIZATION_TEXT.title, matches),
    pendingComponent: RightsSkeleton,
    component: CompanyRolePage,
});

function CompanyRolePage() {
    const { companyId, roleId } = Route.useParams();
    return (
        <OperationGate context={company(companyId)} operation="GET /hr/organization/roles/{id}">
            <RoleRightsPage place={{ mode: "company", companyId }} roleId={roleId} />
        </OperationGate>
    );
}
