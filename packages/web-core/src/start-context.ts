import { type ActiveContext, company, group } from "./active-context";

type Input = {
    companies: readonly { id: string; name: string }[];
    group_keys: readonly string[];
    /** The value of the cookie of the last choice: a Company id, or `group`. A claim: it counts only when it fits. */
    last?: string;
};

/** What opens after an HR sign-in (BR34). `null` means that the Account has no access. */
export function startContext({ companies, group_keys, last }: Input): ActiveContext | null {
    if (last === "group" && group_keys.length > 0) return group;
    const first = [...companies].sort((a, b) => a.name.localeCompare(b.name, "id"))[0];
    const chosen = companies.find(({ id }) => id === last) ?? first;
    if (chosen) return company(chosen.id);
    return group_keys.length > 0 ? group : null;
}
