import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { NotFoundPage, RouteError } from "#/components/layout/route-states";
import { RoleRightsPage } from "#/features/organization/components/rights-page";
import { RightsSkeleton } from "#/features/organization/components/rights-skeleton";
import { ORGANIZATION_TEXT } from "#/features/organization/organization.labels";
import { organizationQueries } from "#/features/organization/organization.queries";
import { loadRecord } from "#/features/organization/organization.route";
import { companySearch } from "#/features/organization/organization.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/organization/roles/$roleId")({
    validateSearch: companySearch,
    loaderDeps: ({ search }) => search,
    loader: async ({ context: { queryClient }, params: { roleId }, deps: { company } }) => {
        // Without its Company nobody can say which Jabatan this is.
        if (!company) throw redirect({ to: "/group/organization" });
        await Promise.all([
            loadRecord(queryClient, roleId, organizationQueries.role({ mode: "group", companyId: company }, roleId)),
            startQuery(queryClient, organizationQueries.company(company)),
        ]);
    },
    head: ({ matches }) => pageHead(ORGANIZATION_TEXT.title, matches),
    pendingComponent: RightsSkeleton,
    component: PreparedRolePage,
});

function PreparedRolePage() {
    const { roleId } = Route.useParams();
    const { company } = Route.useSearch();
    const named = useQuery({ ...organizationQueries.company(company ?? ""), enabled: company !== undefined });
    if (!company) return null; // the loader leaves this page
    const name = named.data?.[0]?.label;
    // The page names the Company before a change (DS-HR05), so it waits for the name.
    const page = name ? (
        <RoleRightsPage place={{ mode: "group", companyId: company }} roleId={roleId} companyName={name} />
    ) : named.error ? (
        <RouteError error={named.error} />
    ) : named.data ? (
        <NotFoundPage />
    ) : (
        <RightsSkeleton />
    );
    return (
        <OperationGate context={group} operation="GET /hr/group/companies/{company_id}/organization/roles/{id}">
            {page}
        </OperationGate>
    );
}
