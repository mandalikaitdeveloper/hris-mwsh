import "@tanstack/react-start/server-only";
import type { ActiveContext } from "@hris/web-core/active-context";
import { createApi, unwrap } from "@hris/web-core/server";
import { deleteCookie, getCookie, getRequestIP, setCookie } from "@tanstack/react-start/server";
import { env } from "./env";

const NAME = "__Host-hris-hr-session";
/** `__Host-` needs secure, path "/", and no domain (FS02). Chromium and Firefox accept it on http://localhost. */
const OPTIONS = { httpOnly: true, secure: true, sameSite: "lax", path: "/" } as const;

export const writeSession = (token: string, expiresAt: string) =>
    setCookie(NAME, token, { ...OPTIONS, expires: new Date(expiresAt) });
export const clearSession = () => deleteCookie(NAME, OPTIONS);
export const readToken = () => getCookie(NAME) || undefined;

/** The API client of this request. Behind a proxy, read `docs/conventions/operations.md` before `xForwardedFor`. */
export const apiFor = (requestId: string, context?: ActiveContext, background = false) =>
    createApi({
        baseUrl: env.API_URL,
        webServerSecret: env.WEB_SERVER_SECRET,
        requestId,
        token: readToken(),
        clientIp: getRequestIP(),
        context,
        background,
    });

/** Who calls, with the rights for this active context. The API reads the session on each request (ADR 0010). */
export const readActor = async (requestId: string, context?: ActiveContext, background = false) =>
    unwrap(await apiFor(requestId, context, background).GET("/hr/session"));
