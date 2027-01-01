import { cn, focusRing } from "@hris/ui/cn";
import type { ActiveContext } from "@hris/web-core/active-context";
import { Link, linkOptions } from "@tanstack/react-router";
import type { RoleRights } from "../organization.server";
import { RIGHTS_TEXT } from "../rights.labels";

type Props = {
    /** At most 20, and the number of all. */
    holders: RoleRights["holders"];
    count: number;
    /** Where the page of a holder is. Undefined without the read right for people (S27). */
    people: ActiveContext | undefined;
};

const holderLink = (context: ActiveContext, accountId: string) =>
    context.kind === "group"
        ? linkOptions({ to: "/group/accounts/$accountId", params: { accountId } })
        : linkOptions({ to: "/c/$companyId/accounts/$accountId", params: { companyId: context.companyId, accountId } });

/** The people who hold a Jabatan or a Group role. */
export function HolderList({ holders, count, people }: Props) {
    const more = count - holders.length;
    if (count === 0) return <p className="text-body text-muted-foreground">{RIGHTS_TEXT.noHolder}</p>;
    return (
        <ul aria-label={RIGHTS_TEXT.holders} className="flex flex-col gap-1 text-body">
            {holders.map(({ account_id, name, username }) => (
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
    );
}
