/** What a region shows before, instead of, and without its data (DS-M08, DS-G06). */
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { Skeleton } from "@hris/ui/skeleton";
import { errorText } from "@hris/web-core/app-error";
import { type LucideIcon, RotateCw } from "lucide-react";
import type { ReactNode } from "react";

type Read<T> = { data: T | undefined; error: unknown; refetch: () => unknown };

/** The old data stays below the message when a later read fails (DS-M10). */
export function DataStates<T>({ read, children }: { read: Read<T>; children: (data: T) => ReactNode }) {
    const { data, error, refetch } = read;
    return (
        <>
            {error !== null && (
                <Alert>
                    {errorText(error)}
                    <Button variant="outline" onClick={() => void refetch()}>
                        <RotateCw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            )}
            {data !== undefined ? children(data) : error === null && <RowsSkeleton />}
        </>
    );
}

const RowsSkeleton = () => (
    <div role="status" aria-label="Memuat data" className="flex flex-col gap-2">
        {["a", "b", "c", "d"].map((key) => (
            <Skeleton key={key} className="h-10" />
        ))}
    </div>
);

/** The action of a first use is the one in the header: a page has one primary action (DS-B01). */
export function EmptyState({ icon: Icon, title, hint }: { icon: LucideIcon; title: string; hint?: string }) {
    return (
        <div className="flex flex-col items-center gap-2 rounded-md border border-border bg-card p-8 text-center text-body">
            <span className="rounded-md bg-primary/10 p-2.5 text-primary">
                <Icon aria-hidden className="size-5" />
            </span>
            <p className="font-bold">{title}</p>
            {hint && <p className="text-muted-foreground">{hint}</p>}
        </div>
    );
}
