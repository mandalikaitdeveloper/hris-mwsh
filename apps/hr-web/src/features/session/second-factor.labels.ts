import type { FeatureErrors } from "@hris/web-core/messages";

/** The copy table of `ui.md`, word by word. */
export const FACTOR_TEXT = {
    setupTitle: "Pasang Verifikasi Dua Langkah",
    why: "Aplikasi HR menyimpan data pribadi karyawan. Karena itu setiap akun memakai kode tambahan dari HP.",
    stepInstall: "Pasang aplikasi autentikator di HP Anda, misalnya Google Authenticator atau Microsoft Authenticator.",
    stepScan: "Pindai kode QR ini dengan aplikasi itu.",
    stepCode: "Isi 6 angka yang tampil di aplikasi.",
    byHand: "Tidak dapat memindai? Ketik kunci ini di aplikasi autentikator.",
    openApp: "Buka Aplikasi Autentikator",
    lostAnswer:
        "Koneksi terputus sebelum pemasangan terkonfirmasi. Masuk lagi dengan kata sandi Anda. Jika aplikasi meminta kode verifikasi, pemasangan sudah berhasil. Buat kode cadangan dari menu akun.",
    startOver: "Masuk dari Awal",
    keyCopied: "Kunci disalin",
    copyRefused: "Teks belum tersalin. Pilih teksnya, lalu salin sendiri.",
    codesTitle: "Simpan Kode Cadangan",
    codesUse: "Pakai kode ini untuk masuk jika HP Anda hilang. Setiap kode hanya berlaku satu kali.",
    codesOnce: "Kode ini tidak akan tampil lagi.",
    codesCopied: "Kode cadangan disalin",
    saved: "Saya sudah menyimpan kode ini",
    savedMissing: "Simpan kodenya, lalu centang kotak ini.",
    newTitle: "Kode Cadangan",
    newText: "Buat sepuluh kode baru jika kode lama hilang atau hampir habis. Kode lama tidak berlaku lagi.",
    fileName: "kode-cadangan.txt",
} as const;

export const NEW_CODES_ERRORS = {
    "code.invalid":
        "Kode tidak sesuai atau sudah dipakai. Tunggu kode berikutnya di aplikasi autentikator, lalu coba lagi.",
} satisfies FeatureErrors;
