import type { ErrorBody } from "@hris/api-client";
import { AppError } from "../app-error";
import { ERROR_TEXT, isKnownCode } from "../messages";

/** The text comes from `messages.ts`. A code that this build does not know gets a neutral text (FU12). */
export function appError(status: number, code: string, requestId: string, details: AppError["details"] = []) {
    const fallback = status >= 500 ? ERROR_TEXT.internal : ERROR_TEXT.unknown;
    const message = isKnownCode(code) ? ERROR_TEXT[code] : fallback;
    return new AppError({ status, code, message, details, requestId });
}

type Result<T> = { data?: T; error?: ErrorBody; response: Response };

/** The one place that reads an answer of the API: the data, or an AppError (FD03). */
export function unwrap<T>({ data, error, response }: Result<T>): T {
    if (response.ok) return data as T; // reason: a 204 has no body and its type is `undefined`
    const requestId = error?.request_id ?? response.headers.get("X-Request-Id") ?? "";
    const details = (error?.details ?? []).map(({ path, code, message }) => ({ path, code, message }));
    return fail(appError(response.status, error?.code ?? "unknown", requestId, details));
}

function fail(error: AppError): never {
    throw error;
}
