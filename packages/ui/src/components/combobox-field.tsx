import type { ReactNode } from "react";
import {
    type Control,
    type FieldPath,
    type FieldValues,
    useController,
    type UseControllerProps,
} from "react-hook-form";
import { Field, useFieldAria } from "./field";
import { SearchChoice, type SearchOption } from "./search-choice";

type Props<T extends FieldValues> = {
    control: Control<T>;
    name: FieldPath<T>;
    rules?: UseControllerProps<T>["rules"];
    label: string;
    searchLabel: string;
    placeholder: string;
    emptyText: string;
    options: SearchOption[];
    /** The server searches, see `SearchChoice`. */
    onSearch?: (text: string) => void;
    busy?: boolean;
    help?: ReactNode;
    required?: boolean;
    disabled?: boolean;
};

/** A searchable choice in a form: more than 12 options, or a choice from another module (DS-O02). */
export function ComboboxField<T extends FieldValues>(props: Props<T>) {
    const { control, name, rules, label, help, required, disabled, ...choice } = props;
    const { field, fieldState } = useController({ control, name, rules });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error, required });
    return (
        <Field label={label} aria={aria} help={help} error={error}>
            <SearchChoice
                {...choice}
                label={label}
                value={field.value ?? ""}
                onChange={field.onChange}
                trigger={{ ...aria, ref: field.ref, onBlur: field.onBlur, disabled }}
            />
        </Field>
    );
}
