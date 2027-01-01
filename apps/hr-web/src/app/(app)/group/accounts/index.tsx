import { group } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { PeoplePage } from "#/features/account/components/people-page";
import { PEOPLE_TEXT } from "#/features/account/account.labels";
import { accountQueries } from "#/features/account/account.queries";
import { peopleSearch, toQuery } from "#/features/account/account.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/group/accounts/")({
    validateSearch: peopleSearch,
    loaderDeps: ({ search }) => search,
    loader: ({ context, deps }) => startQuery(context.queryClient, accountQueries.list(group, toQuery(deps))),
    head: ({ matches }) => pageHead(PEOPLE_TEXT.title, matches),
    component: PeopleRoute,
});

function PeopleRoute() {
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate context={group} operation="POST /hr/group/accounts/search">
            <PeoplePage
                context={group}
                search={search}
                onSearch={(next) => void navigate({ search: (prev) => ({ ...prev, ...next }), resetScroll: false })}
            />
        </OperationGate>
    );
}
