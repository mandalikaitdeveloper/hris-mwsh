import type { ActiveContext } from "@hris/web-core/active-context";
import { queryOptions } from "@tanstack/react-query";
import { getDivisionFn, listDivisionsFn } from "./division.functions";
import type { DivisionSearch } from "./division.schema";

/** Every key starts with the feature and the active context, then holds each value that `queryFn` reads (FA06). */
export const divisionQueries = {
    all: (context: ActiveContext) => ["division", context] as const,
    list: (context: ActiveContext, search: DivisionSearch) =>
        queryOptions({
            queryKey: [...divisionQueries.all(context), "list", search],
            queryFn: ({ signal }) => listDivisionsFn({ data: { context, search }, signal }),
        }),
    detail: (context: ActiveContext, id: string) =>
        queryOptions({
            queryKey: [...divisionQueries.all(context), "detail", id],
            queryFn: ({ signal }) => getDivisionFn({ data: { context, id }, signal }),
        }),
};
