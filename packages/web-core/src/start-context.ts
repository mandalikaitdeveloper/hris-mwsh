import { type ActiveContext, company, group } from "./active-context";

type Input = {
    companies: readonly { id: string; name: string }[];
    group_keys: readonly string[];
    /** The value of the cookie of the last choice: a Company id, or `group`. A claim: it counts only when it fits. */
    last?: string;
};

/** What opens after an HR sign-in (BR34). `null` means that the Account has no access. */
export function startContext({ companies, group_keys, last }: Input): ActiveContext | null {
    const lastCompany = companies.find(({ id }) => id === last);
    if (lastCompany) return company(lastCompany.id);
    // The last choice `group`, no choice, and a lost Company all end here.
    if (group_keys.length > 0) return group;
    const first = [...companies].sort((a, b) => a.name.localeCompare(b.name, "id"))[0];
    return first ? company(first.id) : null;
}
