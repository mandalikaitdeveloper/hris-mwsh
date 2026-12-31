import "@tanstack/react-start/server-only";
import { AppError } from "@hris/web-core/app-error";
import { unwrap } from "@hris/web-core/server";
import { apiFor, clearSession, readToken } from "#/server/session";

/**
 * The session answer of the API, or `null` when nobody is signed in. A dead cookie goes away here, so the sign-in page
 * stays and no loop follows (AC35).
 */
export async function readSession(requestId: string, background = false) {
    if (!readToken()) return null;
    try {
        return unwrap(await apiFor(requestId, undefined, background).GET("/hr/session"));
    } catch (cause) {
        if (!(cause instanceof AppError) || cause.status !== 401) throw cause;
        clearSession();
        return null;
    }
}
