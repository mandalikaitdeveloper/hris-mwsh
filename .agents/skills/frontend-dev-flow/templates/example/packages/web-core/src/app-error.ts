import { createSerializationAdapter } from "@tanstack/react-router";

export type FieldDetail = { path: string; message: string };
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

export const GENERIC_TEXT = "Terjadi kesalahan di server. Coba lagi.";
/** Text for any failure: our own text, or the text for a lost connection. */
export const errorText = (cause: unknown) =>
    cause instanceof AppError ? cause.message : "Koneksi terputus. Periksa jaringan, lalu coba lagi.";

/** The save may have happened: the answer was lost, or the API ran out of time (DS-M07). */
export const isUncertain = (cause: unknown) => !(cause instanceof AppError) || cause.status >= 500;
