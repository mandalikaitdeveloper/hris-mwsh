/** UX only: the API checks the Company and the key again on every call (FS01, ADR 0008). */
import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { useMutation } from "@tanstack/react-query";
import { type ReactNode, useEffect } from "react";
import { rememberContextFn } from "#/features/session/start.functions";
import { canAny, type Operations } from "./navigation";
import { NotFoundPage, RouteError } from "./route-states";
import { useSession } from "./session-context";
import { useRights } from "./use-rights";

/**
 * The next sign-in opens this context (BR34). A write, not a read (FT05): a lost one only costs that convenience. The
 * writes of one scope run one after another, so the answer of an earlier visit cannot arrive last and win.
 */
function useRemember(context: ActiveContext, allowed: boolean) {
    const { mutate } = useMutation({
        mutationFn: (next: ActiveContext) => rememberContextFn({ data: { context: next } }),
        scope: { id: "last-context" },
    });
    const key = context.kind === "company" ? context.companyId : "group";
    useEffect(() => {
        if (!allowed) return;
        mutate(key === "group" ? group : company(key));
    }, [key, allowed, mutate]);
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
    return allowed ? children : <RefusedPage />;
}

type OperationGateProps = {
    context: ActiveContext;
    /** The operation that fills the page, or each one that fills a part of it. */
    operation: Operations;
    children: ReactNode;
};

/** A page without its right shows the no-permission page, not an error of its data (DS-M08). */
export function OperationGate({ context, operation, children }: OperationGateProps) {
    const { rights, error } = useRights(context);
    if (rights) return canAny(rights, operation) ? children : <RefusedPage />;
    return error ? <RouteError error={error} /> : null;
}

function RefusedPage() {
    const refused = { status: 403, code: "permission_denied", message: ERROR_TEXT.permission_denied };
    return <RouteError error={new AppError({ ...refused, details: [], requestId: "" })} />;
}
