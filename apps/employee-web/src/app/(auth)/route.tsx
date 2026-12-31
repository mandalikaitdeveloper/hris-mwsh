import { createFileRoute, Outlet } from "@tanstack/react-router";
import { BrandCard } from "#/components/layout/sign-in-card";

/** The sign-in card of DESIGN.md → Layout: one centered column, with the brand of the deployment above (AC57). */
export const Route = createFileRoute("/(auth)")({
    component: AuthLayout,
});

function AuthLayout() {
    return (
        <BrandCard>
            <Outlet />
        </BrandCard>
    );
}
