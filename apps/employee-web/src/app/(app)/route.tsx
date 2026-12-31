import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";
import { sessionQueries } from "#/features/session/session.queries";
import { useSessionEnd } from "#/features/session/components/use-session-end";

/** UX only: each server function checks the session again (FS01). */
export const Route = createFileRoute("/(app)")({
    beforeLoad: async ({ context, location }) => {
        const session = await context.queryClient.query(sessionQueries.current());
        const target = location.href === "/" ? undefined : location.href;
        if (!session) throw redirect({ to: "/login", search: { redirect: target } });
        return { session };
    },
    component: SignedInLayout,
});

function SignedInLayout() {
    const { session, tabs, endSession } = Route.useRouteContext();
    useSessionEnd(session, { tabs, endSession });
    return <Outlet />;
}
