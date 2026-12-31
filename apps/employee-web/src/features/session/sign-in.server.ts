/** The sign-in calls. The token goes into the cookie and never to the page (FS02, AB18). */
import { log, unwrap } from "@hris/web-core/server";
import { apiFor, readToken, writeSession } from "#/server/session";
import { currentSession, signOut } from "./session.server";
import type { SignInValues } from "./sign-in.schema";

export async function signIn(requestId: string, body: SignInValues) {
    const session = unwrap(await apiFor(requestId).POST("/auth/employee/sign-in", { body }));
    // An older session of this browser ends at the API first, so none stays behind (AB16).
    if (readToken()) {
        try {
            await signOut(requestId);
        } catch (cause) {
            // The sign-in goes on: the old session ends by itself, and the new one replaces its cookie.
            log("warn", "the older session did not end", { requestId, cause: (cause as Error).name });
        }
    }
    writeSession(session.token, session.idle_ends_at);
}

/** Whether this browser is signed in. The API says so (AC35, AC42). */
export const hasLiveSession = async (requestId: string) => (await currentSession(requestId)) !== null;
