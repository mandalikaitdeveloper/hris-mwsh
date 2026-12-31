import { useParams, useRouterState } from "@tanstack/react-router";
import { Building2, Layers } from "lucide-react";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { useSession } from "./session-context";
import { GROUP } from "./use-shown-context";

/** Says the active context in words beside the title of a page (DS-HR05, DS-W08). */
export function ContextBadge() {
    const session = useSession();
    const { companyId } = useParams({ strict: false }) as { companyId?: string }; // reason: any route of the layout
    const inGroup = useRouterState({ select: ({ location }) => location.pathname.split("/")[1] === GROUP });
    const name = inGroup ? SHELL_TEXT.group : session.companies.find(({ id }) => id === companyId)?.name;
    const Icon = inGroup ? Layers : Building2;
    if (!name) return null;
    return (
        <span className="flex items-center gap-1.5 rounded-full border border-border bg-muted px-2 py-0.5 text-[0.6875rem] font-bold text-muted-foreground">
            <Icon aria-hidden className="size-4 shrink-0" />
            {name}
        </span>
    );
}
