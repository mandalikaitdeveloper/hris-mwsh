import type { DetailCode, ErrorCode } from "@hris/api-client";

/** Codes that the web app sets itself: the API did not answer, or its answer never arrived. */
type WebCode = "no_connection" | "app_outdated" | "unknown";

/** The one Indonesian text per code (FU12). A new code of the contract fails the type check here. */
export const ERROR_TEXT = {
    bad_request: "Permintaan tidak dapat diproses. Muat ulang halaman, lalu coba lagi.",
    code_taken: "Kode ini sudah dipakai.",
    conflict: "Isian ini sudah dipakai oleh data lain. Gunakan isian lain.",
    division_cycle: "Divisi tidak dapat dipindahkan ke bawah dirinya sendiri.",
    email_taken: "Email ini tidak dapat dipakai. Periksa kembali, atau hubungi HR Grup.",
    idempotency_in_progress: "Penyimpanan sebelumnya masih diproses. Tunggu sebentar, lalu coba lagi.",
    idempotency_key_reused: "Isian berbeda dari pengiriman sebelumnya. Tutup formulir ini, lalu buka lagi.",
    import_has_errors: "Berkas belum bisa diimpor. Perbaiki baris yang salah, lalu unggah lagi.",
    in_use: "Data ini masih dipakai oleh data lain. Lepaskan dahulu, lalu coba lagi.",
    internal: "Terjadi kendala di sistem. Coba lagi.",
    invalid_credentials: "Nama pengguna atau kata sandi salah. Coba lagi.",
    invalid_state: "Status data ini sudah berubah. Muat ulang untuk melihat status terbaru.",
    limit_reached: "Jumlah data sudah mencapai batas. Hapus yang tidak dipakai, lalu coba lagi.",
    method_not_allowed: "Permintaan tidak dapat diproses. Muat ulang halaman, lalu coba lagi.",
    name_taken: "Nama ini sudah dipakai di tempat yang sama.",
    not_found: "Data ini tidak ditemukan. Mungkin sudah dihapus, atau Anda tidak memiliki akses.",
    payload_too_large: "Berkas atau isian terlalu besar. Perkecil, lalu coba lagi.",
    permission_denied: "Anda tidak memiliki akses untuk tindakan ini. Hubungi HR perusahaan Anda jika membutuhkannya.",
    rate_limited: "Terlalu banyak percobaan. Tunggu paling lama 15 menit, lalu coba lagi.",
    role_exists: "Jabatan ini sudah ada di divisi tersebut.",
    stale_version: "Data ini sudah diubah sejak Anda membukanya. Muat ulang untuk melihat data terbaru.",
    system_role: "Administrator Sistem tidak dapat diubah.",
    timeout: "Proses ini terlalu lama. Coba lagi.",
    unauthenticated: "Waktu masuk Anda sudah berakhir. Masuk lagi untuk melanjutkan.",
    unavailable: "Aplikasi tidak dapat digunakan untuk sementara. Coba lagi beberapa menit lagi.",
    validation_failed: "Ada isian yang belum sesuai. Periksa kembali isian Anda.",
    no_connection: "Koneksi terputus. Periksa jaringan Anda, lalu coba lagi.",
    app_outdated: "Aplikasi sudah diperbarui. Muat ulang halaman untuk melanjutkan.",
    unknown: "Permintaan tidak dapat diproses. Coba lagi.",
} satisfies Record<ErrorCode | WebCode, string>;
/** Sentences that both apps show on many screens. */
export const UI_TEXT = {
    changedElsewhere: "Data ini sudah berubah. Muat ulang untuk melihat data terbaru.",
    discard: "Buang perubahan?",
    discardEffect: "Perubahan yang belum disimpan akan hilang.",
    /** Only for an operation with an `Idempotency-Key`: the promise in the last sentence needs it (S11). */
    uncertain:
        "Status penyimpanan belum pasti. Pilih Kirim Ulang untuk memastikan. Data tidak akan tersimpan dua kali.",
    newVersion: "Versi baru tersedia. Simpan pekerjaan Anda, lalu muat ulang.",
    sessionEnded: "Waktu masuk Anda sudah berakhir. Masuk lagi untuk melanjutkan.",
    pageFailed: "Halaman belum dapat dimuat",
    pageRefused: "Anda tidak memiliki akses ke halaman ini",
    pageMissing: "Halaman tidak ditemukan",
    switchFailed: "Aplikasi ini belum dapat dibuka dari sana. Masuk di sini untuk melanjutkan.",
    switching: "Membuka aplikasi...",
    forgotPassword: "Hubungi HR perusahaan Anda. HR akan mengirim tautan lewat WhatsApp untuk membuat kata sandi baru.",
    listPageGone: "Halaman ini tidak ada lagi.",
    pinRefused: "Ruang tabel tidak cukup. Lebarkan jendela atau lepas pin lain.",
    /** For a screen reader, at the handle of a row that can be dragged. */
    dragHint: "Tekan spasi untuk mengangkat baris, pindahkan dengan panah, lalu tekan spasi lagi. Escape membatalkan.",
    greeting: (name: string) => `Selamat datang, ${name}`,
    /** The texts of `FileDropZone`. A caller can set its own text for each refusal. */
    fileDrop: "Tarik berkas ke sini atau pilih berkas",
    fileKind: "Jenis berkas ini tidak didukung.",
    fileSeveral: "Pilih satu berkas saja.",
    fileTooLarge: "Berkas terlalu besar.",
} as const;

/** The texts of `SubmitButton`. An edit form without a change shows no line. */
export const SUBMIT_TEXT = { busy: "Menyimpan...", empty: "Lengkapi", wrong: "Perbaiki", unchanged: "" } as const;

export type KnownCode = keyof typeof ERROR_TEXT;

/** Better texts of one feature, in its `labels.ts`: by error code, or by `<field>.<detail code>`. */
export type FeatureErrors = Partial<Record<ErrorCode | "no_connection" | `${string}.${DetailCode}`, string>>;

export const isKnownCode = (code: string): code is KnownCode => Object.hasOwn(ERROR_TEXT, code);

/** The user reads it to HR, who passes it on. Support finds the log line by the start of the request id. */
export const helpCode = (requestId: string) =>
    requestId ? ` Kode bantuan: ${requestId.slice(0, 8).toUpperCase()}.` : "";

type Detail = { path: string; code: string; message: string };

/** Text at a field. Only the API knows why a value is `invalid`, so its own text is shown as a sentence. */
export function fieldText({ path, code, message }: Detail, texts: FeatureErrors = {}): string {
    const own = (texts as Record<string, string | undefined>)[`${path}.${code}`];
    if (own) return own;
    if (code === "required") return "Wajib diisi.";
    if (code === "taken") return "Sudah dipakai. Gunakan yang lain.";
    const text = message.trim();
    return text.charAt(0).toUpperCase() + text.slice(1) + (/[.?!]$/.test(text) ? "" : ".");
}
