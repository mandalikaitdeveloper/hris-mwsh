import { createMiddleware } from "@tanstack/react-start";
import { isNotFound, isRedirect } from "@tanstack/react-router";
import { AppError } from "./app-error";
import { appError, log } from "./server/index";

/** First request middleware of an app: one id for the logs of the web server and the API. */
export const requestScope = createMiddleware().server(({ next }) =>
    next({ context: { requestId: crypto.randomUUID() } }),
);

/** The last line of defense of every server function: an unknown error becomes the generic text (FS06). */
export const errorBoundary = createMiddleware({ type: "function" })
    .middleware([requestScope])
    .server(async ({ next, context: { requestId } }) => {
        try {
            return await next();
        } catch (cause) {
            if (cause instanceof AppError || isRedirect(cause) || isNotFound(cause)) throw cause;
            const stack = cause instanceof Error ? cause.stack : "not an Error";
            log("error", "unexpected error in a server function", { requestId, stack });
            throw appError(500, "internal", requestId);
        }
    });
