import { createFileRoute, getRouteApi, Outlet } from "@tanstack/react-router";
import { useState } from "react";
import { SignedIn } from "#/components/layout/signed-in";
import { saveSidebarFn, sidebarFn } from "#/features/session/start.functions";
import { signedInGuard } from "#/features/session/start.route";

/** UX only: each server function checks the session and the operation again (FS01). */
export const Route = createFileRoute("/(app)")({
    beforeLoad: async ({ context, location }) => ({ session: await signedInGuard(context, location.href) }),
    loader: () => sidebarFn(),
    staleTime: Number.POSITIVE_INFINITY, // this tab holds the choice after the first load
    component: SignedInLayout,
});

const root = getRouteApi("__root__");

function SignedInLayout() {
    const { session, pageSession } = Route.useRouteContext();
    const { name, environment } = root.useLoaderData();
    const [collapsed, setCollapsed] = useState(Route.useLoaderData().collapsed);
    const onCollapsedChange = (next: boolean) => {
        setCollapsed(next);
        void saveSidebarFn({ data: { collapsed: next } }).catch(() => {});
    };
    return (
        <SignedIn
            initial={session}
            pageSession={pageSession}
            appName={name}
            environment={environment}
            collapsed={collapsed}
            onCollapsedChange={onCollapsedChange}
        >
            <Outlet />
        </SignedIn>
    );
}
