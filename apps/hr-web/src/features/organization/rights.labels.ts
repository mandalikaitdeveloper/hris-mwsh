import type { FeatureErrors } from "@hris/web-core/messages";
import type { ChangeReason } from "./rights.schema";

/** A new reason of the contract fails the type check here (FU07). */
export const CHANGE_REASONS = {
    first_setup: "Penyiapan awal",
    duty_added: "Tugas bertambah",
    duty_removed: "Tugas berkurang",
    wrong_data: "Perbaikan data",
    other: "Lainnya",
} satisfies Record<ChangeReason, string>;
export const REASON_OPTIONS = Object.entries(CHANGE_REASONS).map(([value, label]) => ({ value, label }));

/** The copy table of `docs/modules/organization/ui.md`, word by word (DS-W10). */
export const RIGHTS_TEXT = {
    notYours: "Anda tidak memiliki hak ini, jadi Anda tidak dapat memberikannya.",
    own: "Anda tidak dapat mengubah hak akses Anda sendiri.",
    atOnce: (people: number) => `Perubahan langsung berlaku untuk ${people} orang.`,
    revoke: (people: number) => `Cabut hak akses dari ${people} orang?`,
    revokeEffect: (name: string) => `Orang yang memegang ${name} langsung kehilangan hak yang dicabut.`,
    saved: "Hak akses disimpan",
    uncertain: "Status penyimpanan belum pasti. Periksa hak akses dahulu.",
    holders: "Pemegang",
    noHolder: "Belum ada orang yang memegangnya.",
    moreHolders: (people: number) => `dan ${people} orang lainnya`,
    holdJabatan: (people: number) => `${people} orang memegang Jabatan ini`,
    holdGroupRole: (people: number) => `${people} orang memegang Role Grup ini`,
} as const;

export const GROUP_ROLE_TEXT = {
    title: "Role Grup",
    hint: "Hak akses untuk menyiapkan semua Perusahaan.",
    empty: "Belum ada Role Grup lain",
    emptyHint: "Tambahkan role untuk orang yang menyiapkan semua Perusahaan.",
    everyRight: "Semua hak",
    saved: "Role Grup disimpan",
    removed: "Role Grup dihapus",
    remove: (name: string) => `Hapus role ${name}?`,
    uncertain: "Status penyimpanan belum pasti. Periksa daftar Role Grup dahulu.",
} as const;

/** Somebody received it since the page was read: then the number is not known here. */
export const groupRoleInUse = (people: number): FeatureErrors =>
    people > 0 ? { in_use: `Role ini masih dipegang ${people} orang.` } : {};
