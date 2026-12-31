/**
 * The context that the shell shows (DS-HR01). A page with a context takes it from the URL (DS-HR03). A page without
 * one, such as `/recovery-codes`, keeps the last one of this tab. A direct load of such a page has none, so it shows
 * what the start page would open. An address of a Company that the Account may not use shows none: the last one beside
 * that address would mislead. Nothing but the shell reads this: no request and no link to home uses it.
 */
import { useQuery } from "@tanstack/react-query";
import { useParams, useRouterState } from "@tanstack/react-router";
import { useState } from "react";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { startContextQueries } from "#/features/session/current-session.queries";

export const GROUP = "group";

export function useShownContext(session: CurrentSession) {
    const { companyId } = useParams({ strict: false }) as { companyId?: string }; // reason: any route of the layout
    const inGroup = useRouterState({ select: ({ location }) => location.pathname === "/group" });
    const active = inGroup ? GROUP : session.companies.find(({ id }) => id === companyId)?.id;

    const unknown = companyId !== undefined && !active;

    const [last, setLast] = useState(active);
    if (active && active !== last) setLast(active);

    const start = useQuery({ ...startContextQueries.current(), enabled: !active && !last && !unknown });
    const context = start.data?.signedIn ? start.data.context : undefined;
    const opened = context?.kind === "group" ? GROUP : context?.companyId;

    const value = unknown ? undefined : (active ?? last ?? opened);
    const name = value === GROUP ? SHELL_TEXT.group : session.companies.find(({ id }) => id === value)?.name;
    return { active, unknown, shown: value && name ? { value, name } : undefined };
}
