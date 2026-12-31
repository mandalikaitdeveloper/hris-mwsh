import type { paths } from "@hris/api-client";
import createClient from "openapi-fetch";
import type { ActiveContext } from "../active-context";
import { appError } from "./api-error";
import { log } from "./log";

/** Longer than the 30 s of the API, so its clear answer arrives first (`docs/conventions/operations.md` → Time limits). */
const TIMEOUT_MS = 35_000;

type Options = {
    baseUrl: string;
    /** Proves to the API that the client IP comes from our own web server (S15). */
    webServerSecret: string;
    requestId: string;
    token?: string;
    clientIp?: string;
    context?: ActiveContext;
    /** A read that no person asked for. It must not move the idle end of the session (S31). */
    background?: boolean;
};

/** One client per request: it holds the token of one person and one active context (FA07). */
export function createApi({ baseUrl, webServerSecret, requestId, token, clientIp, context, background }: Options) {
    const headers: Record<string, string> = { "X-Request-Id": requestId, "X-Web-Server-Secret": webServerSecret };
    if (token) headers.Authorization = `Bearer ${token}`;
    if (clientIp) headers["X-Client-Ip"] = clientIp;
    if (background) headers["X-Background-Read"] = "true";
    if (context?.kind === "company") headers["X-Company-Id"] = context.companyId;
    return createClient<paths>({
        baseUrl,
        headers,
        fetch: (request) =>
            fetch(new Request(request, { signal: AbortSignal.timeout(TIMEOUT_MS) })).catch((cause: unknown) => {
                // Only the class of the failure: its message can hold an address or a header (FS06, S03).
                log("error", "the API did not answer", { requestId, cause: (cause as Error).name });
                throw appError(503, "unavailable", requestId);
            }),
    });
}

export type Api = ReturnType<typeof createApi>;
