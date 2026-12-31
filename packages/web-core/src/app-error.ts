import { createSerializationAdapter } from "@tanstack/react-router";
import { ERROR_TEXT, type FeatureErrors, helpCode, isKnownCode } from "./messages";

export type FieldDetail = { path: string; code: string; message: string };
type Shape = { status: number; code: string; message: string; details: FieldDetail[]; requestId: string };

/** The only error that a server function sends to the browser. Its text is safe to show (FS06). */
export class AppError extends Error {
    readonly status: number;
    readonly code: string;
    readonly details: FieldDetail[];
    readonly requestId: string;

    constructor({ status, code, message, details, requestId }: Shape) {
        super(message);
        this.name = "AppError";
        this.status = status;
        this.code = code;
        this.details = details;
        this.requestId = requestId;
    }
}

/** Start sends only the message of an unknown Error class. The adapter keeps status, code, and details. */
export const appErrorAdapter = createSerializationAdapter({
    key: "app-error",
    test: (value: unknown): value is AppError => value instanceof AppError,
    toSerializable: ({ status, code, message, details, requestId }): Shape => ({
        status,
        code,
        message,
        details,
        requestId,
    }),
    fromSerializable: (shape: Shape) => new AppError(shape),
});

/** An error that the browser itself finds, for example a lost network. */
export const webError = (
    status: number,
    code: "no_connection" | "app_outdated" | "payload_too_large" | "unavailable" | "internal" | "unknown",
) => new AppError({ status, code, message: ERROR_TEXT[code], details: [], requestId: "" });

/**
 * The text for any failure. `texts` holds better texts of the feature. A failure without a next step for the user
 * shows a help code. Everything that is no AppError is a defect in the browser: it never shows its own message (FS06).
 */
export function errorText(cause: unknown, texts: FeatureErrors = {}): string {
    if (!(cause instanceof AppError)) return ERROR_TEXT.internal;
    const { code, status, message, requestId } = cause;
    const own = (texts as Record<string, string | undefined>)[code];
    if (own) return own;
    return status >= 500 || !isKnownCode(code) ? message + helpCode(requestId) : message;
}

/** The save may have happened: no answer arrived, or the API stopped in the middle (DS-M07). */
export const isUncertain = (cause: unknown) =>
    !(cause instanceof AppError) || cause.code === "no_connection" || cause.status >= 500;
