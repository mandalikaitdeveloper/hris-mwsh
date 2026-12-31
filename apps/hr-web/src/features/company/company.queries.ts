import { type ActiveContext, group } from "@hris/web-core/active-context";
import { queryOptions } from "@tanstack/react-query";
import {
    getCompanyFn,
    getGroupProfileFn,
    getGroupSetupFn,
    getOwnCompanyFn,
    listCompaniesFn,
} from "./company.functions";
import type { CompanySearch } from "./company.schema";

type Read = { context: ActiveContext; id: string; background?: true; signal: AbortSignal };

/** The Group mode reads any Company. The Company mode reads its own, which the context names already. */
const read = ({ context, id, background, signal }: Read) =>
    context.kind === "group"
        ? getCompanyFn({ data: { context, id, background }, signal })
        : getOwnCompanyFn({ data: { context, background }, signal });

/** Every key starts with the feature and the active context, then holds each value that `queryFn` reads (FA06). */
export const companyQueries = {
    all: (context: ActiveContext) => ["company", context] as const,
    /** Several screens change these steps, so each visit of the start page asks again. */
    setup: () =>
        queryOptions({
            queryKey: [...companyQueries.all(group), "setup"],
            queryFn: ({ signal }) => getGroupSetupFn({ data: { context: { kind: "group" } }, signal }),
            staleTime: 0,
        }),
    groupProfile: () =>
        queryOptions({
            queryKey: [...companyQueries.all(group), "group-profile"],
            queryFn: ({ signal }) => getGroupProfileFn({ data: { context: { kind: "group" } }, signal }),
        }),
    /** The same name for an open form. Nobody asked for this read, so it must not extend the session (S31). */
    watchGroupProfile: () =>
        queryOptions({
            queryKey: [...companyQueries.all(group), "group-profile", "watch"],
            queryFn: ({ signal }) =>
                getGroupProfileFn({ data: { context: { kind: "group" }, background: true }, signal }),
            refetchInterval: 60_000,
        }),
    list: (context: ActiveContext, search: CompanySearch) =>
        queryOptions({
            queryKey: [...companyQueries.all(context), "list", search],
            queryFn: ({ signal }) => listCompaniesFn({ data: { context, search }, signal }),
        }),
    detail: (context: ActiveContext, id: string) =>
        queryOptions({
            queryKey: [...companyQueries.all(context), "detail", id],
            queryFn: ({ signal }) => read({ context, id, signal }),
        }),
    /** The same record for an open form. Nobody asked for this read, so it must not extend the session (S31). */
    watch: (context: ActiveContext, id: string) =>
        queryOptions({
            queryKey: [...companyQueries.all(context), "watch", id],
            queryFn: ({ signal }) => read({ context, id, background: true, signal }),
            refetchInterval: 60_000,
        }),
};
