import type { ReactNode } from "react";
import { cn } from "../cn";

/** A username or a code in a list or a panel. It shows the value as it is stored, with digits of one width. */
export function CodeBadge({ children, className }: { children: ReactNode; className?: string }) {
    return (
        <span
            className={cn(
                "inline-flex max-w-full items-center rounded-sm border border-border bg-muted px-1.5 py-0.5",
                "font-mono text-[0.6875rem] font-bold wrap-anywhere text-accent-foreground",
                className,
            )}
        >
            {children}
        </span>
    );
}
