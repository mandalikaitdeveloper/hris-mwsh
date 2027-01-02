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

/** The rows of the Company of a run that failed. In the Company mode the rows name no Company. */
export function wrongRowsOfRun({ rejected_rows }: Import, { code, wrong, wrong_on_update }: ImportCompany) {
    const lines = rejected_rows.filter(({ company_code }) => company_code === null || company_code === code);
    return new Set(lines.map(({ line }) => line)).size || wrong + wrong_on_update;
}
