import { createFileRoute, Outlet } from "@tanstack/react-router";

/** The frame of the signed-in pages. T9 adds the session guard, the sidebar, and the end of a session. */
export const Route = createFileRoute("/(app)")({
    component: SignedInLayout,
});

function SignedInLayout() {
    return (
        <main className="p-4 md:p-6">
            <Outlet />
        </main>
    );
}
