import { log, unwrap } from "@hris/web-core/server";
import { apiFor, clearSession, readToken } from "#/server/session";

/**
 * An older session of this browser ends at the API, so none stays behind, and no sign-in page sends the next person
 * into it (AB16). A failed end does not stop the caller: the old session ends by itself, and the cookie always goes.
 */
export async function endOlderSession(requestId: string) {
    if (!readToken()) return;
    try {
        unwrap(await apiFor(requestId).POST("/auth/sign-out"));
    } catch {
        log("warn", "the older session did not end", { requestId });
    } finally {
        clearSession();
    }
}
