import { cva } from "class-variance-authority";
import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

const inputVariants = cva(
    [
        "w-full min-w-0 rounded-md border border-input bg-card px-3 text-field text-foreground",
        "placeholder:text-muted-foreground disabled:opacity-50 aria-invalid:border-destructive",
        focusRing,
    ],
    {
        variants: {
            // `field` is the height in a form; `touch` is the target of employee-web.
            size: { default: "h-10", field: "h-9", touch: "min-h-(--control-touch)" },
        },
        defaultVariants: { size: "default" },
    },
);

export type InputSize = "default" | "field" | "touch";
type Props = Omit<ComponentProps<"input">, "size"> & { size?: InputSize };

export function Input({ className, size, ...props }: Props) {
    return <input className={cn(inputVariants({ size }), className)} {...props} />;
}
