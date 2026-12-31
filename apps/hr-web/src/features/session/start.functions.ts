import { requestScope } from "@hris/web-core/request-scope";
import { unwrap } from "@hris/web-core/server";
import { startContext } from "@hris/web-core/start-context";
import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";
import { operation } from "#/server/operation";
import { readCompanyChoice, readSidebarCollapsed, writeCompanyChoice, writeSidebar } from "#/server/session";
import { readSession } from "./current-session.server";

// public: it answers only where to go, and "not signed in" when there is no session (BR34).
export const startFn = createServerFn()
    .middleware([requestScope])
    .handler(async ({ context }) => {
        const session = await readSession(context.requestId);
        if (!session) return { signedIn: false as const };
        const { companies, group_keys } = session;
        return {
            signedIn: true as const,
            context: startContext({ companies, group_keys, last: readCompanyChoice() }),
        };
    });

/** After a visit: the next sign-in opens this context again (BR34). It writes only what `companies` holds (AC48). */
export const rememberContextFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/session")])
    .handler(async ({ data, context }) => {
        const session = unwrap(await context.api.GET("/hr/session"));
        if (data.context.kind === "group") {
            if (session.group_keys.length > 0) writeCompanyChoice("group");
            return;
        }
        const { companyId } = data.context;
        if (session.companies.some(({ id }) => id === companyId)) writeCompanyChoice(companyId);
    });

// public: a layout preference of this browser. It holds nothing about a person.
export const sidebarFn = createServerFn()
    .middleware([requestScope])
    .handler(() => ({ collapsed: readSidebarCollapsed() }));

// public: the same preference. The CSRF check of `start.ts` still applies.
export const saveSidebarFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(z.object({ collapsed: z.boolean() }))
    .handler(({ data }) => {
        writeSidebar(data.collapsed);
    });
