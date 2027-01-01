import type { FieldValues, Path, UseFormReturn } from "react-hook-form";
import { AppError, errorText } from "./app-error";
import { type FeatureErrors, fieldText } from "./messages";

/** Field details go to their fields. An error that no field shows becomes the form message `root.server` (FF06). */
export function applyFormError<T extends FieldValues>(
    form: UseFormReturn<T, unknown, T>,
    cause: unknown,
    texts?: FeatureErrors,
) {
    const fields = Object.keys(form.getValues());
    const details = cause instanceof AppError ? cause.details : [];
    const known = details.filter(({ path }) => fields.includes(path));
    known.forEach((detail, index) =>
        form.setError(
            detail.path as Path<T>, // reason: checked above
            { type: "server", message: fieldText(detail, texts) },
            { shouldFocus: index === 0 },
        ),
    );
    if (known.length === 0 || known.length < details.length)
        form.setError("root.server", {
            type: cause instanceof AppError ? cause.code : "unknown", // the alert chooses its icon by it
            message: errorText(cause, texts),
        });
}
