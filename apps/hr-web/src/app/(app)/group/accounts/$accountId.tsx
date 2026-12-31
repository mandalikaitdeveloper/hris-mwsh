import { group } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { PersonPage } from "#/features/account/components/person-page";
import { PersonSkeleton } from "#/features/account/components/person-skeleton";
import { PEOPLE_TEXT } from "#/features/account/account.labels";
import { accountQueries } from "#/features/account/account.queries";
import { loadRecord } from "#/features/organization/organization.route";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/accounts/$accountId")({
    loader: ({ context, params: { accountId } }) =>
        loadRecord(context.queryClient, accountId, accountQueries.detail(group, accountId)),
    head: ({ matches }) => pageHead(PEOPLE_TEXT.title, matches), // the name of a person stays out of the history (FS11)
    pendingComponent: PersonSkeleton,
    component: PersonRoute,
});

function PersonRoute() {
    const { accountId } = Route.useParams();
    return (
        <OperationGate context={group} operation="GET /hr/group/accounts/{id}">
            <PersonPage context={group} id={accountId} />
        </OperationGate>
    );
}
