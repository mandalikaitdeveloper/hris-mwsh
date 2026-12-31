import { createFileRoute, getRouteApi, Outlet } from "@tanstack/react-router";
import { SignInCard } from "#/components/layout/sign-in-card";

/** The sign-in card of DESIGN.md → Layout: one centered column, with the brand of the deployment above (AC57). */
export const Route = createFileRoute("/(auth)")({
    component: AuthLayout,
});

const root = getRouteApi("__root__");

function AuthLayout() {
    const { name } = root.useLoaderData();
    return (
        <SignInCard>
            <div className="flex items-center justify-center gap-3">
                <img src="/bff/icon/192" alt="" width={40} height={40} className="size-10" />
                <p className="text-lg font-semibold">{name}</p>
            </div>
            <Outlet />
        </SignInCard>
    );
}
