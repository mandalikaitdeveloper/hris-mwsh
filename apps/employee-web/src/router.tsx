import { createRouter } from "@tanstack/react-router";
import { setupRouterSsrQueryIntegration } from "@tanstack/react-router-ssr-query";
import { createIsomorphicFn, getGlobalStartContext } from "@tanstack/react-start";
import { z } from "zod";
import { NotFoundPage, RouteError } from "#/components/layout/route-states";
import { createRouterContext } from "#/lib/router-context";
import { routeTree } from "./routeTree.gen";

z.config({ jitless: true }); // the CSP has no 'unsafe-eval'

const cspNonce = createIsomorphicFn()
    .server(() => getGlobalStartContext()?.nonce)
    .client(() => undefined);

export function getRouter() {
    const context = createRouterContext();
    const router = createRouter({
        routeTree,
        context,
        ssr: { nonce: cspNonce() },
        scrollRestoration: true,
        defaultPreload: "intent",
        defaultPreloadStaleTime: 0, // Query owns the freshness
        defaultErrorComponent: RouteError,
        defaultNotFoundComponent: NotFoundPage,
    });
    setupRouterSsrQueryIntegration({ router, queryClient: context.queryClient });
    return router;
}
