import { appErrorAdapter } from "@hris/web-core/app-error";
import { errorBoundary, requestScope } from "@hris/web-core/request-scope";
import { BUILD_HEADER, createServerFnFetch } from "@hris/web-core/server-fn-fetch";
import { createCsrfMiddleware, createMiddleware, createStart } from "@tanstack/react-start";
import { setResponseHeaders } from "@tanstack/react-start/server";
import { appBuild } from "#/lib/app-build";
import { env } from "#/server/env";

/** With an own `start.ts` the built-in CSRF check is off, so this list must hold it (FS07). */
const sameOrigin = createCsrfMiddleware({
    filter: ({ handlerType, request }) => handlerType === "serverFn" || !["GET", "HEAD"].includes(request.method),
});

const securityHeaders = createMiddleware().server(({ next }) => {
    const nonce = crypto.randomUUID();
    // `import.meta.env.DEV`: the dev server of Vite injects scripts without a nonce.
    const script = import.meta.env.DEV ? "'self' 'unsafe-inline' 'unsafe-eval'" : `'self' 'nonce-${nonce}'`;
    // The browser sends a logo straight to the bucket and reads it there (ADR 0024). Nothing else opens.
    const storage = env.FILE_STORAGE_ORIGIN;
    // The map reads its style, tiles, glyphs, and sprite from one origin. MapLibre shows `blob:` images and starts
    // its worker from this app (ADR 0029). Without the setting, the policy holds nothing of this.
    const map = env.MAP_STYLE_URL && new URL(env.MAP_STYLE_URL).origin;
    const images = ["'self' data:", storage, map && "blob:"].filter(Boolean).join(" ");
    const connections = [storage, map].filter(Boolean).join(" ");
    setResponseHeaders(
        new Headers({
            "Cache-Control": "no-store",
            "Content-Security-Policy": [
                "default-src 'self'",
                `script-src ${script}`,
                "style-src 'self' 'unsafe-inline'", // reason: Radix and Sonner insert style tags
                `img-src ${images}`,
                ...(connections ? [`connect-src 'self' ${connections}`] : []),
                ...(map ? ["worker-src 'self'"] : []),
                "object-src 'none'",
                "base-uri 'none'",
                "form-action 'self'",
                "frame-ancestors 'none'",
            ].join("; "),
            "Cross-Origin-Opener-Policy": "same-origin",
            // The app reads the position of the own device for a Location (BR29). No other origin may.
            "Permissions-Policy": "camera=(), geolocation=(self), microphone=()",
            "Referrer-Policy": "no-referrer",
            "X-Content-Type-Options": "nosniff",
            [BUILD_HEADER]: appBuild(),
        }),
    );
    return next({ context: { nonce } });
});

export const startInstance = createStart(() => ({
    serializationAdapters: [appErrorAdapter],
    requestMiddleware: [requestScope, securityHeaders, sameOrigin],
    functionMiddleware: [errorBoundary],
    serverFns: { fetch: createServerFnFetch(appBuild) },
}));
