import { ERROR_TEXT, type FeatureErrors } from "@hris/web-core/messages";

const uncertain = (where: string) => `Status penyimpanan belum pasti. Periksa ${where} dahulu.`;

/** The copy table of `docs/modules/organization/ui.md`, word by word (DS-W10). */
export const ORGANIZATION_TEXT = {
    title: "Struktur Organisasi",
    hint: "Atur divisi, posisi, jabatan, dan hak akses. Klik kotak untuk membuka detailnya.",
    search: "Cari divisi atau jabatan",
    empty: "Belum ada Divisi",
    emptyHint: "Tambahkan Divisi pertama.",
    emptyHintGroup: "Tambahkan Divisi pertama, atau salin dari Perusahaan lain.",
    noMatch: "Divisi atau jabatan tidak ditemukan",
    noMatchHint: "Ubah pencarian.",
    toggle: { open: "Buka", close: "Tutup" },
    noRights: "Belum ada hak akses",
    /** DS-HR05: a Group action names its Company before it runs. */
    scope: (company: string) => `Berlaku untuk 1 Perusahaan: ${company}.`,
    irreversible: "Tindakan ini tidak dapat dibatalkan.",
    noPosition: "Belum ada Posisi. Posisi ditambahkan di mode Grup, menu Struktur Organisasi, tab Posisi & Urutan.",
    uncertain: uncertain("struktur organisasi"),
    divisionSaved: "Divisi disimpan",
    divisionRemoved: "Divisi dihapus",
    removeDivision: (name: string) => `Hapus divisi ${name}?`,
    roleSaved: "Jabatan disimpan",
    roleRemoved: "Jabatan dihapus",
    removeRole: (name: string) => `Hapus jabatan ${name}?`,
    removeRoleEffect: "Hak akses jabatan ini ikut terhapus. Tindakan ini tidak dapat dibatalkan.",
} as const;

export const POSITION_TEXT = {
    title: "Posisi",
    hint: "Urutan 1 adalah posisi tertinggi. Seret baris, atau pakai Naik dan Turun.",
    unsaved: "Urutan berubah dan belum disimpan.",
    drag: (name: string) => `Seret: ${name}`,
    dragHelp: "Tekan spasi untuk mengangkat baris, pindahkan dengan panah, lalu tekan spasi lagi. Escape membatalkan.",
    lifted: (name: string) => `${name} diangkat.`,
    movedTo: (name: string, rank: number) => `${name} di urutan ${rank}.`,
    dropped: (name: string, rank: number) => `${name} diletakkan di urutan ${rank}.`,
    cancelled: (name: string) => `${name} kembali ke urutan semula.`,
    empty: "Belum ada Posisi",
    emptyHint: "Tambahkan tingkat jabatan, mulai dari yang tertinggi.",
    scope: "Berlaku untuk semua Perusahaan.",
    saved: "Posisi disimpan",
    removed: "Posisi dihapus",
    ordered: "Urutan posisi disimpan",
    remove: (name: string) => `Hapus posisi ${name}?`,
    uncertain: uncertain("daftar Posisi"),
} as const;

export const count = {
    roles: (n: number) => `${n} jabatan`,
    people: (n: number) => `${n} orang`,
    modules: (n: number) => (n === 0 ? ORGANIZATION_TEXT.noRights : `${n} modul`),
};

export const NAME_ERRORS = { "name.taken": ERROR_TEXT.name_taken } satisfies FeatureErrors;
export const DIVISION_ERRORS = {
    ...NAME_ERRORS,
    "parent_id.invalid": ERROR_TEXT.division_cycle,
    limit_reached:
        "Struktur divisi sudah mencapai batas tingkat atau jumlah. Pilih divisi induk lain, atau hapus divisi yang tidak dipakai.",
} satisfies FeatureErrors;
export const ROLE_ERRORS = { "position_id.taken": ERROR_TEXT.role_exists } satisfies FeatureErrors;

export const DIVISION_IN_USE = {
    in_use: "Divisi ini masih memiliki sub-divisi atau jabatan.",
} satisfies FeatureErrors;
export const POSITION_IN_USE = { in_use: "Posisi ini masih dipakai jabatan." } satisfies FeatureErrors;
/** Somebody received it since the page was read: then the number is not known here. */
export const roleInUse = (people: number): FeatureErrors =>
    people > 0 ? { in_use: `Jabatan ini masih dipegang ${people} orang.` } : {};
