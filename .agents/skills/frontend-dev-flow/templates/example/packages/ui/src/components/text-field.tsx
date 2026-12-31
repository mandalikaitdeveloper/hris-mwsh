import { type ComponentProps, useId } from "react";
import { type Control, type FieldPath, type FieldValues, useController } from "react-hook-form";

type Props<T extends FieldValues> = Omit<ComponentProps<"input">, "name" | "defaultValue"> & {
    control: Control<T>;
    name: FieldPath<T>;
    label: string;
};

/** Label, input, and message of one field. `required` adds the mark only: Zod decides (DS-O01). */
export function TextField<T extends FieldValues>({ control, name, label, required, ...props }: Props<T>) {
    const id = useId();
    const { field, fieldState } = useController({ control, name });
    const error = fieldState.error?.message;
    return (
        <div className="flex flex-col gap-1.5">
            <label htmlFor={id} className="text-[11px] font-extrabold text-muted-foreground uppercase">
                {label}
                {required && <span aria-hidden> *</span>}
            </label>
            <input
                {...props}
                {...field}
                id={id}
                aria-required={required}
                aria-invalid={error !== undefined}
                aria-describedby={error ? `${id}-error` : undefined}
                className="h-9 rounded-md border border-input bg-card px-3 text-base focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:text-sm aria-invalid:border-destructive"
            />
            {error && (
                <p id={`${id}-error`} className="text-xs text-destructive">
                    {error}
                </p>
            )}
        </div>
    );
}
