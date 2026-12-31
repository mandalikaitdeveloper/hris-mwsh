import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { GroupRoleRightsPage } from "#/features/organization/components/rights-page";
import { RightsSkeleton } from "#/features/organization/components/rights-skeleton";
import { organizationQueries } from "#/features/organization/organization.queries";
import { loadRecord } from "#/features/organization/organization.route";
import { GROUP_ROLE_TEXT } from "#/features/organization/rights.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/roles/$roleId")({
    loader: ({ context, params: { roleId } }) =>
        loadRecord(context.queryClient, roleId, organizationQueries.groupRole(roleId)),
    head: ({ matches }) => pageHead(GROUP_ROLE_TEXT.title, matches),
    pendingComponent: RightsSkeleton,
    component: GroupRolePage,
});

function GroupRolePage() {
    const { roleId } = Route.useParams();
    return (
        <OperationGate context={group} operation="GET /hr/group/roles/{id}">
            <GroupRoleRightsPage roleId={roleId} />
        </OperationGate>
    );
}
