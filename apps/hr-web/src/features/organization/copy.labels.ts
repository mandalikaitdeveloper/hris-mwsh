import type { FeatureErrors } from "@hris/web-core/messages";
import { ORGANIZATION_TEXT } from "./organization.labels";

/** The copy table of `docs/modules/organization/ui.md`, word by word (DS-W10). */
export const COPY_TEXT = {
    title: "Salin Struktur",
    hint: "Salin Divisi dan Jabatan ke Perusahaan lain.",
    steps: ["Pilih Perusahaan", "Periksa", "Salin"],
    fresh: "Divisi dan Jabatan baru",
    skipped: "Dilewati karena sudah ada",
    nothingNew: "Tidak ada Divisi atau Jabatan baru untuk disalin.",
    nothingSkipped: "Tidak ada yang dilewati.",
    withRights: "Salin juga hak aksesnya",
    rightsGo: "Ikut disalin",
    rightsStay: "Tidak disalin",
    done: "Struktur disalin",
    uncertain: ORGANIZATION_TEXT.uncertain,
} as const;

export const COPY_ERRORS = {
    stale_version: "Struktur asal sudah berubah. Periksa kembali sebelum menyalin.",
} satisfies FeatureErrors;
