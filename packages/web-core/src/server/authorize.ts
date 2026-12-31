import type { Operation } from "@hris/api-client";
import type { ActiveContext } from "../active-context";
import { can, type Rights } from "../rights";
import type { Api } from "./api";
import { appError } from "./api-error";

export type Actor = Rights & { account: { id: string; name: string } };

/** What an app tells the guards about its own session. Each app owns its cookie (ADR 0010). */
export type SessionPort = {
    readToken: () => string | undefined;
    apiFor: (requestId: string, context?: ActiveContext, background?: boolean) => Api;
    readActor: (requestId: string, context?: ActiveContext, background?: boolean) => Promise<Actor>;
};
type Request = { requestId: string; context?: ActiveContext; operation?: Operation; background?: boolean };

/** Session first, then the right for the active context. Without `operation` the session is enough (`/me/*`). */
export async function authorize(session: SessionPort, { requestId, context, operation, background }: Request) {
    const token = session.readToken();
    if (!token) throw appError(401, "unauthenticated", requestId);
    const actor = await session.readActor(requestId, context, background);
    if (operation && !can(actor, operation)) throw appError(403, "permission_denied", requestId);
    return { actor, token, requestId, api: session.apiFor(requestId, context, background) };
}
