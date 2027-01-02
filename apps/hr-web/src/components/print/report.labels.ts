import { AppError, errorText } from "@hris/web-core/app-error";
import { formatNumber, type TimeZone } from "@hris/web-core/format";
import { type FeatureErrors, fieldText } from "@hris/web-core/messages";

/** A list of people or Companies has no place of work, so a report shows the time of Jakarta and says WIB (ADR 0014). */
export const REPORT_ZONE: TimeZone = "Asia/Jakarta";

export const REPORT_TEXT = {
    noFile: "Tidak ada data untuk diunduh.",
    noPrint: "Tidak ada data untuk dicetak.",
    preparing: "Menyiapkan data cetak...",
    gone: "Data cetak tidak tersedia. Buka lagi dari daftar.",
    everything: "Semua data",
    /** The filter of a print, in words. */
    search: (text: string) => `Cari "${text}"`,
    selected: (rows: number) => `${formatNumber(rows)} baris terpilih`,
    printed: (time: string, person: string) => `Dicetak ${time} oleh ${person}`,
} as const;

const OLD_SELECTION = "Sebagian baris terpilih sudah berubah. Pilih ulang barisnya.";
const BUSY = "Terlalu banyak unduhan. Coba lagi sebentar lagi.";
const REPORT_ERRORS = {
    not_found: OLD_SELECTION,
    invalid_state: OLD_SELECTION,
    rate_limited: BUSY,
    unavailable: BUSY,
    payload_too_large: "Terlalu banyak baris terpilih. Kurangi pilihan, atau pakai filter.",
} satisfies FeatureErrors;

/** Only the API knows the count over the cap, so its own text is shown. */
export function reportProblem(cause: unknown) {
    const cap = cause instanceof AppError && cause.details.find(({ path }) => path === "rows");
    return cap ? fieldText(cap) : errorText(cause, REPORT_ERRORS);
}
