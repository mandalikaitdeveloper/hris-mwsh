import { Check, Minus } from "lucide-react";
import { Checkbox as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

/** The box alone. In a form, `CheckboxField` adds the label and the messages. */
export function Checkbox({ className, checked, ...props }: ComponentProps<typeof Primitive.Root>) {
    return (
        <Primitive.Root
            checked={checked}
            className={cn(
                "flex size-6 shrink-0 items-center justify-center rounded-sm border border-input bg-card",
                "data-[state=checked]:border-primary data-[state=checked]:bg-primary data-[state=indeterminate]:border-primary data-[state=indeterminate]:bg-primary",
                "disabled:opacity-50 aria-invalid:border-destructive",
                focusRing,
                className,
            )}
            {...props}
        >
            <Primitive.Indicator className="text-primary-foreground">
                {checked === "indeterminate" ? (
                    <Minus aria-hidden className="size-4" />
                ) : (
                    <Check aria-hidden className="size-4" />
                )}
            </Primitive.Indicator>
        </Primitive.Root>
    );
}
