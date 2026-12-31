import { Button } from "@hris/ui/button";
import { UI_TEXT } from "@hris/web-core/messages";
import { useSession } from "#/components/layout/session-context";
import { SHELL_TEXT, START_TEXT } from "../current-session.labels";

/** The start page of a Company or of the Group mode, until the first module has a menu (ui.md). */
export function StartPage({ mode }: { mode: "company" | "group" }) {
    const session = useSession();
    return (
        <div className="flex w-full flex-col gap-5">
            <div className="flex flex-wrap items-center gap-2">
                <h1 tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
                    {UI_TEXT.greeting(session.name)}
                </h1>
                {mode === "group" && (
                    <span className="rounded-full border border-border bg-muted px-2 py-0.5 text-[10px] font-black tracking-widest text-muted-foreground uppercase">
                        {SHELL_TEXT.group}
                    </span>
                )}
            </div>
            <div className="flex flex-col gap-1">
                <p className="text-sm font-bold">
                    {mode === "group" ? START_TEXT.emptyGroup : START_TEXT.emptyCompany}
                </p>
                <p className="text-sm text-muted-foreground">{START_TEXT.emptyHint}</p>
            </div>
            {session.employee_app_url && (
                <Button asChild variant="outline" className="self-start">
                    <a href={session.employee_app_url}>{SHELL_TEXT.openEmployeeApp}</a>
                </Button>
            )}
        </div>
    );
}
