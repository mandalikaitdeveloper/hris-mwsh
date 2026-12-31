import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
import type { ActiveContext } from "@hris/web-core/active-context";
import { Link, linkOptions } from "@tanstack/react-router";
import { Trash2 } from "lucide-react";
import type { ReactNode } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import type { RoleRights } from "../organization.server";
import { RIGHTS_TEXT } from "../rights.labels";

type Props = {
    role: RoleRights;
    back: ReactNode;
    /** What a Group action changes (DS-HR05). */
    scope: string | undefined;
    peopleText: (people: number) => string;
    /** Where the page of a holder is. Undefined without the read right for people (S27). */
    people: ActiveContext | undefined;
    /** Undefined without the right. */
    onRemove: (() => void) | undefined;
    children: ReactNode;
};

const holderLink = (context: ActiveContext, accountId: string) =>
    context.kind === "group"
        ? linkOptions({ to: "/group/accounts/$accountId", params: { accountId } })
        : linkOptions({ to: "/c/$companyId/accounts/$accountId", params: { companyId: context.companyId, accountId } });

/**
 * The object page of a Jabatan and of a Group role, for reading and for editing (DS-F03). The content scrolls below the
 * header, so the header stays visible.
 */
export function RightsFrame({ role, back, scope, peopleText, people, onRemove, children }: Props) {
    const more = role.people_count - role.holders.length;
    return (
        <div className="flex h-full w-full flex-col gap-5">
            <header className="flex shrink-0 flex-col items-start gap-2">
                <Button asChild variant="ghost" size="sm" className="-ml-3">
                    {back}
                </Button>
                <div className="flex w-full flex-wrap items-center justify-between gap-4">
                    <div className="flex min-w-0 flex-wrap items-center gap-2">
                        <h1
                            tabIndex={-1}
                            className="text-lg font-bold tracking-tight wrap-anywhere outline-none md:text-2xl"
                        >
                            {role.name}
                        </h1>
                        <ContextBadge />
                    </div>
                    {onRemove && (
                        <Button variant="destructive" onClick={onRemove}>
                            <Trash2 aria-hidden />
                            Hapus
                        </Button>
                    )}
                </div>
                <div className="flex flex-col text-body text-muted-foreground">
                    {scope && <p>{scope}</p>}
                    {role.people_count > 0 && <p>{peopleText(role.people_count)}</p>}
                </div>
            </header>
            {/* The padding keeps a focus ring inside the scroll box. */}
            <div className="-m-1 flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto p-1">
                {children}
                <section className="flex flex-col gap-2 rounded-md border border-border bg-card p-4">
                    <h2 className="text-title font-bold">{RIGHTS_TEXT.holders}</h2>
                    {role.people_count === 0 ? (
                        <p className="text-body text-muted-foreground">{RIGHTS_TEXT.noHolder}</p>
                    ) : (
                        <ul className="flex flex-col gap-1 text-body">
                            {role.holders.map(({ account_id, name, username }) => (
                                <li key={account_id} className="flex flex-wrap items-center gap-2 wrap-anywhere">
                                    {people ? (
                                        <Link
                                            {...holderLink(people, account_id)}
                                            className={cn(
                                                "rounded-md border border-transparent font-semibold underline-offset-4 hover:underline",
                                                focusRing,
                                            )}
                                        >
                                            {name}
                                        </Link>
                                    ) : (
                                        <span>{name}</span>
                                    )}
                                    <span className="text-help text-muted-foreground uppercase">{username}</span>
                                </li>
                            ))}
                            {more > 0 && <li className="text-muted-foreground">{RIGHTS_TEXT.moreHolders(more)}</li>}
                        </ul>
                    )}
                </section>
            </div>
        </div>
    );
}
