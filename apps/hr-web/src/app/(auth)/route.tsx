import { createFileRoute, getRouteApi, Outlet, redirect } from "@tanstack/react-router";
import { CardPage } from "#/components/layout/card-page";
import { liveSessionFn } from "#/features/session/sign-in.functions";

/** The sign-in card of DESIGN.md → Layout: one centered column, at most 420px wide, with the logo above. */
export const Route = createFileRoute("/(auth)")({
    // A live session opens the start page instead (AC42). A dead cookie goes away and the page stays (AC35).
    beforeLoad: async () => {
        if (await liveSessionFn()) throw redirect({ to: "/" });
    },
    component: AuthLayout,
});

const root = getRouteApi("__root__");

function AuthLayout() {
    const { name } = root.useLoaderData();
    return (
        <CardPage>
            <div className="flex items-center justify-center gap-3">
                <img src="/bff/icon/192" alt="" width={40} height={40} className="size-10" />
                <p className="min-w-0 text-lg font-semibold">{name}</p>
            </div>
            <Outlet />
        </CardPage>
    );
}
