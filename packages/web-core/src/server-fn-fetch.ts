import { webError } from "./app-error";

export const BUILD_HEADER = "X-App-Build";
export const NEW_BUILD_EVENT = "hris:new-build";

/**
 * The `fetch` of all server functions in the browser. A server function answers 200, also when it refuses. Every other
 * status comes from before it: the proxy, a restart, or a new release that no longer knows this function (FA15).
 */
export const createServerFnFetch =
    (build: () => string) =>
    async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
        const response = await fetch(input, init).catch((cause: unknown) => {
            throw init?.signal?.aborted ? cause : webError(0, "no_connection");
        });
        const serverBuild = response.headers.get(BUILD_HEADER);
        const outdated = serverBuild !== null && serverBuild !== build();
        if (outdated) window.dispatchEvent(new Event(NEW_BUILD_EVENT));
        // 404 is `notFound()` of Start. A raw answer is a file.
        if (response.ok || response.status === 404 || response.headers.has("x-tss-raw")) return response;
        if (outdated) throw webError(400, "app_outdated");
        // The server entry refuses a large body before the app runs, so no server function can name the reason (S06).
        if (response.status === 413) throw webError(413, "payload_too_large");
        if (response.status >= 502) throw webError(503, "unavailable");
        throw response.status >= 500 ? webError(500, "internal") : webError(response.status, "unknown");
    };
