/** The first letters of the first two words, for a person without a picture. */
export const initials = (name: string) =>
    name
        .split(/\s+/)
        .slice(0, 2)
        .map((word) => word.charAt(0).toUpperCase())
        .join("");

const LEGAL_FORM = /^(?:PT|CV|UD|PD|Fa|Firma|Koperasi|Yayasan|Perum|Persero)(?:\.\s*|\s+)/i;
const LISTED = /\s+Tbk\.?$/i;

/**
 * The initials of a Company without a logo (BR8). They leave out the legal form, because nearly each name starts with one.
 * A name of the legal form alone keeps its letters. One word gives its first two letters.
 */
export function companyInitials(name: string) {
    const full = name.trim();
    const own = full.replace(LISTED, "").replace(LEGAL_FORM, "") || full;
    return /\s/.test(own) ? initials(own) : own.slice(0, 2).toUpperCase();
}
