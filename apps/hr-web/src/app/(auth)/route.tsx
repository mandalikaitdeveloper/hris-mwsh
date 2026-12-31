import { createFileRoute, Outlet } from "@tanstack/react-router";

/** The sign-in card of DESIGN.md → Layout: one centered column, at most 420px wide. */
export const Route = createFileRoute("/(auth)")({
    component: AuthLayout,
});

function AuthLayout() {
    return (
        <main className="grid min-h-dvh place-items-center p-4">
            <div className="flex w-full max-w-md flex-col gap-4 rounded-md border border-border bg-card p-6">
                <Outlet />
            </div>
        </main>
    );
}
