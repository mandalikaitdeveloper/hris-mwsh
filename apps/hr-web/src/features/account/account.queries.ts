import { type ActiveContext, group } from "@hris/web-core/active-context";
import { queryOptions } from "@tanstack/react-query";
import { groupRoleOptionsFn } from "./account.functions";
import { peopleCalls } from "./account.mode";
import type { PeopleQuery } from "./account.schema";

/** Both modes show the same people, so a change in one reaches the other in the next tab too (FD10). It names nobody. */
export const EVERY_PERSON = ["account"] as const;

const all = (context: ActiveContext) => [...EVERY_PERSON, context] as const;

/** Every key starts with the feature and the active context (FA06). The search text stays in the memory of the page. */
export const accountQueries = {
    list: (context: ActiveContext, search: PeopleQuery) =>
        queryOptions({
            queryKey: [...all(context), "list", search],
            queryFn: ({ signal }) => peopleCalls(context).search(search, signal),
        }),
    detail: (context: ActiveContext, id: string) =>
        queryOptions({
            queryKey: [...all(context), "detail", id],
            queryFn: ({ signal }) => peopleCalls(context).read(id, { signal }),
        }),
    /** The same person for an open form. Nobody asked for this read, so it must not extend the session (S31). */
    watch: (context: ActiveContext, id: string) =>
        queryOptions({
            queryKey: [...all(context), "watch", id],
            queryFn: ({ signal }) => peopleCalls(context).read(id, { signal, background: true }),
            refetchInterval: 60_000,
        }),
    /** At most 20 Jabatan of a Company that the person may give. */
    roleOptions: (context: ActiveContext, companyId: string, q: string) =>
        queryOptions({
            queryKey: [...all(context), "options", "company_role", companyId, { q }],
            queryFn: ({ signal }) => peopleCalls(context).roleOptions(companyId, { q: q || undefined, signal }),
        }),
    groupRoleOptions: (q: string) =>
        queryOptions({
            queryKey: [...all(group), "options", "group_role", { q }],
            queryFn: ({ signal }) =>
                groupRoleOptionsFn({ data: { context: { kind: "group" }, q: q || undefined }, signal }),
        }),
};
