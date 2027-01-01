import { company } from "@hris/web-core/active-context";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute, Outlet } from "@tanstack/react-router";
import { CompanyGate } from "#/components/layout/context-gate";
import { contextRightsQueries } from "#/features/session/context-rights.queries";

/** Every page of a Company. The rights load here, so the first HTML holds the menu. */
export const Route = createFileRoute("/(app)/c/$companyId")({
    loader: ({ context: { queryClient, session }, params: { companyId } }) => {
        // An address of another Company asks for nothing: the gate shows the not-found page (DS-HR06).
        if (!session.companies.some(({ id }) => id === companyId)) return;
        return startQuery(queryClient, contextRightsQueries.of(company(companyId)));
    },
    component: CompanyLayout,
});

function CompanyLayout() {
    const { companyId } = Route.useParams();
    return (
        <CompanyGate companyId={companyId}>
            <Outlet />
        </CompanyGate>
    );
}
