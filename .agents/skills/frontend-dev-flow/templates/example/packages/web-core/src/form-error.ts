import type { FieldValues, Path, UseFormReturn } from "react-hook-form";
import { AppError, errorText } from "./app-error";

/** Field details go to their fields. All the rest becomes the form message `root.server` (FF06). */
export function applyFormError<T extends FieldValues>(form: UseFormReturn<T, unknown, T>, cause: unknown) {
    const fields = Object.keys(form.getValues());
    const details = cause instanceof AppError ? cause.details : [];
    const known = details.filter(({ path }) => fields.includes(path));
    known.forEach(
        ({ path, message }, index) =>
            form.setError(path as Path<T>, { type: "server", message }, { shouldFocus: index === 0 }), // reason: checked above
    );
    if (known.length === 0) form.setError("root.server", { message: errorText(cause) });
}
