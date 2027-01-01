import { Button } from "@hris/ui/button";
import { cn } from "@hris/ui/cn";
import { CodeBadge } from "@hris/ui/code-badge";
import { Skeleton } from "@hris/ui/skeleton";
import { RotateCw } from "lucide-react";
import { companyInitials } from "#/lib/initials";
import { CHART_TEXT } from "../chart.labels";
import type { Structure } from "../organization.server";
import { chartLabel, FoldButton } from "./division-box";

type Props = {
    name: string;
    /** The read of its structure. */
    read: { data: Structure | undefined; error: unknown; isFetching: boolean; refetch: () => unknown };
    folded: boolean;
    hit: boolean;
    /** The Divisions and the Jabatan of this Company that the search marks. */
    found: number;
    onToggle: (() => void) | undefined;
    onOpen: () => void;
};

/** The box of a Company. It waits, fails, and tries again by itself; the other boxes stay (L13). */
export function CompanyBox({ name, read, folded, hit, found, onToggle, onOpen }: Props) {
    const { data, error, isFetching, refetch } = read;
    const summary =
        data &&
        (data.divisions.length === 0
            ? CHART_TEXT.noStructure
            : CHART_TEXT.company(data.divisions.length, data.roles.length));
    const label = [name, summary, found > 0 && CHART_TEXT.hits(found)].filter(Boolean).join(", ");
    const waiting = !data && (isFetching || (!folded && error === null));
    return (
        <div className={cn("w-60 rounded-md border border-border bg-card", hit && "border-primary bg-primary/10")}>
            <div className="flex items-start gap-1 p-1">
                <Button
                    variant="ghost"
                    size="sm"
                    className="flex-1 justify-start gap-2 text-left"
                    aria-label={chartLabel(label, hit)}
                    onClick={onOpen}
                >
                    <CodeBadge>{companyInitials(name)}</CodeBadge>
                    <span className="flex min-w-0 flex-col">
                        <span className="text-body font-bold">{name}</span>
                        {summary && <span className="text-help font-normal text-muted-foreground">{summary}</span>}
                        {found > 0 && <span className="text-help text-primary">{CHART_TEXT.hits(found)}</span>}
                    </span>
                </Button>
                {onToggle && <FoldButton name={name} folded={folded} onToggle={onToggle} />}
            </div>
            {waiting && (
                <div role="status" aria-label={CHART_TEXT.loading(name)} className="p-2">
                    <Skeleton className="h-4" />
                </div>
            )}
            {error !== null && !isFetching && (
                <div role="alert" className="flex flex-col items-start gap-1 border-t border-border p-2">
                    <p className="text-help text-destructive">{CHART_TEXT.failed}</p>
                    <Button variant="outline" size="xs" onClick={() => void refetch()}>
                        <RotateCw aria-hidden />
                        {CHART_TEXT.retry}
                    </Button>
                </div>
            )}
        </div>
    );
}
