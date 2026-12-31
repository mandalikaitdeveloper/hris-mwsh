import "@tanstack/react-start/server-only";
import type { ActiveContext } from "@hris/web-core/active-context";
import { createApi, hostCookie, unwrap } from "@hris/web-core/server";
import { getCookie, getRequestIP, setCookie } from "@tanstack/react-start/server";
import { env } from "./env";

/** The session cookie of ui.md → "Cookies of the web servers". Only this file knows its name (FS02). */
const SESSION = hostCookie("__Host-hris-employee-session");

/** The session has no fixed end. So the cookie ends at the idle end of the last answer (BR37). */
export const writeSession = (token: string, idleEndsAt: string) =>
    setCookie(SESSION.name, token, SESSION.options({ expires: new Date(idleEndsAt) }));
export const readToken = () => getCookie(SESSION.name) || undefined;
// A `__Host-` cookie goes away only with the same attributes.
export const clearSession = () => setCookie(SESSION.name, "", SESSION.options({ maxAge: 0 }));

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

/**
 * The session answer of this request. The API reads the session each time (ADR 0010). Each answer writes the cookie
 * again, so use this for every read of `/me/session`: else the cookie ends while the session still lives.
 */
export async function readSession(requestId: string, background = false) {
    const session = unwrap(await apiFor(requestId, undefined, background).GET("/me/session"));
    const token = readToken();
    if (token) writeSession(token, session.idle_ends_at);
    return session;
}

/** Who calls. `/me/*` has no key and no Company header: the session fixes both (S05). */
export async function readActor(requestId: string, _context?: ActiveContext, background = false) {
    const session = await readSession(requestId, background);
    return { account: { id: session.account_id, name: session.name }, permissions: [], references: [] };
}

/** The random state of a change from the HR app (ADR 0023). */
const SWITCH = hostCookie("__Host-hris-employee-switch");
const SWITCH_SECONDS = 2 * 60;

export const writeSwitchState = (state: string) =>
    setCookie(SWITCH.name, state, SWITCH.options({ maxAge: SWITCH_SECONDS }));
/** A state works once: the read removes it. */
export function takeSwitchState() {
    const state = getCookie(SWITCH.name) || undefined;
    setCookie(SWITCH.name, "", SWITCH.options({ maxAge: 0 }));
    return state;
}
