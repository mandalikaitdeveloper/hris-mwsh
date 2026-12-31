import { Skeleton } from "@hris/ui/skeleton";

/** The shape of the page while its record loads (DS-M04). A file of its own: it loads with every page (FA16). */
export function PersonSkeleton() {
    return (
        <div className="flex w-full flex-col gap-5">
            <Skeleton className="h-10 w-72 max-w-full" />
            <Skeleton className="h-48" />
            <Skeleton className="h-48" />
        </div>
    );
}
