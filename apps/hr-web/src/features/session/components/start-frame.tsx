import { cn, focusRing } from "@hris/ui/cn";
import { ArrowRight, Smartphone } from "lucide-react";
import type { ReactNode } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { useSession } from "#/components/layout/session-context";
import { SHELL_TEXT } from "../current-session.labels";

export const startRow = cn(
    "flex min-h-11 items-center gap-3 rounded-md border border-border bg-card p-4 text-body font-semibold hover:bg-muted",
    focusRing,
);

/** What the start page of a Company and of the Group have in common: the title, and the way to the employee app. */
export function StartFrame({ title, hint, children }: { title: string; hint?: string; children: ReactNode }) {
    const { employee_app_url } = useSession();
    return (
        <div className="flex w-full flex-col gap-5">
            <div className="flex flex-col gap-1">
                <div className="flex flex-wrap items-center gap-2">
                    <h1 tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
                        {title}
                    </h1>
                    <ContextBadge />
                </div>
                {hint && <p className="text-body text-muted-foreground">{hint}</p>}
            </div>
            {children}
            {employee_app_url && (
                <a href={employee_app_url} className={startRow}>
                    <Smartphone aria-hidden className="size-4 shrink-0" />
                    <span className="flex-1">{SHELL_TEXT.openEmployeeApp}</span>
                    <ArrowRight aria-hidden className="size-4 shrink-0" />
                </a>
            )}
        </div>
    );
}
