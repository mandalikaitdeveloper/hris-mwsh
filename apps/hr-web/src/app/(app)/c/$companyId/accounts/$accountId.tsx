import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { PersonPage } from "#/features/account/components/person-page";
import { PersonSkeleton } from "#/features/account/components/person-skeleton";
import { PEOPLE_TEXT } from "#/features/account/account.labels";
import { accountQueries } from "#/features/account/account.queries";
import { loadRecord } from "#/features/organization/organization.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/accounts/$accountId")({
    loader: ({ context, params: { companyId, accountId } }) =>
        loadRecord(context.queryClient, accountId, accountQueries.detail(company(companyId), accountId)),
    head: ({ matches }) => pageHead(PEOPLE_TEXT.title, matches), // the name of a person stays out of the history (FS11)
    pendingComponent: PersonSkeleton,
    component: PersonRoute,
});

function PersonRoute() {
    const { companyId, accountId } = Route.useParams();
    const context = company(companyId);
    return (
        <OperationGate context={context} operation="GET /hr/accounts/{id}">
            <PersonPage context={context} id={accountId} />
        </OperationGate>
    );
}
