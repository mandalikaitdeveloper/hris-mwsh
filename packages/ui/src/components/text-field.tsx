import type { ComponentProps, ReactNode } from "react";
import { type Control, type FieldPath, type FieldValues, useController } from "react-hook-form";
import { Field, useFieldAria } from "./field";
import { Input, type InputSize } from "./input";

export type FieldInputProps<T extends FieldValues> = Omit<
    ComponentProps<"input">,
    "name" | "defaultValue" | "value" | "size"
> & {
    control: Control<T>;
    name: FieldPath<T>;
    label: string;
    help?: ReactNode;
    size?: Exclude<InputSize, "field">;
};

/** Label, input, and message of one text field. `required` adds the mark only: Zod decides (DS-O01). */
export function TextField<T extends FieldValues>(props: FieldInputProps<T>) {
    const { control, name, label, help, required, size = "default", ...input } = props;
    const { field, fieldState } = useController({ control, name });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error, required });
    return (
        <Field label={label} aria={aria} help={help} error={error}>
            <Input {...input} {...field} {...aria} size={size === "touch" ? "touch" : "field"} />
        </Field>
    );
}
