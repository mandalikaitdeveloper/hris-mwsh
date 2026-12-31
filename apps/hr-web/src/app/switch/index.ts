import { makeSwitchState } from "@hris/web-core/server";
import { createFileRoute } from "@tanstack/react-router";
import { env } from "#/server/env";
import { writeSwitchState } from "#/server/session";

/**
 * Step 1 of the change (ADR 0023). The button of the other app opens this address. A server route, because the answer
 * must be a redirect to another origin with a cookie.
 */
export const Route = createFileRoute("/switch/")({
    server: {
        handlers: {
            // public: it runs before a session exists. It calls nothing and changes only its own cookie.
            GET: () => {
                const state = makeSwitchState();
                writeSwitchState(state);
                const address = new URL("/switch/send", env.EMPLOYEE_APP_URL);
                return new Response(null, { status: 303, headers: { Location: `${address.href}#${state}` } });
            },
        },
    },
});
