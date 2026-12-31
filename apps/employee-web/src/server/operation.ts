import type { Operation } from "@hris/api-client";
import { createGuards } from "@hris/web-core/guards";
import { authorize } from "@hris/web-core/server";
import { createServerOnlyFn, getGlobalStartContext } from "@tanstack/react-start";
import { apiFor, readActor, readToken } from "./session";

type MeOperation = Extract<Operation, `${string} /me/${string}`>;
const session = createServerOnlyFn(() => ({ apiFor, readActor, readToken }));

/** The guard of a server function: a live session is enough for `/me/*` (FS01). */
export const { sessionOnly } = createGuards<MeOperation>(session);

/** The same check for a server route (a stream or a file), which has no function middleware. Call it first (FS01). */
export const requireSession = createServerOnlyFn(() =>
    authorize(session(), { requestId: getGlobalStartContext()?.requestId ?? crypto.randomUUID() }),
);
