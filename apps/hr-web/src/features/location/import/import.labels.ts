/** The copy table of `docs/modules/location/ui.md` → Import, word by word (DS-W10). */
import { AppError, errorText } from "@hris/web-core/app-error";
import type { ImportCompany } from "./import.server";

const BUSY = "Impor lain sedang berjalan di Perusahaan ini. Coba lagi setelah selesai.";

/** A new failure of the contract fails the type check here (FU07). */
const FAILURES = {
    rows_changed: (rows: number) => `Data berubah setelah pemeriksaan, dan ${rows} baris menjadi salah.`,
    right_lost: () => "Hak impor sudah dicabut.",
    stopped: () => "Impor berhenti. Coba lagi.",
    busy: () => BUSY,
} satisfies Record<NonNullable<ImportCompany["failure"]>, (rows: number) => string>;

export const failureText = (failure: NonNullable<ImportCompany["failure"]>, rows: number) => FAILURES[failure](rows);

/** A refused file: the API sends one detail, and its `path` holds the column or the line (api.md → Error codes). */
const FILE_TEXT: Record<string, (path: string, mode: "company" | "group") => string> = {
    file_type: () => "Berkas ini bukan CSV. Di Excel, simpan sebagai CSV UTF-8.",
    file_broken: (line) => `Berkas rusak di baris ${line}.`,
    column_missing: (column) => `Kolom ${column} tidak ada.`,
    column_repeated: (column) => `Kolom ${column} ada dua kali.`,
    column_foreign: (_, mode) =>
        mode === "group"
            ? "Berkas ini memakai template Perusahaan. Unduh template Grup."
            : "Berkas ini memakai template Grup. Unduh template Perusahaan.",
    too_many_rows: () => "Berkas berisi lebih dari 500 baris.",
    no_rows: () => "Berkas tidak berisi data.",
};

export const TOO_LARGE = "Berkas lebih besar dari 1 MB.";

/** The text of a refused upload or start. The text of the API is never read. */
export function importProblem(cause: unknown, mode: "company" | "group") {
    if (!(cause instanceof AppError)) return errorText(cause);
    if (cause.status === 413) return TOO_LARGE;
    const detail = cause.details[0];
    const text = cause.status === 422 && detail ? FILE_TEXT[detail.code] : undefined;
    if (detail && text) return text(detail.path, mode);
    return errorText(cause, { invalid_state: BUSY });
}
