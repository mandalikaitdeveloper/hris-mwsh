import "@tanstack/react-start/server-only";
import type { ActiveContext } from "@hris/web-core/active-context";
import { createApi, hostCookie, unwrap } from "@hris/web-core/server";
import { getCookie, getRequestIP, setCookie } from "@tanstack/react-start/server";
import { z } from "zod";
import { env } from "./env";

/** The cookies of ui.md → "Cookies of the web servers". Only this file knows their names (FS02). */
const SESSION = hostCookie("__Host-hris-hr-session");
const CHALLENGE = hostCookie("__Host-hris-hr-challenge");
const DEVICE = hostCookie("__Host-hris-hr-device");
const COMPANY = hostCookie("__Host-hris-hr-company");

const CHALLENGE_SECONDS = 10 * 60;
const DEVICE_SECONDS = 30 * 86_400;
const COMPANY_SECONDS = 180 * 86_400;

type Cookie = ReturnType<typeof hostCookie>;
const write = ({ name, options }: Cookie, value: string, end?: { expires?: Date; maxAge?: number }) =>
    setCookie(name, value, options(end));
// A `__Host-` cookie goes away only with the same attributes.
const remove = (cookie: Cookie) => write(cookie, "", { maxAge: 0 });
const read = ({ name }: Cookie) => getCookie(name) || undefined;

export const writeSession = (token: string, expiresAt: string | null) =>
    write(SESSION, token, expiresAt ? { expires: new Date(expiresAt) } : undefined);
export const readToken = () => read(SESSION);
export const clearSession = () => remove(SESSION);

/** A started sign-in (plan N3). The page never gets the challenge itself. */
const challengeValue = z.object({
    challenge: z.string().min(1).max(500),
    next: z.enum(["code", "setup"]),
    needs_password: z.boolean(),
});
export type Challenge = z.infer<typeof challengeValue>;

export const writeChallenge = (value: Challenge) =>
    write(CHALLENGE, JSON.stringify(value), { maxAge: CHALLENGE_SECONDS });
export const clearChallenge = () => remove(CHALLENGE);
export function readChallenge(): Challenge | undefined {
    try {
        return challengeValue.parse(JSON.parse(read(CHALLENGE) ?? ""));
    } catch {
        return undefined; // absent or changed by hand: the person starts again
    }
}

export const writeDevice = (token: string) => write(DEVICE, token, { maxAge: DEVICE_SECONDS });
export const readDevice = () => read(DEVICE);

/** The last Company, or `group`. A claim: the caller checks it against `companies` (AC48). */
const companyChoice = z.union([z.uuid(), z.literal("group")]);
export const writeCompanyChoice = (choice: string) => write(COMPANY, choice, { maxAge: COMPANY_SECONDS });
export const readCompanyChoice = () => companyChoice.safeParse(read(COMPANY)).data;

const SIDEBAR = hostCookie("__Host-hris-hr-sidebar");
/** The width of the sidebar. A cookie, so the server renders the right one (DESIGN.md → Shell of hr-web). */
export const writeSidebar = (collapsed: boolean) =>
    write(SIDEBAR, collapsed ? "collapsed" : "open", { maxAge: COMPANY_SECONDS });
export const readSidebarCollapsed = () => read(SIDEBAR) === "collapsed";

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
export async function readActor(requestId: string, context?: ActiveContext, background = false) {
    const session = unwrap(await apiFor(requestId, context, background).GET("/hr/session"));
    const rights = {
        company: { permissions: session.company_keys, references: session.references },
        group: { permissions: session.group_keys, references: session.group_references },
    };
    return {
        account: { id: session.account_id, name: session.name },
        ...(context ? rights[context.kind] : { permissions: [], references: [] }),
    };
}

const SWITCH = hostCookie("__Host-hris-hr-switch");
const SWITCH_SECONDS = 2 * 60;

export const writeSwitchState = (state: string) => write(SWITCH, state, { maxAge: SWITCH_SECONDS });
/** A state works once: the read removes it (ADR 0023). */
export function takeSwitchState() {
    const state = read(SWITCH);
    remove(SWITCH);
    return state;
}
