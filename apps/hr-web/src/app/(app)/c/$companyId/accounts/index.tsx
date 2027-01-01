import { company } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { OperationGate } from "#/components/layout/context-gate";
import { PeoplePage } from "#/features/account/components/people-page";
import { PEOPLE_TEXT } from "#/features/account/account.labels";
import { accountQueries } from "#/features/account/account.queries";
import { peopleSearch, toQuery } from "#/features/account/account.schema";
import { pageHead } from "#/lib/page-head";

export const Route = createFileRoute("/(app)/c/$companyId/accounts/")({
    validateSearch: peopleSearch,
    loaderDeps: ({ search }) => search,
    loader: ({ context, params: { companyId }, deps }) =>
        startQuery(context.queryClient, accountQueries.list(company(companyId), toQuery(deps))),
    head: ({ matches }) => pageHead(PEOPLE_TEXT.title, matches),
    component: PeopleRoute,
});

function PeopleRoute() {
    const { companyId } = Route.useParams();
    const context = company(companyId);
    const search = Route.useSearch();
    const navigate = Route.useNavigate();
    return (
        <OperationGate context={context} operation="POST /hr/accounts/search">
            <PeoplePage
                key={companyId} // another Company starts without the search text of this one
                context={context}
                search={search}
                onSearch={(next) => void navigate({ search: (prev) => ({ ...prev, ...next }), resetScroll: false })}
            />
        </OperationGate>
    );
}
