import "./zod-jitless"; // first: the upload functions below make schemas
import { appErrorAdapter } from "@hris/web-core/app-error";
import { errorBoundary, requestScope } from "@hris/web-core/request-scope";
import { BUILD_HEADER, createServerFnFetch } from "@hris/web-core/server-fn-fetch";
import { createCsrfMiddleware, createMiddleware, createStart } from "@tanstack/react-start";
import { setResponseHeaders } from "@tanstack/react-start/server";
import { uploadGroupImportFn, uploadImportFn } from "#/features/location/import/import.functions";
import { appBuild } from "#/lib/app-build";
import { env } from "#/server/env";

const BODY_LIMIT = 64 * 1024;

/** The only paths that may send more: the upload server functions, each by its `url`. `server.ts` still limits them. */
const UPLOAD_PATHS: readonly string[] = [uploadImportFn.url, uploadGroupImportFn.url];

/**
 * The server entry (`server.ts`) lets a body pass up to the size of an upload, so every other path stops here (S06). A
 * body without a `Content-Length` has no size to check. A `Transfer-Encoding` overrides the length, so it counts as none.
 */
export function refusesBody(request: Request, uploadPaths = UPLOAD_PATHS) {
    if (uploadPaths.includes(new URL(request.url).pathname)) return false;
    const length = request.headers.get("content-length");
    if (length !== null && Number(length) > BODY_LIMIT) return true;
    return request.body !== null && (length === null || request.headers.has("transfer-encoding"));
}

/** First in the chain: a refused body is never read. */
const bodyLimit = createMiddleware().server(({ next, request }) =>
    refusesBody(request) ? new Response("Payload Too Large", { status: 413 }) : next(),
);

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
    requestMiddleware: [bodyLimit, requestScope, securityHeaders, sameOrigin],
    functionMiddleware: [errorBoundary],
    serverFns: { fetch: createServerFnFetch(appBuild) },
}));
