import type { ReactNode } from "react";
import {
    type Control,
    type FieldPath,
    type FieldValues,
    useController,
    type UseControllerProps,
} from "react-hook-form";
import { Field, useFieldAria } from "./field";
import { Select, type SelectOption } from "./select";

type Props<T extends FieldValues> = {
    control: Control<T>;
    name: FieldPath<T>;
    rules?: UseControllerProps<T>["rules"];
    label: string;
    options: SelectOption[];
    placeholder?: string;
    help?: ReactNode;
    required?: boolean;
    disabled?: boolean;
};

export function SelectField<T extends FieldValues>(props: Props<T>) {
    const { control, name, rules, label, options, placeholder, help, required, disabled } = props;
    const {
        field: { ref, ...field },
        fieldState,
    } = useController({ control, name, rules });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error, required });
    return (
        <Field label={label} aria={aria} help={help} error={error}>
            <Select
                {...aria}
                ref={ref}
                onBlur={field.onBlur}
                value={field.value ?? ""}
                onChange={field.onChange}
                options={options}
                placeholder={placeholder}
                disabled={disabled}
                className="w-full"
            />
        </Field>
    );
}
