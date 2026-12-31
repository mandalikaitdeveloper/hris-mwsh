import { requestScope } from "@hris/web-core/request-scope";
import { createServerFn } from "@tanstack/react-start";
import { signInForm } from "./sign-in.schema";
import { hasLiveSession, signIn } from "./sign-in.server";

// public: it runs before a session exists. It returns nothing.
export const signInFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(signInForm)
    .handler(({ data, context }) => signIn(context.requestId, data));

// public: the guard of the sign-in page. It answers yes or no.
export const liveSessionFn = createServerFn()
    .middleware([requestScope])
    .handler(({ context }) => hasLiveSession(context.requestId));
