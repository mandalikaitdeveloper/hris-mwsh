import { DropdownMenu as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "../cn";

export const DropdownMenu = Primitive.Root;
export const DropdownMenuTrigger = Primitive.Trigger;

export function DropdownMenuContent({ className, ...props }: ComponentProps<typeof Primitive.Content>) {
    return (
        <Primitive.Portal>
            <Primitive.Content
                align="end"
                sideOffset={4}
                className={cn(
                    "min-w-48 rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-elevated",
                    className,
                )}
                {...props}
            />
        </Primitive.Portal>
    );
}

/** The highlight is the focus of the keyboard: Radix moves it with the arrows. */
export function DropdownMenuItem({ className, ...props }: ComponentProps<typeof Primitive.Item>) {
    return (
        <Primitive.Item
            className={cn(
                "flex min-h-9 cursor-default items-center gap-2 rounded-md px-3 text-sm outline-none select-none",
                "data-[disabled]:opacity-50 data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground",
                className,
            )}
            {...props}
        />
    );
}
