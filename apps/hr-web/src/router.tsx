import "./zod-jitless"; // first, before any schema
import { createQueryClient } from "@hris/web-core/query-client";
import { createRouter } from "@tanstack/react-router";
import { setupRouterSsrQueryIntegration } from "@tanstack/react-router-ssr-query";
import { createIsomorphicFn, getGlobalStartContext } from "@tanstack/react-start";
import { createPageSession } from "#/components/layout/page-session";
import { NotFoundPage, RouteError } from "#/components/layout/route-states";
import { routeTree } from "./routeTree.gen";

const cspNonce = createIsomorphicFn()
    .server(() => getGlobalStartContext()?.nonce)
    .client(() => undefined);

export function getRouter() {
    // The first 401 of any read ends the session of this page, once (BR25).
    const queryClient = createQueryClient(() => pageSession.end("ended"));
    const pageSession = createPageSession(queryClient);
    const router = createRouter({
        routeTree,
        context: { queryClient, pageSession },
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
