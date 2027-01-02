import type { components } from "@hris/api-client";
import { ERROR_TEXT, type FeatureErrors } from "@hris/web-core/messages";

type Schemas = components["schemas"];
type AccessState = Schemas["AccountRowDTO"]["access_state"];

/** A new state of the contract fails the type check here (FU07). */
export const ACCESS_STATE = {
    no_password: "Belum Aktif",
    active: "Aktif",
    closed: "Ditutup",
} satisfies Record<AccessState, string>;
export const ACCESS_TONE = {
    no_password: "warning",
    active: "success",
    closed: "neutral",
} as const satisfies Record<AccessState, string>;

/** The copy table of `docs/modules/organization/ui.md`, word by word (DS-W10). */
export const PEOPLE_TEXT = {
    title: "Pengguna",
    hint: "Orang yang dapat memakai aplikasi HR.",
    searchHint: "Cari nama atau nama pengguna",
    empty: "Belum ada Pengguna",
    emptyHint: "Tambahkan orang yang mengelola HR.",
    noMatch: "Pengguna tidak ditemukan",
    noMatchHint: "Ubah pencarian atau filter.",
    none: "Belum ada",
    /** The filters of a print, in words. */
    filter: {
        access: (state: AccessState) => `Status Akses: ${ACCESS_STATE[state]}`,
        company: (name: string) => `Perusahaan: ${name}`,
    },
    notFilled: "Belum diisi",
    needsRole: "Pilih minimal satu Perusahaan, atau satu Role Grup.",
    anotherCompany: "Tambah perusahaan lain",
    /** DS-HR05: a Group action names its Companies and their count before it runs. */
    scope: (companies: string[]) => `Berlaku untuk ${companies.length} Perusahaan: ${companies.join(", ")}.`,
    everyCompany: "Berlaku untuk semua Perusahaan.",
    noRole: "Belum ada Jabatan",
    noGroupRole: "Belum ada Role Grup",
    saved: "Pengguna disimpan",
    roleSaved: "Jabatan disimpan",
    groupRoleSaved: "Role Grup disimpan",
    /** Tambah has no `Idempotency-Key`, so the person looks at the list first (DS-M07, S11). */
    uncertain: "Status penyimpanan belum pasti. Periksa daftar Pengguna dahulu.",
    uncertainPerson: "Status penyimpanan belum pasti. Periksa data Pengguna ini dahulu.",
    /** A repeat changes nothing twice. */
    uncertainAction: "Hasilnya belum pasti. Ulangi tindakan ini untuk memastikan.",
    fromEmployee: "Nama ini berasal dari data karyawan.",
    own: "Anda tidak dapat mengubah akses Anda sendiri.",
    take: (person: string, company: string) => `Keluarkan ${person} dari ${company}?`,
    takeEffect: "Orang ini langsung kehilangan akses ke Perusahaan tersebut.",
    takeGroupRole: (person: string, role: string) => `Keluarkan ${person} dari Role Grup ${role}?`,
    takeGroupRoleEffect: "Orang ini langsung kehilangan akses ke mode Grup.",
    taking: "Mengeluarkan...",
    taken: (person: string) => `${person} dikeluarkan`,
    access: "Tautan Akses",
    accessHint: "Tautan baru menggantikan tautan sebelumnya.",
    /** After a Jabatan or a Group role was given to a person without a password. */
    linkEnded:
        "Bila haknya bertambah, tautan yang belum dipakai tidak berlaku lagi. Buat tautan baru bila orang ini belum memiliki kata sandi.",
    linking: "Membuat...",
    linkTitle: (person: string) => `Kirim tautan ini ke ${person}`,
    linkOnce: {
        activate: "Tautan hanya tampil sekali dan berlaku 24 jam.",
        reset: "Tautan hanya tampil sekali dan berlaku 1 jam.",
    } satisfies Record<Schemas["AccessLinkDTO"]["purpose"], string>,
    linkCopied: "Tautan disalin",
    end: (person: string) => `Akhiri semua akses ${person}?`,
    endEffect: "Orang ini langsung keluar dari semua perangkat dan harus masuk lagi.",
    ending: "Mengakhiri...",
    ended: "Semua akses diakhiri",
    reset: (person: string) => `Atur ulang verifikasi ${person}?`,
    resetEffect:
        "Orang ini langsung keluar dari semua perangkat, lalu memasang verifikasi dua langkah lagi saat masuk.",
    resetting: "Mengatur ulang...",
    resetDone: "Verifikasi diatur ulang",
} as const;

const EMAIL_TAKEN = { "email.taken": ERROR_TEXT.email_taken } satisfies FeatureErrors;

/** In the Company mode a refusal says nothing about the reason: it could name another Company (BR17). */
export const PERSON_ERRORS = {
    company: { ...EMAIL_TAKEN, permission_denied: "Akses orang ini diatur oleh HR Grup." },
    group: EMAIL_TAKEN,
} satisfies Record<"company" | "group", FeatureErrors>;

/** In the Group mode, nobody makes a link for a person with a right that they cannot give. */
export const LINK_ERRORS = {
    company: PERSON_ERRORS.company,
    group: {
        permission_denied:
            "Anda tidak dapat membuat tautan untuk orang ini, karena ia memiliki hak akses yang tidak dapat Anda berikan.",
    },
} satisfies Record<"company" | "group", FeatureErrors>;
