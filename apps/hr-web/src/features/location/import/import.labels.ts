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

/** The drop zone says it for a file of another kind, and the API for a file that is no text. */
export const NOT_CSV = "Berkas ini bukan CSV. Di Excel, simpan sebagai CSV UTF-8.";

/** A refused file: the API sends one detail, and its `path` holds the column or the line (api.md → Error codes). */
const FILE_TEXT: Record<string, (path: string, mode: "company" | "group") => string> = {
    file_type: () => NOT_CSV,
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

export const IMPORT_TEXT = {
    button: "Impor",
    title: "Impor Lokasi",
    back: "Kembali",
    hint: "Tambah atau perbarui banyak Lokasi dari satu berkas CSV.",
    hintGroup: "Satu berkas dapat berisi beberapa Perusahaan.",
    stepsName: "Langkah impor",
    steps: ["Unggah", "Periksa", "Hasil"],
    template: "Unduh Template",
    templateFor: (name: string) => `Template ini untuk Perusahaan ${name}.`,
    templateGroup: "Template ini untuk mode Grup. Isi Kode Perusahaan di setiap baris.",
    limits: "CSV, paling besar 1 MB dan 500 baris.",
    excel: "Di Excel, pilih Simpan Sebagai, lalu CSV UTF-8.",
    columns: "Kolom Berkas",
    column: "Kolom",
    required: "Wajib",
    yes: "Ya",
    no: "Tidak",
    example: "Contoh",
    help: "Keterangan",
    fileLabel: "Berkas CSV",
    check: "Periksa Berkas",
    checking: "Memeriksa berkas...",
    checkName: "Hasil pemeriksaan",
    new: "Baru",
    existing: "Sudah Ada",
    wrong: "Salah",
    perCompany: "Per Perusahaan",
    company: "Perusahaan",
    choiceName: "Lokasi yang sudah ada",
    skip: "Lewati Lokasi yang sudah ada",
    update: "Perbarui Lokasi yang sudah ada",
    updateHelp: "Sel opsional yang kosong tidak menghapus data lama.",
    submit: (rows: string) => `Impor ${rows} Baris`,
    replace: "Ganti Berkas",
    locked: (rows: string) => `Berkas belum bisa diimpor. Perbaiki ${rows} baris yang salah, lalu unggah lagi.`,
    lockedUpdate: (rows: string) =>
        `${rows} baris tidak dapat diperbarui. Perbaiki baris itu, atau pilih Lewati Lokasi yang sudah ada.`,
    download: "Unduh untuk Diperbaiki",
    downloadHelp: "Berisi semua baris. Kolom Alasan menjelaskan baris yang salah.",
    nothing: "Tidak ada yang berubah. Semua Lokasi di berkas ini sudah ada.",
    ignored: (names: string) => `Kolom ini tidak dikenal dan diabaikan: ${names}.`,
    wrongRows: "Baris yang Salah",
    line: "Baris",
    rowColumn: "Kolom",
    reason: "Alasan",
    firstRows: "Hanya 100 baris salah pertama. Unduh berkas untuk melihat semuanya.",
    confirmTitle: (companies: string) => `Impor ke ${companies} Perusahaan?`,
    cancel: "Batal",
    confirm: "Impor",
    running: "Impor sedang berjalan. Anda dapat menutup halaman ini.",
    done: "Impor selesai",
    resultName: "Hasil impor",
    added: "Ditambahkan",
    updated: "Diperbarui",
    unchanged: "Tidak Berubah",
    skipped: "Dilewati",
    seeList: "Lihat Lokasi",
    again: "Impor Lagi",
    failed: "Impor gagal. Tidak ada Lokasi yang berubah.",
    removed: "Impor ini sudah dihapus.",
    // The sentence of the actions of an Account. A second start is safe: it starts only what is still a preview.
    uncertain: "Hasilnya belum pasti. Ulangi tindakan ini untuk memastikan.",
    retry: "Coba Lagi",
} as const;
