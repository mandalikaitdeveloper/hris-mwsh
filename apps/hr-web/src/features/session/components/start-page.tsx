import { cn, focusRing } from "@hris/ui/cn";
import { UI_TEXT } from "@hris/web-core/messages";
import { useParams } from "@tanstack/react-router";
import { ArrowRight, Building2, Layers, LayoutGrid, Smartphone } from "lucide-react";
import { useSession } from "#/components/layout/session-context";
import { SHELL_TEXT, START_TEXT } from "../current-session.labels";

/** The start page of a Company or of the Group mode, until the first module has a menu (ui.md). */
export function StartPage({ mode }: { mode: "company" | "group" }) {
    const session = useSession();
    const { companyId } = useParams({ strict: false }) as { companyId?: string }; // reason: any route of the layout
    const ContextIcon = mode === "group" ? Layers : Building2;
    const context = mode === "group" ? SHELL_TEXT.group : session.companies.find(({ id }) => id === companyId)?.name;
    return (
        <div className="flex w-full flex-col gap-5">
            <div className="flex flex-wrap items-center gap-2">
                <h1 tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
                    {UI_TEXT.greeting(session.name)}
                </h1>
                {context && (
                    <span className="flex items-center gap-1.5 rounded-full border border-border bg-muted px-2 py-0.5 text-[0.6875rem] font-bold text-muted-foreground">
                        <ContextIcon aria-hidden className="size-4 shrink-0" />
                        {context}
                    </span>
                )}
            </div>
            <div className="flex flex-col items-center gap-2 rounded-md border border-border bg-card p-6 text-center">
                <span className="rounded-md bg-primary/10 p-2.5 text-primary">
                    <LayoutGrid aria-hidden className="size-5" />
                </span>
                <p className="text-body font-bold">
                    {mode === "group" ? START_TEXT.emptyGroup : START_TEXT.emptyCompany}
                </p>
                <p className="text-body text-muted-foreground">{START_TEXT.emptyHint}</p>
            </div>
            {session.employee_app_url && (
                <a
                    href={session.employee_app_url}
                    className={cn(
                        "flex min-h-11 items-center gap-3 rounded-md border border-border bg-card p-4 text-body font-semibold hover:bg-muted",
                        focusRing,
                    )}
                >
                    <Smartphone aria-hidden className="size-4 shrink-0" />
                    <span className="flex-1">{SHELL_TEXT.openEmployeeApp}</span>
                    <ArrowRight aria-hidden className="size-4 shrink-0" />
                </a>
            )}
        </div>
    );
}
