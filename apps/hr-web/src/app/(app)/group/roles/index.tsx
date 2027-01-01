import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { GroupRolesPage } from "#/features/organization/components/group-roles-page";
import { organizationQueries } from "#/features/organization/organization.queries";
import { roleSearch } from "#/features/organization/organization.schema";
import { GROUP_ROLE_TEXT } from "#/features/organization/rights.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/roles/")({
    validateSearch: roleSearch,
    loader: ({ context }) => startQuery(context.queryClient, organizationQueries.groupRoles()),
    head: ({ matches }) => pageHead(GROUP_ROLE_TEXT.title, matches),
    component: GroupRoles,
});

function GroupRoles() {
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate context={group} operation="GET /hr/group/roles">
            <GroupRolesPage
                search={search}
                onSearch={(next, replace) => void navigate({ search: next, replace, resetScroll: false })}
            />
        </OperationGate>
    );
}
