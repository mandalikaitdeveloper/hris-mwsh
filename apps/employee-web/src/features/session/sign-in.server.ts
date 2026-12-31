/** The sign-in calls. The token goes into the cookie and never to the page (FS02, AB18). */
import { unwrap } from "@hris/web-core/server";
import { apiFor, writeSession } from "#/server/session";
import { currentSession, endOlderSession } from "./session.server";
import type { SignInValues } from "./sign-in.schema";

export async function signIn(requestId: string, body: SignInValues) {
    const session = unwrap(await apiFor(requestId).POST("/auth/employee/sign-in", { body }));
    // Only after the API gave a session: a refused password ends nobody's session.
    await endOlderSession(requestId);
    writeSession(session.token, session.idle_ends_at);
}

/** Whether this browser is signed in. The API says so (AC35, AC42). */
export const hasLiveSession = async (requestId: string) => (await currentSession(requestId)) !== null;
