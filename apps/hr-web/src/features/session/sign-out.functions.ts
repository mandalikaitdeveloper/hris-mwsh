import { requestScope } from "@hris/web-core/request-scope";
import { unwrap } from "@hris/web-core/server";
import { createServerFn } from "@tanstack/react-start";
import { apiFor, clearSession, readToken } from "#/server/session";

// public: a dead session must sign out too. The cookie goes away also when the API fails. The device cookie and the
// cookie of the last Company stay (BR36).
export const signOutFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .handler(async ({ context }) => {
        try {
            if (readToken()) unwrap(await apiFor(context.requestId).POST("/auth/sign-out"));
        } finally {
            clearSession();
        }
    });
