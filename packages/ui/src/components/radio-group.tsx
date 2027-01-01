import { RadioGroup as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

export type RadioOption = { value: string; label: string; disabled?: boolean };

type Props = Omit<ComponentProps<typeof Primitive.Root>, "value" | "onValueChange" | "onChange"> & {
    /** The name of the group. Leave it out when `aria-labelledby` names it. */
    label?: string;
    value: string;
    onChange: (value: string) => void;
    options: RadioOption[];
};

/** A choice of up to 8 options that all show (DS-O02). Tab enters the group, the arrows choose. */
export function RadioGroup({ label, value, onChange, options, className, ...root }: Props) {
    return (
        <Primitive.Root
            aria-label={label}
            value={value}
            onValueChange={onChange}
            className={cn("group flex flex-wrap gap-x-4 gap-y-1", className)}
            {...root}
        >
            {options.map((option) => (
                <label key={option.value} className="flex min-h-6 items-center gap-2 text-body">
                    <Primitive.Item
                        value={option.value}
                        disabled={option.disabled}
                        className={cn(
                            "flex size-6 shrink-0 items-center justify-center rounded-full border border-input bg-card",
                            "group-aria-invalid:border-destructive disabled:opacity-50 data-[state=checked]:border-primary",
                            focusRing,
                        )}
                    >
                        <Primitive.Indicator className="size-3 rounded-full bg-primary" />
                    </Primitive.Item>
                    {option.label}
                </label>
            ))}
        </Primitive.Root>
    );
}
