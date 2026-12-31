import { requestScope } from "@hris/web-core/request-scope";
import { createServerFn } from "@tanstack/react-start";
import { clearChallenge } from "#/server/session";
import { codeRequest, signInForm } from "./sign-in.schema";
import { readSession } from "./current-session.server";
import { finishWithCode, signIn, signInState } from "./sign-in.server";

// public: it runs before a session exists. It returns only the next step.
export const signInFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(signInForm)
    .handler(({ data, context }) => signIn(context.requestId, data));

// public: it runs before a session exists. The challenge comes from its cookie.
export const finishWithCodeFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .validator(codeRequest)
    .handler(({ data, context }) => finishWithCode(context.requestId, data));

// public: it only removes the own started sign-in of this browser.
export const startOverFn = createServerFn({ method: "POST" })
    .middleware([requestScope])
    .handler(() => {
        clearChallenge();
    });

// public: it reads the own cookies and returns no value of them.
export const signInStateFn = createServerFn()
    .middleware([requestScope])
    .handler(() => signInState());

// public: the guard of the sign-in pages. It answers yes or no.
export const liveSessionFn = createServerFn()
    .middleware([requestScope])
    .handler(async ({ context }) => Boolean(await readSession(context.requestId)));
