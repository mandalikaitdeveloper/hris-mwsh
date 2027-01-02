import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

/**
 * A table in its own scroll box, so the page never scrolls sideways (DS-L05). The header stays while the rows scroll. The
 * box takes the focus, so the keyboard can scroll it (DS-A02).
 */
export function Table({ label, className, ...props }: ComponentProps<"table"> & { label: string }) {
    return (
        <div
            role="region"
            aria-label={label}
            // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- reason: a scroll box needs the keyboard
            tabIndex={0}
            className={cn(
                // `isolate`: the fixed cells never lie above a popover of the page.
                "isolate max-h-[min(600px,100dvh-14rem)] overflow-auto rounded-md border border-border bg-card",
                focusRing,
            )}
        >
            <table aria-label={label} className={cn("w-full border-collapse text-xs", className)} {...props} />
        </div>
    );
}

export function TableHeader(props: ComponentProps<"thead">) {
    return <thead {...props} />;
}

export function TableBody(props: ComponentProps<"tbody">) {
    return <tbody {...props} />;
}

export function TableRow({ className, ...props }: ComponentProps<"tr">) {
    return (
        <tr className={cn("border-b border-border last:border-0 [tbody>&]:hover:bg-muted/50", className)} {...props} />
    );
}

export function TableHead({ className, ...props }: ComponentProps<"th">) {
    return (
        <th
            scope="col"
            className={cn(
                "sticky top-0 border-r border-b border-border bg-muted px-4 py-3 text-left text-[0.6875rem] font-black tracking-wider text-muted-foreground uppercase last:border-r-0",
                className,
            )}
            {...props}
        />
    );
}

export function TableCell({ className, ...props }: ComponentProps<"td">) {
    return <td className={cn("border-r border-border px-4 py-3 last:border-r-0", className)} {...props} />;
}
