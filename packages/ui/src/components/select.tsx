import { Check, ChevronDown } from "lucide-react";
import { Select as Primitive } from "radix-ui";
import type { ComponentProps } from "react";
import { cn, focusRing } from "../cn";

export type SelectOption = { value: string; label: string };

type Props = Omit<ComponentProps<typeof Primitive.Trigger>, "value" | "onChange"> & {
    /** The name of the choice. In a form, the `<label>` of the field gives it instead. */
    label?: string;
    /** "" shows the placeholder. */
    value: string;
    onChange: (value: string) => void;
    /** A value is never "": give "Semua" a value of its own. */
    options: SelectOption[];
    placeholder?: string;
};

/** A choice of 2 to 12 options (DS-O02). It holds no value of its own. */
export function Select({ label, value, onChange, options, placeholder, className, ...trigger }: Props) {
    return (
        <Primitive.Root value={value} onValueChange={onChange}>
            <Primitive.Trigger
                aria-label={label}
                className={cn(
                    "flex h-9 min-w-0 items-center justify-between gap-2 rounded-md border border-input bg-card px-3 text-left text-field text-foreground",
                    "disabled:opacity-50 aria-invalid:border-destructive data-[placeholder]:text-muted-foreground",
                    focusRing,
                    className,
                )}
                {...trigger}
            >
                <span className="truncate">
                    <Primitive.Value placeholder={placeholder} />
                </span>
                <Primitive.Icon asChild>
                    <ChevronDown aria-hidden className="size-4 shrink-0 text-muted-foreground" />
                </Primitive.Icon>
            </Primitive.Trigger>
            <Primitive.Portal>
                <Primitive.Content
                    position="popper"
                    sideOffset={4}
                    className="max-h-(--radix-select-content-available-height) min-w-(--radix-select-trigger-width) overflow-y-auto rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-elevated"
                >
                    <Primitive.Viewport>
                        {options.map((option) => (
                            <Primitive.Item
                                key={option.value}
                                value={option.value}
                                className="flex min-h-9 cursor-default items-center justify-between gap-2 rounded-md px-3 text-body outline-none select-none data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground data-[highlighted]:outline-hidden"
                            >
                                <Primitive.ItemText>{option.label}</Primitive.ItemText>
                                <Primitive.ItemIndicator>
                                    <Check aria-hidden className="size-4" />
                                </Primitive.ItemIndicator>
                            </Primitive.Item>
                        ))}
                    </Primitive.Viewport>
                </Primitive.Content>
            </Primitive.Portal>
        </Primitive.Root>
    );
}
