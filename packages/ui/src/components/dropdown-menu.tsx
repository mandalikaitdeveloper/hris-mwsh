import type { LucideIcon } from "lucide-react";
import { DropdownMenu as Primitive, Slot } from "radix-ui";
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
export function DropdownMenuItem({
    className,
    icon: Icon,
    children,
    ...props
}: ComponentProps<typeof Primitive.Item> & { icon?: LucideIcon }) {
    return (
        <Primitive.Item
            className={cn(
                "flex min-h-9 cursor-default items-center gap-2 rounded-md px-3 text-body outline-none select-none data-[highlighted]:outline-hidden",
                "data-[disabled]:opacity-50 data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground",
                className,
            )}
            {...props}
        >
            {Icon && <Icon aria-hidden className="size-4 shrink-0" />}
            {/* With `asChild` the child is the item, and the icon goes inside it. */}
            <Slot.Slottable>{children}</Slot.Slottable>
        </Primitive.Item>
    );
}
