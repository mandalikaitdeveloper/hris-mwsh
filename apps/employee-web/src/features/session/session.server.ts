/** The session of this browser. The token stays on this side: in a cookie or toward the API (FS02, AB18). */
import { AppError } from "@hris/web-core/app-error";
import { unwrap } from "@hris/web-core/server";
import { env } from "#/server/env";
import { apiFor, clearSession, readSession, readToken } from "#/server/session";

/** What a signed-in page may know. `server_now` lets the page compare the ends with its own clock (plan N4). */
export type CurrentSession = {
    account_id: string;
    name: string;
    company_name: string;
    /** The change of the HR app. null when that app is not open to this person (BR35). */
    hr_app_href: string | null;
    expires_at: string | null;
    idle_ends_at: string;
    server_now: string;
};

/** null without a session. A dead cookie goes away here (AC35). */
export async function currentSession(requestId: string, background = false): Promise<CurrentSession | null> {
    if (!readToken()) return null;
    try {
        const session = await readSession(requestId, background);
        return {
            account_id: session.account_id,
            name: session.name,
            company_name: session.company_name,
            hr_app_href: session.hr_app_open ? new URL("/switch", env.HR_APP_URL).href : null,
            expires_at: session.expires_at ?? null,
            idle_ends_at: session.idle_ends_at,
            server_now: new Date().toISOString(),
        };
    } catch (cause) {
        if (!(cause instanceof AppError) || cause.status !== 401) throw cause;
        clearSession();
        return null;
    }
}

/** A dead session signs out too. The cookie goes away also when the API fails (FS14). */
export async function signOut(requestId: string) {
    try {
        if (readToken()) unwrap(await apiFor(requestId).POST("/auth/sign-out"));
    } finally {
        clearSession();
    }
}
