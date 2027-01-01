import { company } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { useSession } from "#/components/layout/session-context";
import { StructurePage } from "#/features/organization/components/structure-page";
import { ORGANIZATION_TEXT } from "#/features/organization/organization.labels";
import { organizationQueries } from "#/features/organization/organization.queries";
import { panelSearch } from "#/features/organization/organization.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/organization/")({
    validateSearch: panelSearch,
    loader: ({ context, params: { companyId } }) =>
        startQuery(context.queryClient, organizationQueries.structure({ mode: "company", companyId })),
    head: ({ matches }) => pageHead(ORGANIZATION_TEXT.title, matches),
    component: OrganizationPage,
});

function OrganizationPage() {
    const { companyId } = Route.useParams();
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    const companyName = useSession().companies.find(({ id }) => id === companyId)?.name;
    return (
        <OperationGate context={company(companyId)} operation="GET /hr/organization">
            <StructurePage
                key={companyId}
                place={{ mode: "company", companyId }}
                companyName={companyName}
                search={search}
                onSearch={(next, replace) => void navigate({ search: next, replace, resetScroll: false })}
            />
        </OperationGate>
    );
}
