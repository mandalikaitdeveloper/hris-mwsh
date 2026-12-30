import { createQueryClient } from "@hris/web-core/query-client";
import { createRouter } from "@tanstack/react-router";
import { setupRouterSsrQueryIntegration } from "@tanstack/react-router-ssr-query";
import { createIsomorphicFn, getGlobalStartContext } from "@tanstack/react-start";
import { z } from "zod";
import { NotFoundPage, RouteError } from "#/components/layout/route-states";
import { routeTree } from "./routeTree.gen";

z.config({ jitless: true }); // the CSP has no 'unsafe-eval'

const cspNonce = createIsomorphicFn()
    .server(() => getGlobalStartContext()?.nonce)
    .client(() => undefined);

export function getRouter() {
    const queryClient = createQueryClient(() => {
        queryClient.clear();
        const { href, pathname } = router.state.location;
        if (pathname !== "/login") void router.navigate({ to: "/login", search: { reason: "ended", redirect: href } });
    });
    const router = createRouter({
        routeTree,
        context: { queryClient },
        ssr: { nonce: cspNonce() },
        scrollRestoration: true,
        defaultPreload: "intent",
        defaultPreloadStaleTime: 0, // Query owns the freshness
        defaultErrorComponent: RouteError,
        defaultNotFoundComponent: NotFoundPage,
    });
    setupRouterSsrQueryIntegration({ router, queryClient });
    return router;
}
