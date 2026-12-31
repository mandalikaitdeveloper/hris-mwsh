import { Check } from "lucide-react";
import { Checkbox } from "radix-ui";
import type { ReactNode } from "react";
import { type Control, type FieldPath, type FieldValues, useController } from "react-hook-form";
import { cn, focusRing } from "../cn";
import { FieldMessages, useFieldAria } from "./field";

type Props<T extends FieldValues> = {
    control: Control<T>;
    name: FieldPath<T>;
    label: string;
    help?: ReactNode;
    size?: "default" | "touch";
    disabled?: boolean;
};

export function CheckboxField<T extends FieldValues>(props: Props<T>) {
    const { control, name, label, help, size = "default", disabled } = props;
    const {
        field: { ref, ...field },
        fieldState,
    } = useController({ control, name });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error });
    return (
        <div className="flex flex-col gap-1">
            <div className={cn("flex items-center gap-2", size === "touch" ? "min-h-11" : "min-h-6")}>
                <Checkbox.Root
                    {...aria}
                    ref={ref}
                    name={field.name}
                    checked={field.value === true}
                    disabled={disabled}
                    onCheckedChange={(checked) => field.onChange(checked === true)}
                    onBlur={field.onBlur}
                    className={cn(
                        "flex size-6 shrink-0 items-center justify-center rounded-sm border border-input bg-card",
                        "data-[state=checked]:border-primary data-[state=checked]:bg-primary",
                        "disabled:opacity-50 aria-invalid:border-destructive",
                        focusRing,
                    )}
                >
                    <Checkbox.Indicator className="text-primary-foreground">
                        <Check aria-hidden className="size-4" />
                    </Checkbox.Indicator>
                </Checkbox.Root>
                {/* The label fills the row, so the whole row is the touch target. */}
                <label
                    htmlFor={aria.id}
                    className="flex min-w-0 flex-1 items-center self-stretch text-body wrap-break-word"
                >
                    {label}
                </label>
            </div>
            <FieldMessages id={aria.id} help={help} error={error} />
        </div>
    );
}
