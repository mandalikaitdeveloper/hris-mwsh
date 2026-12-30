import type { Division } from "@hris/api-client";
import type { FeatureErrors } from "@hris/web-core/messages";

/** A new value of the enum fails the type check here (FU07). */
export const DIVISION_STATUS = { active: "Aktif", inactive: "Nonaktif" } satisfies Record<Division["status"], string>;

export const DIVISION_ERRORS = {
    "name.taken": "Nama divisi ini sudah dipakai. Gunakan nama lain.",
    // A create without an `Idempotency-Key`: the row may exist, so the text sends the user to the list first (DS-M07).
    no_connection: "Koneksi terputus sebelum penyimpanan terkonfirmasi. Periksa daftar divisi sebelum menyimpan lagi.",
} satisfies FeatureErrors;

/** Every sentence of this feature. A button, a field label, and a column header stay in the component (FU11). */
export const DIVISION_TEXT = {
    saved: "Divisi disimpan",
    deactivated: "Divisi dinonaktifkan",
    empty: "Belum ada divisi. Tambahkan divisi pertama untuk mulai mengelompokkan karyawan.",
    emptyForReader: "Belum ada divisi di perusahaan ini.",
    noMatch: "Divisi tidak ditemukan. Ubah filter untuk melihat divisi lain.",
    deactivate: (name: string) => `Nonaktifkan divisi ${name}?`,
    deactivateEffect:
        "Divisi ini tidak dapat dipilih lagi untuk karyawan. Data karyawan yang sudah ada tidak berubah.",
};
