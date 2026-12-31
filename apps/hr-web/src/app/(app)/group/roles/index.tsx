import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { GroupRolesPage } from "#/features/organization/components/group-roles-page";
import { organizationQueries } from "#/features/organization/organization.queries";
import { GROUP_ROLE_TEXT } from "#/features/organization/rights.labels";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/roles/")({
    loader: ({ context }) => startQuery(context.queryClient, organizationQueries.groupRoles()),
    head: ({ matches }) => pageHead(GROUP_ROLE_TEXT.title, matches),
    component: () => (
        <OperationGate context={group} operation="GET /hr/group/roles">
            <GroupRolesPage />
        </OperationGate>
    ),
});
