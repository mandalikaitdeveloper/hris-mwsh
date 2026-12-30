import type { ErrorBody } from "@hris/api-client";
import { AppError, GENERIC_TEXT } from "../app-error";

/** Known codes and their Indonesian text. A 4xx with an unknown code gets a neutral text. */
const TEXT: Record<string, string> = {
    unauthenticated: "Sesi Anda sudah berakhir. Masuk lagi.",
    invalid_credentials: "Email atau kata sandi salah.",
    permission_denied: "Anda tidak punya izin untuk tindakan ini.",
    not_found: "Data tidak ditemukan.",
    stale_version: "Data ini sudah berubah. Muat ulang untuk melihat yang terbaru.",
    invalid_state: "Status data sudah berubah. Muat ulang, lalu periksa lagi.",
    validation_failed: "Periksa lagi isian Anda.",
    idempotency_in_progress: "Permintaan ini masih diproses. Tunggu sebentar.",
    rate_limited: "Terlalu banyak permintaan. Coba lagi sebentar lagi.",
    timeout: "Server terlalu lama menjawab. Coba lagi.",
    name_taken: "Nama ini sudah dipakai.",
};

export function appError(status: number, code: string, requestId: string, details: AppError["details"] = []) {
    const known = TEXT[code];
    const message = known ?? (status >= 500 ? GENERIC_TEXT : "Permintaan ditolak.");
    return new AppError({ status, code, message, details, requestId });
}

type Result<T> = { data?: T; error?: ErrorBody; response: Response };

/** The one place that reads an answer of the API: the data, or an AppError (FD03). */
export function unwrap<T>({ data, error, response }: Result<T>): T {
    if (response.ok) return data as T; // reason: a 204 has no body and its type is `undefined`
    const requestId = error?.request_id ?? response.headers.get("X-Request-Id") ?? "";
    const details = (error?.details ?? []).map(({ path, message }) => ({ path, message }));
    return fail(appError(response.status, error?.code ?? "unknown", requestId, details));
}

function fail(error: AppError): never {
    throw error;
}
