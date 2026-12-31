/** UX only: the API checks the Company and the key again on every call (FS01, ADR 0008). */
import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { type ReactNode, useEffect } from "react";
import { rememberContextFn } from "#/features/session/start.functions";
import { NotFoundPage, RouteError } from "./route-states";
import { useSession } from "./session-context";

// Browser only: an effect starts each write. It holds no data of a person (FA07).
let lastWrite: AbortController | undefined;

/**
 * A write, not a read (FT05). A lost one only costs the convenience of the next sign-in. A later visit cancels the
 * earlier write: its cookie must not arrive last and win (BR34).
 */
function remember(context: ActiveContext) {
    lastWrite?.abort();
    lastWrite = new AbortController();
    void rememberContextFn({ data: { context }, signal: lastWrite.signal }).catch(() => {});
}

/** The next sign-in opens this context (BR34). */
function useRemember(context: ActiveContext, allowed: boolean) {
    const key = context.kind === "company" ? context.companyId : "group";
    useEffect(() => {
        if (!allowed) return;
        remember(key === "group" ? group : company(key));
    }, [key, allowed]);
}

/** A Company of somebody else and an unknown one look the same (DS-HR06). */
export function CompanyGate({ companyId, children }: { companyId: string; children: ReactNode }) {
    const allowed = useSession().companies.some(({ id }) => id === companyId);
    useRemember(company(companyId), allowed);
    return allowed ? children : <NotFoundPage />;
}

export function GroupGate({ children }: { children: ReactNode }) {
    const allowed = useSession().group_keys.length > 0;
    useRemember(group, allowed);
    if (allowed) return children;
    const refused = { status: 403, code: "permission_denied", message: ERROR_TEXT.permission_denied };
    return <RouteError error={new AppError({ ...refused, details: [], requestId: "" })} />;
}
