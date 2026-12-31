import { requestScope } from "@hris/web-core/request-scope";
import { sameSwitchState, unwrap } from "@hris/web-core/server";
import { switchFragment } from "@hris/web-core/switch-fragment";
import { createServerFn } from "@tanstack/react-start";
import { env } from "#/server/env";
import { sessionOnly } from "#/server/operation";
import { apiFor, takeSwitchState, writeChallenge } from "#/server/session";
import { endOlderSession } from "./older-session.server";
import { switchReceive, switchSend } from "./switch.schema";

// The key of the own session (`x-permission: session`). The answer is the one that needs it, so it holds nothing else.
export const sendSwitchFn = createServerFn({ method: "POST" })
    .middleware([sessionOnly])
    .validator(switchSend)
    .handler(async ({ data, context }) => {
        const { key } = unwrap(await context.api.POST("/hr/session/handoff"));
        const address = new URL("/switch/receive", env.EMPLOYEE_APP_URL);
        return { address: address.href + switchFragment(key, data.state) };
    });

// public: it runs before a session exists. The state of this browser guards it (ADR 0023), and it returns no secret.
export const receiveSwitchFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(switchReceive)
    .handler(async ({ data, context }) => {
        // Compare before the call: with a foreign state, the API never sees the key.
        if (!sameSwitchState(takeSwitchState(), data.state)) return null;
        const body = { key: data.key };
        const step = unwrap(await apiFor(context.requestId).POST("/auth/hr/handoff", { body }));
        await endOlderSession(context.requestId);
        writeChallenge({ challenge: step.challenge, next: step.next, needs_password: step.needs_password });
        return { next: step.next };
    });
