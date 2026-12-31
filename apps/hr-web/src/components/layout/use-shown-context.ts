/**
 * The context that the shell shows (DS-HR01). A page with a context takes it from the URL (DS-HR03). A page without
 * one, such as `/recovery-codes`, keeps the last one of this tab. A direct load of such a page has none, so it shows
 * what the start page would open. An address of a Company or of the Group mode that the Account may not use shows none:
 * the last one beside that address would mislead. Nothing but the shell reads this: no request and no link to home uses it.
 */
import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { useQuery } from "@tanstack/react-query";
import { useParams, useRouterState } from "@tanstack/react-router";
import { useState } from "react";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { startContextQueries } from "#/features/session/current-session.queries";

export const GROUP = "group";

export function useShownContext(session: CurrentSession) {
    const { companyId } = useParams({ strict: false }) as { companyId?: string }; // reason: any route of the layout
    const inGroup = useRouterState({ select: ({ location }) => location.pathname.split("/")[1] === GROUP });
    // In the Group mode an id in the address is the opened Company, not the context.
    const own = inGroup
        ? session.group_keys.length > 0 && GROUP
        : session.companies.find(({ id }) => id === companyId)?.id;
    const active = own || undefined;

    const unknown = (inGroup || companyId !== undefined) && !active;

    const [last, setLast] = useState(active);
    if (active && active !== last) setLast(active);

    const start = useQuery({ ...startContextQueries.current(), enabled: !active && !last && !unknown });
    const first = start.data?.signedIn ? start.data.context : undefined;
    const opened = first?.kind === "group" ? GROUP : first?.companyId;

    // BR1 of the module company: "Grup" while the Group has no name.
    const groupName = session.group_name ?? SHELL_TEXT.group;
    const value = unknown ? undefined : (active ?? last ?? opened);
    const name = value === GROUP ? groupName : session.companies.find(({ id }) => id === value)?.name;
    // Only this one goes into a link or a request.
    const context: ActiveContext | undefined = active === GROUP ? group : active ? company(active) : undefined;
    return { context, unknown, groupName, shown: value && name ? { value, name } : undefined };
}
