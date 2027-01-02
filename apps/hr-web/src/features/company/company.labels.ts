import type { components } from "@hris/api-client";
import type { FeatureErrors } from "@hris/web-core/messages";

type Schemas = components["schemas"];
type Status = Schemas["CompanyDTO"]["status"];
type LogoKind = Schemas["CompanyLogoUploadInput"]["content_type"];

/** A new value of an enum fails the type check here (FU07). */
export const COMPANY_STATUS = { active: "Aktif", inactive: "Nonaktif" } satisfies Record<Status, string>;
export const STATUS_TONE = { active: "success", inactive: "neutral" } as const satisfies Record<Status, string>;

export const DEACTIVATION_REASONS = {
    operations_ended: "Kegiatan berhenti",
    operations_paused: "Berhenti sementara",
    wrong_data: "Salah data",
    other: "Lainnya",
} satisfies Record<Schemas["CompanyDeactivationInput"]["reason"], string>;

export const ACTIVATION_REASONS = {
    operations_resumed: "Kegiatan dimulai lagi",
    wrong_deactivation: "Salah dinonaktifkan",
    other: "Lainnya",
} satisfies Record<Schemas["CompanyActivationInput"]["reason"], string>;

export const COMPANY_ERRORS = { "code.taken": "Kode ini sudah dipakai." } satisfies FeatureErrors;

/** What stopped a logo before the API could say it, or without its answer. */
export const LOGO_PROBLEMS = {
    tooLarge: "File ini lebih besar dari 2 MB. Pilih gambar yang lebih kecil.",
    refused: "File ini bukan gambar JPEG atau PNG yang dapat dibaca.",
    failed: "Logo belum tersimpan. Data Perusahaan tidak berubah.",
    uncertain: "Status logo belum pasti. Periksa logo di halaman ini, atau coba lagi.",
} as const;
export const LOGO_ERRORS = {
    payload_too_large: LOGO_PROBLEMS.tooLarge,
    validation_failed: LOGO_PROBLEMS.refused,
} satisfies FeatureErrors;
/** The kinds that the file chooser offers. */
export const LOGO_KINDS = "image/jpeg,image/png" satisfies `${LogoKind},${LogoKind}`;

/** The steps of the Group start, and the name of the Group. */
export const SETUP_TEXT = {
    done: "Selesai",
    open: "Belum diisi",
    active: (companies: number) => `${companies} aktif`,
    left: (company: string) => `${company} belum diisi`,
    leftCount: (companies: number) => `${companies} Perusahaan belum diisi`,
    nameScope: "Berlaku untuk semua Perusahaan.",
    nameSaved: "Nama Grup disimpan",
    nameUncertain: "Status penyimpanan belum pasti. Periksa nama Grup dahulu.",
} as const;

/** The copy table of `docs/modules/company/ui.md`, word by word (DS-W10). */
export const COMPANY_TEXT = {
    /** The filter of a print, in words. */
    statusFilter: (status: string) => `Status: ${status}`,
    listTitle: "Perusahaan",
    listHint: "Semua Perusahaan dalam Grup.",
    profileTitle: "Profil Perusahaan",
    searchHint: "Cari nama atau kode",
    codeHelp: "Singkatan yang unik, paling banyak 20 karakter. Contoh: PTA.",
    empty: "Belum ada Perusahaan",
    emptyHint: "Tambahkan Perusahaan pertama untuk memulai.",
    noMatch: "Perusahaan tidak ditemukan",
    noMatchHint: "Ubah pencarian atau filter.",
    notFilled: "Belum diisi",
    deactivate: (name: string) => `Nonaktifkan ${name}?`,
    deactivateEffect: "Semua orang di Perusahaan ini langsung tidak dapat memakai aplikasi. Datanya tetap tersimpan.",
    activate: (name: string) => `Aktifkan ${name}?`,
    activateEffect: "Orang dengan akses dapat memakai aplikasi lagi.",
    logoHelp: "JPEG atau PNG, paling besar 2 MB.",
    logoSending: "Mengunggah...",
    logoSaved: "Logo disimpan",
    removeLogo: (name: string) => `Hapus logo ${name}?`,
    removeLogoEffect: "Inisial Perusahaan tampil sebagai gantinya. Tindakan ini tidak dapat dibatalkan.",
    logoRemoving: "Menghapus...",
    logoRemoved: "Logo dihapus",
    saved: "Perusahaan disimpan",
    deactivated: "Perusahaan dinonaktifkan",
    activated: "Perusahaan diaktifkan",
    /** Tambah has no `Idempotency-Key`, so the person looks at the list first (DS-M07, S11). */
    uncertain: "Status penyimpanan belum pasti. Periksa daftar Perusahaan dahulu.",
} as const;
