import type { ComponentProps, ReactNode } from "react";
import { type Control, type FieldPath, type FieldValues, useController } from "react-hook-form";
import { Field, useFieldAria } from "./field";
import { Textarea } from "./textarea";

type Props<T extends FieldValues> = Omit<ComponentProps<"textarea">, "name" | "defaultValue" | "value"> & {
    control: Control<T>;
    name: FieldPath<T>;
    label: string;
    help?: ReactNode;
};

/** `required` adds the mark only: Zod decides (DS-O01). */
export function TextareaField<T extends FieldValues>(props: Props<T>) {
    const { control, name, label, help, required, ...textarea } = props;
    const { field, fieldState } = useController({ control, name });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error, required });
    return (
        <Field label={label} aria={aria} help={help} error={error}>
            <Textarea {...textarea} {...field} {...aria} />
        </Field>
    );
}
