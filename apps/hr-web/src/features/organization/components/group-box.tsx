import { Button } from "@hris/ui/button";
import { Skeleton } from "@hris/ui/skeleton";
import { group } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { RotateCw } from "lucide-react";
import { useSession } from "#/components/layout/session-context";
import { useRights } from "#/components/layout/use-rights";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { CHART_TEXT } from "../chart.labels";
import { count } from "../organization.labels";
import { organizationQueries } from "../organization.queries";

type Props = {
    /** The number of Companies. Undefined when it is not known. */
    companies: number | undefined;
    onOpen: () => void;
    onRole: (id: string) => void;
};

/** The box of the Group: it lists its roles as the box of a Division lists its Jabatan (L14). */
export function GroupBox({ companies, onOpen, onRole }: Props) {
    const { group_name } = useSession();
    const { rights } = useRights(group);
    const mayRead = rights !== undefined && can(rights, "GET /hr/group/roles");
    const roles = useQuery({ ...organizationQueries.groupRoles(), enabled: mayRead });
    const name = group_name ?? SHELL_TEXT.group;
    const summary = companies === undefined ? undefined : CHART_TEXT.companies(companies);
    return (
        <div className="w-60 rounded-md border border-primary bg-card">
            {mayRead ? (
                <div className="p-1">
                    <Button
                        variant="ghost"
                        size="sm"
                        className="w-full flex-col gap-0"
                        aria-label={summary ? `${name}, ${summary}` : name}
                        onClick={onOpen}
                    >
                        <span className="text-body font-bold">{name}</span>
                        {summary && <span className="text-help font-normal text-muted-foreground">{summary}</span>}
                    </Button>
                </div>
            ) : (
                <div className="p-3 text-center">
                    <p className="text-body font-bold">{name}</p>
                    {summary && <p className="text-help text-muted-foreground">{summary}</p>}
                </div>
            )}
            {mayRead && roles.isPending && (
                <div role="status" aria-label={CHART_TEXT.loading(name)} className="p-2">
                    <Skeleton className="h-4" />
                </div>
            )}
            {roles.error && !roles.isFetching && (
                <div role="alert" className="flex flex-col items-start gap-1 border-t border-border p-2">
                    <p className="text-help text-destructive">{errorText(roles.error)}</p>
                    <Button variant="outline" size="xs" onClick={() => void roles.refetch()}>
                        <RotateCw aria-hidden />
                        {CHART_TEXT.retry}
                    </Button>
                </div>
            )}
            {mayRead && roles.data && (
                <ul className="border-t border-border p-1">
                    {roles.data.map((role) => (
                        <li key={role.id}>
                            <Button
                                variant="ghost"
                                size="xs"
                                className="w-full justify-between text-left"
                                aria-label={`${role.name}, ${count.people(role.people_count)}`}
                                onClick={() => onRole(role.id)}
                            >
                                <span>{role.name}</span>
                                <span className="font-normal text-muted-foreground">
                                    {count.people(role.people_count)}
                                </span>
                            </Button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
