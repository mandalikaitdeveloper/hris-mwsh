import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";
import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

const buttonVariants = cva(
    [
        "inline-flex shrink-0 items-center justify-center gap-2 rounded-md border border-transparent text-sm font-semibold",
        "focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:pointer-events-none disabled:opacity-50",
        "[&_svg]:size-4 [&_svg]:shrink-0",
        focusRing,
    ],
    {
        variants: {
            variant: {
                default: "bg-primary text-primary-foreground hover:bg-primary/90",
                outline: "border-input bg-card text-foreground hover:bg-muted",
                secondary: "bg-secondary text-secondary-foreground hover:bg-secondary/80",
                ghost: "hover:bg-muted",
                link: "text-primary underline-offset-4 hover:underline",
                success: "bg-success text-success-foreground hover:bg-success/90",
                info: "bg-info text-info-foreground hover:bg-info/90",
                warning: "bg-warning text-warning-foreground hover:bg-warning/90",
                destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
            },
            // `lg` is the touch target of employee-web (DS-EMP03).
            size: {
                xs: "h-7 px-2 text-xs",
                sm: "h-8 px-3 text-xs",
                default: "h-10 px-4",
                lg: "h-11 px-6",
                icon: "size-8",
            },
        },
        defaultVariants: { variant: "default", size: "default" },
    },
);

type Props = ComponentProps<"button"> & VariantProps<typeof buttonVariants> & { asChild?: boolean };

export function Button({ className, variant, size, asChild = false, type = "button", ...props }: Props) {
    const classes = cn(buttonVariants({ variant, size }), className);
    if (asChild) return <Slot.Root className={classes} {...props} />;
    return <button type={type} className={classes} {...props} />;
}
