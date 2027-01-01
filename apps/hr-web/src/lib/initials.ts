/** The first letters of the first two words, for a person without a picture. */
export const initials = (name: string) =>
    name
        .split(/\s+/)
        .slice(0, 2)
        .map((word) => word.charAt(0).toUpperCase())
        .join("");

const LEGAL_FORM = /^(?:P\.?T|C\.?V|U\.?D|P\.?D|Fa|Firma|Koperasi|Yayasan|Perum|Persero)(?:\.\s*|\s+|(?=\())/i;
/** "(Persero)" and "Tbk" at the end, in any order. */
const LEGAL_END = /(?:(?:[\s,]+\(?|\()(?:Persero|Tbk)\.?\)?)+$/i;

/** The words of a name with their letters and digits only. A word of signs alone is left out. */
const plainWords = (name: string) =>
    name
        .split(/\s+/)
        .map((word) => word.replace(/[^\p{L}\p{M}\p{N}]/gu, ""))
        .filter(Boolean);

/**
 * The initials of a Company without a logo (BR8). They leave out the legal form, because nearly each name starts with one.
 * A name of the legal form alone keeps its letters. One word gives its first two letters.
 */
export function companyInitials(name: string) {
    const full = name.normalize("NFC").trim(); // NFC: an accent and its letter are one character
    const withoutEnd = full.replace(LEGAL_END, "");
    const words = [withoutEnd.replace(LEGAL_FORM, ""), withoutEnd, full]
        .map(plainWords)
        .find((candidate) => candidate.length > 0);
    if (!words) return Array.from(full).slice(0, 2).join("").trim(); // a name of signs only
    return words.length > 1 ? initials(words.join(" ")) : words.join("").slice(0, 2).toUpperCase();
}
