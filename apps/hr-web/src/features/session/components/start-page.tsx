import { cn, focusRing } from "@hris/ui/cn";
import { UI_TEXT } from "@hris/web-core/messages";
import { company, group } from "@hris/web-core/active-context";
import { Link, useParams } from "@tanstack/react-router";
import { ArrowRight, LayoutGrid, Smartphone } from "lucide-react";
import { ContextBadge } from "#/components/layout/context-badge";
import { addressOf, entriesOf } from "#/components/layout/navigation";
import { useSession } from "#/components/layout/session-context";
import { useRights } from "#/components/layout/use-rights";
import { SHELL_TEXT, START_TEXT } from "../current-session.labels";

const rowLink = cn(
    "flex min-h-11 items-center gap-3 rounded-md border border-border bg-card p-4 text-body font-semibold hover:bg-muted",
    focusRing,
);

/** The start page of a Company or of the Group mode: the menu of the person as links, else an empty state (ui.md). */
export function StartPage({ mode }: { mode: "company" | "group" }) {
    const session = useSession();
    const { companyId } = useParams({ strict: false }) as { companyId?: string }; // reason: any route of the layout
    const context = mode === "group" ? group : companyId ? company(companyId) : undefined;
    const { rights } = useRights(context);
    const entries = context ? entriesOf(context, rights) : [];
    return (
        <div className="flex w-full flex-col gap-5">
            <div className="flex flex-wrap items-center gap-2">
                <h1 tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
                    {UI_TEXT.greeting(session.name)}
                </h1>
                <ContextBadge />
            </div>
            {context &&
                entries.map(({ screen, label, icon: Icon, to }) => (
                    <Link key={screen} to={addressOf({ to }, context)} className={rowLink}>
                        <Icon aria-hidden className="size-4 shrink-0" />
                        <span className="flex-1">{label}</span>
                        <ArrowRight aria-hidden className="size-4 shrink-0" />
                    </Link>
                ))}
            {rights && entries.length === 0 && (
                <div className="flex flex-col items-center gap-2 rounded-md border border-border bg-card p-6 text-center">
                    <span className="rounded-md bg-primary/10 p-2.5 text-primary">
                        <LayoutGrid aria-hidden className="size-5" />
                    </span>
                    <p className="text-body font-bold">
                        {mode === "group" ? START_TEXT.emptyGroup : START_TEXT.emptyCompany}
                    </p>
                    <p className="text-body text-muted-foreground">{START_TEXT.emptyHint}</p>
                </div>
            )}
            {session.employee_app_url && (
                <a href={session.employee_app_url} className={rowLink}>
                    <Smartphone aria-hidden className="size-4 shrink-0" />
                    <span className="flex-1">{SHELL_TEXT.openEmployeeApp}</span>
                    <ArrowRight aria-hidden className="size-4 shrink-0" />
                </a>
            )}
        </div>
    );
}
