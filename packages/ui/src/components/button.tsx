import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";
import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

const buttonVariants = cva(
    [
        // A minimum height and wrapping text, so 200% text on a narrow screen does not overflow (WCAG 1.4.4, 1.4.10).
        "inline-flex max-w-full min-w-0 items-center justify-center gap-2 rounded-md border border-transparent",
        "text-center text-body font-semibold wrap-anywhere",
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
                // A quiet action on `bg-band`: no surface of its own, and a ring that shows on the dark band.
                band: "text-band-foreground hover:bg-band-foreground/10 focus-visible:ring-band-foreground focus-visible:ring-offset-band active:bg-band-foreground/20",
                link: "text-primary underline-offset-4 hover:underline",
                success: "bg-success text-success-foreground hover:bg-success/90",
                info: "bg-info text-info-foreground hover:bg-info/90",
                warning: "bg-warning text-warning-foreground hover:bg-warning/90",
                destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
            },
            // `lg` is the touch target of employee-web (DS-EMP03).
            size: {
                xs: "min-h-7 px-2 py-1 text-xs",
                sm: "min-h-8 px-3 py-1 text-xs",
                default: "min-h-10 px-[min(1rem,4vw)] py-2",
                lg: "min-h-(--control-touch) px-[min(1.5rem,5vw)] py-2",
                icon: "size-8 shrink-0",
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
