import type { Operation } from "@hris/api-client";
import type { ActiveContext } from "@hris/web-core/active-context";
import { createGuards } from "@hris/web-core/guards";
import { authorize } from "@hris/web-core/server";
import { createServerOnlyFn, getGlobalStartContext } from "@tanstack/react-start";
import { apiFor, readActor, readToken } from "./session";

type HrOperation = Extract<Operation, `${string} /hr/${string}`>;
const session = createServerOnlyFn(() => ({ apiFor, readActor, readToken }));

/** The guards of a server function. */
export const { operation, sessionOnly, uploadOperation } = createGuards<HrOperation>(session);

/** The same check for a server route (a stream or a file), which has no function middleware. Call it first (FS01). */
export const requireOperation = createServerOnlyFn((name: HrOperation, context: ActiveContext) =>
    authorize(session(), {
        requestId: getGlobalStartContext()?.requestId ?? crypto.randomUUID(),
        context,
        operation: name,
    }),
);
