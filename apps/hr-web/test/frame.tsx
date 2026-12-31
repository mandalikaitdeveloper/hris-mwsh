import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
    createMemoryHistory,
    createRootRoute,
    createRoute,
    createRouter,
    Outlet,
    type RouterHistory,
    RouterProvider,
} from "@tanstack/react-router";
import { act, render } from "@testing-library/react";
import type { ReactNode } from "react";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { ACCOUNT, COMPANY, OTHER_COMPANY } from "./mock-api";

export const session = (over: Partial<CurrentSession> = {}): CurrentSession => ({
    account_id: ACCOUNT,
    name: "Sari Wulandari",
    username: "sari",
    companies: [
        { id: COMPANY, name: "PT Contoh Satu", logo_url: null },
        { id: OTHER_COMPANY, name: "PT Contoh Dua", logo_url: null },
    ],
    group_keys: [],
    group_references: [],
    group_name: null,
    employee_app_url: "http://localhost:3202/switch",
    expires_at: "2099-01-01T00:00:00Z",
    idle_ends_at: "2099-01-01T00:00:00Z",
    server_now: new Date().toISOString(),
    ...over,
});

/** A small router around a component, so that links and parameters are real. */
export async function renderAt(
    path: string,
    ui: () => ReactNode,
    queryClient = new QueryClient(),
    /** Only the history of the browser hears `beforeunload`. */
    history: RouterHistory = createMemoryHistory({ initialEntries: [path] }),
) {
    const root = createRootRoute({ component: Outlet });
    const paths = [
        "/",
        "/c/$companyId",
        "/c/$companyId/profile",
        "/c/$companyId/organization",
        "/c/$companyId/organization/roles/$roleId",
        "/group",
        "/group/companies",
        "/group/companies/$companyId",
        "/group/organization",
        "/group/organization/copy",
        "/group/organization/roles/$roleId",
        "/group/positions",
        "/group/roles",
        "/group/roles/$roleId",
        "/group/accounts",
        "/group/accounts/$accountId",
        "/c/$companyId/accounts",
        "/c/$companyId/accounts/$accountId",
        "/no-access",
        "/recovery-codes",
    ] as const;
    const routes = paths.map((at) => createRoute({ getParentRoute: () => root, path: at, component: ui }));
    const router = createRouter({
        routeTree: root.addChildren(routes),
        history,
    });
    await act(() => router.load());
    const view = render(
        <QueryClientProvider client={queryClient}>
            {/* reason: the app registers its own route tree as the type of the router */}
            <RouterProvider router={router as never} />
        </QueryClientProvider>,
    );
    return { router, queryClient, ...view };
}
