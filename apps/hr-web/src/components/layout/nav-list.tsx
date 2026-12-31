import { Tooltip } from "@hris/ui/tooltip";
import type { ActiveContext } from "@hris/web-core/active-context";
import { Link } from "@tanstack/react-router";
import { House, type LucideIcon } from "lucide-react";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { addressOf, entriesOf, homeOf } from "./navigation";
import { useRights } from "./use-rights";

type ItemProps = { to: string; label: string; icon: LucideIcon; collapsed: boolean; exact?: boolean };

function NavItem({ to, label, icon: Icon, collapsed, exact = false }: ItemProps) {
    const item = (
        <Link
            to={to}
            activeOptions={{ exact }}
            activeProps={{
                className:
                    "bg-sidebar-accent/15 font-semibold text-sidebar-foreground shadow-[inset_2px_0_0_var(--sidebar-accent)] [&>svg]:text-sidebar-accent",
            }}
            inactiveProps={{
                className: "text-sidebar-muted hover:bg-sidebar-foreground/5 hover:text-sidebar-foreground",
            }}
            className="flex items-center gap-3 rounded-md px-3 py-2 text-[0.8125rem]"
        >
            <Icon aria-hidden className="size-4 shrink-0" />
            <span className={collapsed ? "sr-only" : undefined}>{label}</span>
        </Link>
    );
    if (!collapsed) return item;
    return (
        <Tooltip label={label} side="right">
            {item}
        </Tooltip>
    );
}

/** The menu of the context in the address. Without one, `/` chooses it. */
export function NavList({ context, collapsed }: { context: ActiveContext | undefined; collapsed: boolean }) {
    const { rights } = useRights(context);
    return (
        <nav className="flex flex-1 flex-col gap-1 overflow-y-auto">
            <NavItem
                to={context ? homeOf(context) : "/"}
                label={SHELL_TEXT.home}
                icon={House}
                collapsed={collapsed}
                exact
            />
            {context &&
                entriesOf(context, rights).map((entry) => (
                    <NavItem
                        key={entry.screen}
                        to={addressOf(entry, context)}
                        label={entry.label}
                        icon={entry.icon}
                        collapsed={collapsed}
                    />
                ))}
        </nav>
    );
}
