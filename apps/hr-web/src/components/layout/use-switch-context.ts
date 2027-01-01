import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate, useRouterState } from "@tanstack/react-router";
import { useRef } from "react";
import { contextRightsQueries } from "#/features/session/context-rights.queries";
import { entryAt, switchAddress } from "./navigation";
import { useSession } from "./session-context";
import { groupRights } from "./use-rights";
import { GROUP } from "./use-shown-context";

/** A switch is a navigation (DS-HR03). It keeps the screen and drops the id, the filters, and the cursor (DS-HR04). */
export function useSwitchContext(current: ActiveContext | undefined) {
    const session = useSession();
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    const path = useRouterState({ select: ({ location }) => location.pathname });
    const last = useRef(0);

    const rightsOf = async (context: ActiveContext) => {
        if (context.kind === "group") return groupRights(session);
        // Without an answer the start page opens, and it shows its own error.
        return queryClient.query(contextRightsQueries.of(context)).catch(() => undefined);
    };
    return async (value: string) => {
        const mine = ++last.current;
        const target = value === GROUP ? group : company(value);
        const to = await switchAddress(current && entryAt(current, path), target, rightsOf);
        // The person chose again while the rights loaded: the later choice wins.
        if (mine === last.current) await navigate({ to });
    };
}
