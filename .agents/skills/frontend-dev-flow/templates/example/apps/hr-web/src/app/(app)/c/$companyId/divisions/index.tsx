import { company } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { DivisionList } from "#/features/division/components/division-list";
import { divisionQueries } from "#/features/division/division.queries";
import { divisionSearch } from "#/features/division/division.schema";

export const Route = createFileRoute("/(app)/c/$companyId/divisions/")({
    validateSearch: divisionSearch,
    loaderDeps: ({ search }) => search,
    loader: ({ context, params, deps }) =>
        startQuery(context.queryClient, divisionQueries.list(company(params.companyId), deps)),
    head: () => ({ meta: [{ title: "Divisi · HRIS" }] }),
    component: DivisionsPage,
});

function DivisionsPage() {
    const { companyId } = Route.useParams();
    const { session } = Route.useRouteContext();
    const navigate = Route.useNavigate();
    return (
        <DivisionList
            context={company(companyId)}
            rights={session}
            search={Route.useSearch()}
            onSearch={(next) => void navigate({ search: (prev) => ({ ...prev, ...next }), resetScroll: false })}
        />
    );
}
