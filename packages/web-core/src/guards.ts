import type { Operation } from "@hris/api-client";
import { createMiddleware } from "@tanstack/react-start";
import { type ActiveContext, activeContext } from "./active-context";
import { requestScope } from "./request-scope";
import { authorize, type SessionPort } from "./server/index";

/**
 * The guards of server functions (FS01). `Allowed` limits an app to its own route group. `session` is a
 * `createServerOnlyFn`, so the browser build of the app keeps no session code.
 */
export function createGuards<Allowed extends Operation>(session: () => SessionPort) {
    /** For `/hr/*`. It names the operation, never a key (FS12), and requires `context` in the input. */
    const operation = (name: Allowed) =>
        createMiddleware({ type: "function" })
            .middleware([requestScope])
            .validator((data: { context: ActiveContext; background?: boolean }) => ({
                ...data, // the validator of the server function reads the rest
                context: activeContext.parse(data?.context),
            }))
            .server(async ({ next, data, context: { requestId } }) =>
                next({
                    context: await authorize(session(), {
                        requestId,
                        context: data.context,
                        operation: name,
                        background: data.background === true,
                    }),
                }),
            );

    /**
     * The guard of an upload, whose input is a `FormData`: the field `context` holds the active context as JSON. It has
     * no validator, so the form passes on as it is, and the validator of the server function reads the rest.
     */
    const uploadOperation = (name: Allowed) =>
        createMiddleware({ type: "function" })
            .middleware([requestScope])
            .server(async ({ next, data, context: { requestId } }) => {
                // reason: without a validator the type of the input is unknown here
                const sent = (data as unknown as FormData).get("context");
                return next({
                    context: await authorize(session(), {
                        requestId,
                        context: activeContext.parse(JSON.parse(String(sent))),
                        operation: name,
                    }),
                });
            });

    /** For `/me/*`: the API takes the person and the Company from the session (S05). */
    const sessionOnly = createMiddleware({ type: "function" })
        .middleware([requestScope])
        .server(async ({ next, context: { requestId } }) =>
            next({ context: await authorize(session(), { requestId }) }),
        );

    return { operation, sessionOnly, uploadOperation };
}
