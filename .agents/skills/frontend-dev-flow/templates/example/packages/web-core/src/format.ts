/** The three zones of Indonesia. The zone of a value comes from the API, never from the browser (FD08). */
export type TimeZone = "Asia/Jakarta" | "Asia/Makassar" | "Asia/Jayapura";

const number = new Intl.NumberFormat("id-ID");
const day = (month: "long" | "short") =>
    new Intl.DateTimeFormat("id-ID", { day: "numeric", month, year: "numeric", timeZone: "UTC" });
const shortDay = day("short");
const longDay = day("long");

export const formatNumber = (value: number) => number.format(value);

/** "Rp1.500.000". Not `style: "currency"`: Bun and Chromium put different characters after "Rp". */
export const formatRupiah = (value: number) => `${value < 0 ? "-" : ""}Rp${number.format(Math.abs(value))}`;

/** A calendar date, "2027-08-17". It has no zone, so it is never shifted. */
export const formatDate = (date: string) => shortDay.format(new Date(`${date.slice(0, 10)}T00:00:00Z`));
export const formatLongDate = (date: string) => longDay.format(new Date(`${date.slice(0, 10)}T00:00:00Z`));

const inZone = (timeZone: TimeZone, options: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat("id-ID", { ...options, timeZone, timeZoneName: "short" });

/** A moment, for example a time of record: "08.30 WITA". */
export const formatTime = (iso: string, timeZone: TimeZone) =>
    inZone(timeZone, { hour: "2-digit", minute: "2-digit" }).format(new Date(iso));

/** "31 Jan 2027, 08.30 WITA" */
export function formatDateTime(iso: string, timeZone: TimeZone) {
    const date = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone });
    return `${date.format(new Date(iso))}, ${formatTime(iso, timeZone)}`;
}

/** Whole minutes: "1 jam 20 menit". */
export function formatDuration(minutes: number) {
    const hours = Math.floor(minutes / 60);
    const rest = minutes % 60;
    return [hours > 0 && `${number.format(hours)} jam`, (rest > 0 || hours === 0) && `${rest} menit`]
        .filter(Boolean)
        .join(" ");
}
