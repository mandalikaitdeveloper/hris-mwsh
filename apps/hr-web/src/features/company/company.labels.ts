import type { components } from "@hris/api-client";
import type { FeatureErrors } from "@hris/web-core/messages";

type Schemas = components["schemas"];
type Status = Schemas["CompanyDTO"]["status"];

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

/** The copy table of `docs/modules/company/ui.md`, word by word (DS-W10). */
export const COMPANY_TEXT = {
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
    saved: "Perusahaan disimpan",
    deactivated: "Perusahaan dinonaktifkan",
    activated: "Perusahaan diaktifkan",
    /** Tambah has no `Idempotency-Key`, so the person looks at the list first (DS-M07, S11). */
    uncertain: "Status penyimpanan belum pasti. Periksa daftar Perusahaan dahulu.",
} as const;
