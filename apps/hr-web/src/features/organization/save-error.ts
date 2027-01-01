import { errorText, isUncertain } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import type { FeatureErrors } from "@hris/web-core/messages";
import type { FieldValues, UseFormReturn } from "react-hook-form";

/** No operation here has an `Idempotency-Key`, so a lost answer sends the person to the data first (DS-M07, S11). */
export type SaveTexts = { errors?: FeatureErrors; uncertain: string };

export const saveErrorText = (cause: unknown, { errors, uncertain }: SaveTexts) =>
    isUncertain(cause) ? uncertain : errorText(cause, errors);

export function applySaveError<T extends FieldValues>(
    form: UseFormReturn<T, unknown, T>,
    cause: unknown,
    texts: SaveTexts,
) {
    if (!isUncertain(cause)) return applyFormError(form, cause, texts.errors);
    form.setError("root.server", { type: "no_connection", message: texts.uncertain });
}
