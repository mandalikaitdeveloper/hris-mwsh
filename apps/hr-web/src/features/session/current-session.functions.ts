import { requestScope } from "@hris/web-core/request-scope";
import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";
import { env } from "#/server/env";
import { readSession } from "./current-session.server";

const input = z.object({ background: z.boolean() });

// public: `null` means "not signed in". For the layout guard, the shell, and the watch of the session end (FS01).
export const currentSessionFn = createServerFn()
    .middleware([requestScope])
    .validator(input)
    .handler(async ({ data, context }) => {
        const session = await readSession(context.requestId, data.background);
        if (!session) return null;
        const { account_id, name, username, companies, expires_at, idle_ends_at } = session;
        const { group_keys, group_references, group_name } = session;
        return {
            account_id,
            name,
            username,
            companies,
            group_keys,
            group_references,
            group_name,
            expires_at,
            idle_ends_at,
            // The page measures its own clock against this one (BR37).
            server_now: new Date().toISOString(),
            // The address comes from the environment, never from a request (ADR 0023).
            employee_app_url: session.employee_app_open ? new URL("/switch", env.EMPLOYEE_APP_URL).href : null,
        };
    });

export type CurrentSession = NonNullable<Awaited<ReturnType<typeof currentSessionFn>>>;
