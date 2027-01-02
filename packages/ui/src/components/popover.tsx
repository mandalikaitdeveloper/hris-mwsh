import { Popover as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "../cn";

export const Popover = Primitive.Root;
export const PopoverTrigger = Primitive.Trigger;

/** A small panel beside its button. It is a dialog for a screen reader, so it needs an `aria-label` (FU05). */
export function PopoverContent({
    className,
    ...props
}: ComponentProps<typeof Primitive.Content> & { "aria-label": string }) {
    return (
        <Primitive.Portal>
            <Primitive.Content
                align="end"
                sideOffset={4}
                collisionPadding={8}
                className={cn(
                    "z-50 max-h-(--radix-popover-content-available-height) max-w-[calc(100vw-1rem)] overflow-y-auto rounded-md border border-border bg-popover p-3 text-popover-foreground shadow-elevated outline-hidden",
                    className,
                )}
                {...props}
            />
        </Primitive.Portal>
    );
}
