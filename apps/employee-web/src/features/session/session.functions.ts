import { requestScope } from "@hris/web-core/request-scope";
import { createServerFn } from "@tanstack/react-start";
import { z } from "zod";
import { currentSession, signOut } from "./session.server";

// public: `null` means "not signed in". For the layout guard and the watch of the session end only (FS01).
// Not `sessionOnly`: that guard sends no background mark, so a read would move the idle end (S31).
export const currentSessionFn = createServerFn()
    .middleware([requestScope])
    .validator(z.object({ background: z.boolean() }))
    .handler(({ data, context }) => currentSession(context.requestId, data.background));

// public: a dead session must sign out too.
export const signOutFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .handler(({ context }) => signOut(context.requestId));
