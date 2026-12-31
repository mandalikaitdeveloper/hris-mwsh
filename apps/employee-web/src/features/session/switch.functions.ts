import { requestScope } from "@hris/web-core/request-scope";
import { log, sameSwitchState, unwrap } from "@hris/web-core/server";
import { switchFragment } from "@hris/web-core/switch-fragment";
import { createServerFn } from "@tanstack/react-start";
import { env } from "#/server/env";
import { sessionOnly } from "#/server/operation";
import { apiFor, readToken, takeSwitchState, writeSession } from "#/server/session";
import { switchReceive, switchSend } from "./switch.schema";

// The key of the own session (`x-permission: session`). The answer is the one that needs it, so it holds nothing else.
export const sendSwitchFn = createServerFn({ method: "POST" })
    .middleware([sessionOnly])
    .validator(switchSend)
    .handler(async ({ data, context }) => {
        const { key } = unwrap(await context.api.POST("/me/session/handoff"));
        const address = new URL("/switch/receive", env.HR_APP_URL);
        return { address: address.href + switchFragment(key, data.state) };
    });

/**
 * The browser can hold a session already, maybe of another person. It ends at the API, so none stays behind (AB16). A
 * failed sign-out does not stop the change: the old session ends by itself, and the new one replaces its cookie.
 */
async function endOlderSession(requestId: string) {
    if (!readToken()) return;
    try {
        unwrap(await apiFor(requestId).POST("/auth/sign-out"));
    } catch {
        log("error", "the older session did not end at the API", { requestId });
    }
}

// public: it runs before a session exists. The state of this browser guards it (ADR 0023), and it returns no secret.
export const receiveSwitchFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(switchReceive)
    .handler(async ({ data, context }) => {
        // Compare before the call: with a foreign state, the API never sees the key.
        if (!sameSwitchState(takeSwitchState(), data.state)) return null;
        const body = { key: data.key };
        const session = unwrap(await apiFor(context.requestId).POST("/auth/employee/handoff", { body }));
        // Only after the API gave a session: a wrong link ends nobody's session.
        await endOlderSession(context.requestId);
        writeSession(session.token, session.idle_ends_at);
        return { signedIn: true };
    });
