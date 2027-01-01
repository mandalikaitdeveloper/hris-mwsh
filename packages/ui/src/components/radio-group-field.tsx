import type { ReactNode } from "react";
import {
    type Control,
    type FieldPath,
    type FieldValues,
    useController,
    type UseControllerProps,
} from "react-hook-form";
import { FieldMessages, useFieldAria } from "./field";
import { RadioGroup, type RadioOption } from "./radio-group";

type Props<T extends FieldValues> = {
    control: Control<T>;
    name: FieldPath<T>;
    rules?: UseControllerProps<T>["rules"];
    label: string;
    options: RadioOption[];
    help?: ReactNode;
    required?: boolean;
    disabled?: boolean;
};

export function RadioGroupField<T extends FieldValues>(props: Props<T>) {
    const { control, name, rules, label, options, help, required, disabled } = props;
    const {
        field: { ref, ...field },
        fieldState,
    } = useController({ control, name, rules });
    const error = fieldState.error?.message;
    const { id, ...aria } = useFieldAria({ help, error, required });
    return (
        <div className="flex min-w-0 flex-col gap-2 wrap-anywhere">
            {/* A `<label>` cannot name a group, so the group points at this text. */}
            <span id={`${id}-label`} className="field-label text-label font-medium text-foreground">
                {label}
                {required && (
                    <span aria-hidden className="field-required">
                        {" *"}
                    </span>
                )}
            </span>
            <RadioGroup
                {...aria}
                aria-labelledby={`${id}-label`}
                // RHF focuses the first wrong field. The group passes the focus to its checked or first radio.
                ref={ref}
                onBlur={field.onBlur}
                value={field.value ?? ""}
                onChange={field.onChange}
                options={options}
                disabled={disabled}
            />
            <FieldMessages id={id} help={help} error={error} />
        </div>
    );
}
