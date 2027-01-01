import type { ActiveContext } from "@hris/web-core/active-context";
import { queryOptions } from "@tanstack/react-query";
import { contextRightsFn } from "./context-rights.functions";

/** No refetch on focus or reconnect, as the session read: it would move the idle end with nobody at the desk (S31). */
export const contextRightsQueries = {
    of: (context: ActiveContext) =>
        queryOptions({
            queryKey: ["context-rights", context],
            queryFn: ({ signal }) => contextRightsFn({ data: { context }, signal }),
            refetchOnWindowFocus: false,
            refetchOnReconnect: false,
        }),
};
