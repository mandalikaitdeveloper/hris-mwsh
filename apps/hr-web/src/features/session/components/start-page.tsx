import { UI_TEXT } from "@hris/web-core/messages";
import { company, group } from "@hris/web-core/active-context";
import { Link, useParams } from "@tanstack/react-router";
import { ArrowRight, LayoutGrid } from "lucide-react";
import { addressOf, entriesOf } from "#/components/layout/navigation";
import { useSession } from "#/components/layout/session-context";
import { useRights } from "#/components/layout/use-rights";
import { START_TEXT } from "../current-session.labels";
import { StartFrame, startRow } from "./start-frame";

/** The start page of a Company or of the Group mode: the menu of the person as links, else an empty state (ui.md). */
export function StartPage({ mode }: { mode: "company" | "group" }) {
    const session = useSession();
    const { companyId } = useParams({ strict: false }) as { companyId?: string }; // reason: any route of the layout
    const inGroup = mode === "group";
    const context = inGroup ? group : companyId ? company(companyId) : undefined;
    const { rights } = useRights(context);
    const entries = context ? entriesOf(context, rights) : [];
    return (
        <StartFrame
            title={inGroup ? START_TEXT.groupTitle : UI_TEXT.greeting(session.name)}
            hint={inGroup ? START_TEXT.groupHint : undefined}
        >
            {context &&
                entries.map(({ screen, label, icon: Icon, to }) => (
                    <Link key={screen} to={addressOf({ to }, context)} className={startRow}>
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
                    <p className="text-body font-bold">{inGroup ? START_TEXT.emptyGroup : START_TEXT.emptyCompany}</p>
                    <p className="text-body text-muted-foreground">{START_TEXT.emptyHint}</p>
                </div>
            )}
        </StartFrame>
    );
}
