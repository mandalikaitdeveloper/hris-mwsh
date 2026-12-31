import { cva } from "class-variance-authority";
import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

// 16px on a phone, because iOS zooms into smaller text.
const inputVariants = cva(
    [
        "w-full min-w-0 rounded-md border border-input bg-card px-3 text-base text-foreground md:text-sm",
        "placeholder:text-muted-foreground disabled:opacity-50 aria-invalid:border-destructive",
        focusRing,
    ],
    {
        variants: {
            // `field` is the height in a form; `touch` is the 44px target of employee-web.
            size: { default: "h-10", field: "h-9", touch: "h-11" },
        },
        defaultVariants: { size: "default" },
    },
);

export type InputSize = "default" | "field" | "touch";
type Props = Omit<ComponentProps<"input">, "size"> & { size?: InputSize };

export function Input({ className, size, ...props }: Props) {
    return <input className={cn(inputVariants({ size }), className)} {...props} />;
}
