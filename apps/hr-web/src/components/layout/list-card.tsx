import type { ReactNode } from "react";

type Props = {
    /** The controls of the filter panel. Leave it out for a list without filters. */
    filters?: ReactNode;
    /** The table and its pager. */
    children: ReactNode;
};

/** A list of `hr-web` is one card: the filter panel, a line, then the content (DS-F07). */
export function ListCard({ filters, children }: Props) {
    return (
        <div className="flex min-w-0 flex-col gap-4 rounded-md border border-border bg-card p-4">
            {filters && (
                <>
                    <div className="flex flex-col gap-4 rounded-md border border-border bg-muted/50 p-4 md:flex-row md:items-center md:justify-between">
                        {filters}
                    </div>
                    <hr className="border-border" />
                </>
            )}
            {children}
        </div>
    );
}
