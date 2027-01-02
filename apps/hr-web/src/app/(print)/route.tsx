import { createFileRoute, Outlet } from "@tanstack/react-router";
import { SessionLife } from "#/components/layout/signed-in";
import { signedInGuard } from "#/features/session/start.route";

/** The print tabs: a signed-in page without the shell. UX only, as in the group `(app)` (FS01). */
export const Route = createFileRoute("/(print)")({
    beforeLoad: async ({ context, location }) => ({ session: await signedInGuard(context, location.href) }),
    component: PrintLayout,
});

function PrintLayout() {
    const { session, pageSession } = Route.useRouteContext();
    return (
        <SessionLife initial={session} pageSession={pageSession}>
            {() => <Outlet />}
        </SessionLife>
    );
}
