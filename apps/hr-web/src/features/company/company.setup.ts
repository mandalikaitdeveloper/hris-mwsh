import type { NavEntry, Operations } from "#/components/layout/navigation";
import { SETUP_TEXT } from "./company.labels";
import type { GroupSetup } from "./company.server";

type Step = {
    title: string;
    done: boolean;
    state: string;
    /** The entry of the menu that the step opens. The name of the Group opens its sheet. */
    screen?: NavEntry["screen"];
    /** The right that the step needs, when its screen also opens without it. */
    needs?: Operations;
    /** The first Company that is left. */
    company?: string;
};

/** Without an active Company nothing is left, and still nothing is done. */
function perCompany(companies: number, left: GroupSetup["without_people"]): Pick<Step, "done" | "state"> {
    if (companies === 0) return { done: false, state: SETUP_TEXT.open };
    const [first, ...others] = left;
    if (!first) return { done: true, state: SETUP_TEXT.done };
    return {
        done: false,
        state: others.length === 0 ? SETUP_TEXT.left(first.name) : SETUP_TEXT.leftCount(left.length),
    };
}

/** The four steps of `docs/modules/company/ui.md` → Group start. The API decides what is left; this only words it. */
export function stepsOf({ group_name, active_companies, without_structure, without_people }: GroupSetup): Step[] {
    const named = !!group_name;
    const some = active_companies > 0;
    return [
        { title: "Nama Grup", done: named, state: named ? SETUP_TEXT.done : SETUP_TEXT.open },
        {
            title: "Perusahaan",
            done: some,
            state: some ? SETUP_TEXT.active(active_companies) : SETUP_TEXT.open,
            screen: "companies",
        },
        {
            title: "Struktur Organisasi",
            ...perCompany(active_companies, without_structure),
            screen: "organization",
            needs: "GET /hr/group/companies/{company_id}/organization",
            company: without_structure[0]?.id,
        },
        { title: "Pengguna", ...perCompany(active_companies, without_people), screen: "accounts" },
    ];
}
