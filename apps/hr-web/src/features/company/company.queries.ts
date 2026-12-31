import type { ActiveContext } from "@hris/web-core/active-context";
import { queryOptions } from "@tanstack/react-query";
import { getCompanyFn, getOwnCompanyFn, listCompaniesFn } from "./company.functions";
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
