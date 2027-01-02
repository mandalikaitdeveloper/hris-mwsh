/** What the wizard derives from one answer of the API. The choice changes it at once, without a call (BR26). */
import type { Import, ImportCompany, WrongRow } from "./import.server";
import type { Existing } from "./import.schema";

const sum = (companies: ImportCompany[], of: (company: ImportCompany) => number) =>
    companies.reduce((total, company) => total + of(company), 0);

/** The counts and the lock of the button (BR25, BR26). */
export function checkOf({ companies, wrong, wrong_on_update }: Import, existing: Existing) {
    const added = sum(companies, (company) => company.new);
    const matches = sum(companies, (company) => company.existing);
    const onUpdate = existing === "update" ? wrong_on_update : 0;
    return {
        new: added,
        existing: matches,
        changes: added + (existing === "update" ? matches : 0),
        wrong: wrong + onUpdate,
        locked: wrong + onUpdate > 0,
        /** No row is wrong by itself, so the other choice opens the button. */
        updateOnly: wrong === 0 && onUpdate > 0,
    };
}

export const reasonsOf = (rows: WrongRow[], existing: Existing) =>
    rows.filter(({ update_only }) => existing === "update" || !update_only);

/** The step comes from the status, so a reload goes on at the same place. */
export const stepOf = ({ companies }: Import): "check" | "result" =>
    companies.every(({ status }) => status === "previewed") ? "check" : "result";

/** The number of rows that the API sends at most (api.md → Import). */
const SENT = 100;

/** The rows of these Companies. In the Company mode a row names no Company. */
export function rowsOfRun({ rejected_rows }: Import, companies: ImportCompany[]) {
    const codes = new Set(companies.map(({ code }) => code));
    return rejected_rows.filter(({ company_code }) => company_code === null || codes.has(company_code));
}

/**
 * The wrong rows of the Company of a run that failed. The rows of the answer tell it, unless the answer can be cut:
 * then the count of the Company tells what did not arrive.
 */
export function wrongRowsOfRun(data: Import, company: ImportCompany) {
    const lines = new Set(rowsOfRun(data, [company]).map(({ line }) => line)).size;
    if (lines > 0 && data.rejected_rows.length < SENT) return lines;
    return Math.max(lines, company.wrong + company.wrong_on_update);
}
