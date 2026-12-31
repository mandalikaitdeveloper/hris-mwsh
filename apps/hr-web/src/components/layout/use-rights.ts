import { type ActiveContext, group } from "@hris/web-core/active-context";
import type { Rights } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { contextRightsQueries } from "#/features/session/context-rights.queries";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { useSession } from "./session-context";

/** The session answer holds the rights of the Group mode already. */
export const groupRights = ({ group_keys, group_references }: CurrentSession): Rights => ({
    permissions: group_keys,
    references: group_references,
});

/** The rights in one context. `rights` is undefined until they are known, and for a Company that is not allowed. */
export function useRights(context: ActiveContext | undefined): { rights?: Rights; error: unknown } {
    const session = useSession();
    const inCompany =
        context?.kind === "company" && session.companies.some(({ id }) => id === context.companyId) ? context : null;
    const read = useQuery({ ...contextRightsQueries.of(inCompany ?? group), enabled: inCompany !== null });
    if (context?.kind === "group") return { rights: groupRights(session), error: null };
    return inCompany ? { rights: read.data, error: read.error } : { error: null };
}
