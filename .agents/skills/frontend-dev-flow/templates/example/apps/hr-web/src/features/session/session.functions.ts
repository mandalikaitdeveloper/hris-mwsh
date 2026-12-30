import { AppError } from "@hris/web-core/app-error";
import { requestScope } from "@hris/web-core/request-scope";
import { unwrap } from "@hris/web-core/server";
import { createServerFn } from "@tanstack/react-start";
import { apiFor, clearSession, readActor, readToken, writeSession } from "#/server/session";
import { signInForm } from "./session.schema";

// public: it runs before a session exists. It returns no token (FS02).
export const signInFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(signInForm)
    .handler(async ({ data, context }) => {
        const body = { ...data, audience: "hr" as const };
        const session = unwrap(await apiFor(context.requestId).POST("/auth/sign-in", { body }));
        writeSession(session.token, session.expires_at);
    });

// public: a dead session must sign out too. The cookie goes away also when the API fails.
export const signOutFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .handler(async ({ context }) => {
        try {
            if (readToken()) unwrap(await apiFor(context.requestId).POST("/auth/sign-out"));
        } finally {
            clearSession();
        }
    });

// public: `null` means "not signed in". For the layout guard and the navigation only (FS01).
export const currentSessionFn = createServerFn()
    .middleware([requestScope])
    .handler(async ({ context }) => {
        if (!readToken()) return null;
        try {
            const { account, permissions, references, companies } = await readActor(context.requestId);
            return { account: { id: account.id, name: account.name }, permissions, references, companies };
        } catch (cause) {
            if (!(cause instanceof AppError) || cause.status !== 401) throw cause;
            clearSession();
            return null;
        }
    });
