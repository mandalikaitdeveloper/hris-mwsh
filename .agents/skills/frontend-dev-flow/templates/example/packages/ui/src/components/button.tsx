import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "../cn";

const buttonVariants = cva(
    "inline-flex min-h-9 items-center justify-center gap-2 rounded-md px-4 text-sm font-semibold focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-50",
    {
        variants: {
            variant: {
                default: "bg-primary text-primary-foreground hover:bg-primary/90",
                success: "bg-success text-success-foreground hover:bg-success/90",
                destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
                outline: "border border-input bg-card hover:bg-muted",
                ghost: "hover:bg-muted",
            },
        },
        defaultVariants: { variant: "default" },
    },
);

type Props = ComponentProps<"button"> & VariantProps<typeof buttonVariants> & { asChild?: boolean };

export function Button({ className, variant, asChild = false, type = "button", ...props }: Props) {
    const classes = cn(buttonVariants({ variant }), className);
    if (asChild) return <Slot.Root className={classes} {...props} />;
    return <button type={type} className={classes} {...props} />;
}
