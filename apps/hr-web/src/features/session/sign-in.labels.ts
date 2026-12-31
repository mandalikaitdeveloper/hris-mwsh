import { type FeatureErrors, UI_TEXT } from "@hris/web-core/messages";

/** The copy table of `ui.md`, word by word. */
export const SIGN_IN_TEXT = {
    title: "Selamat datang",
    signInTo: (appName: string) => `Masuk ke ${appName}`,
    namePlaceholder: "nama@perusahaan.com",
    codeTitle: "Verifikasi Dua Langkah",
    alerts: {
        ended: UI_TEXT.sessionEnded,
        restart: "Waktu verifikasi sudah habis. Masukkan kata sandi Anda lagi.",
        switch: UI_TEXT.switchFailed,
    },
    forgotPasswordAsk: "Lupa kata sandi?",
    forgotPassword: UI_TEXT.forgotPassword,
    codeHelp: "Buka aplikasi autentikator di HP Anda, lalu isi 6 angka yang tampil.",
    recoveryHelp: "Isi salah satu kode cadangan yang Anda simpan. Setiap kode hanya berlaku satu kali.",
    passwordHelp: "Kata sandi diminta lagi karena sudah lebih dari 8 jam.",
    trustHelp: "Jangan pilih di komputer yang dipakai bersama.",
    lostPhone: "HP hilang dan kode cadangan tidak ada? Hubungi HR perusahaan Anda.",
} as const;

export const CODE_ERRORS = {
    invalid_credentials: "Isian tidak sesuai. Coba lagi dengan kode terbaru, atau pilih Masuk dari Awal.",
} satisfies FeatureErrors;
