import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

type Props = ComponentProps<"table"> & {
    label: string;
    /** In a frame with its own bar for the columns. It holds the widths of the fixed columns at both sides. */
    rail?: { left: number; right: number };
};

/**
 * A table in its own scroll box, so the page never scrolls sideways (DS-L05). The header stays while the rows scroll. The
 * box takes the focus, so the keyboard can scroll it (DS-A02).
 */
export function Table({ label, rail, className, ...props }: Props) {
    return (
        <div
            role="region"
            aria-label={label}
            // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- reason: a scroll box needs the keyboard
            tabIndex={0}
            // The focus never stops behind a fixed column.
            style={rail && { scrollPaddingLeft: rail.left, scrollPaddingRight: rail.right }}
            className={cn(
                // `isolate`: the fixed cells never lie above a popover of the page.
                "isolate max-h-[min(600px,100dvh-14rem)] overflow-auto rounded-md border border-border bg-card",
                rail &&
                    "overscroll-x-contain rounded-none border-0 data-panning:cursor-grabbing data-panning:select-none [&::-webkit-scrollbar]:h-0 [&::-webkit-scrollbar]:w-2 [&::-webkit-scrollbar-thumb]:rounded-full [&::-webkit-scrollbar-thumb]:bg-muted-foreground/40",
                // The frame shows the ring: here the frame would cut it off.
                rail ? "focus-visible:outline-hidden focus-visible:-outline-offset-2" : focusRing,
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
