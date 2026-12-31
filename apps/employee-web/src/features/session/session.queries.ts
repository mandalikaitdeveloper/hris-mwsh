import { queryOptions } from "@tanstack/react-query";
import { currentSessionFn } from "./session.functions";

export const sessionQueries = {
    // The watch of the session end reads again with the background mark. A refetch of the query itself would move the
    // idle end without a person asking for it (S31).
    current: () =>
        queryOptions({
            queryKey: ["session"],
            queryFn: ({ signal }) => currentSessionFn({ data: { background: false }, signal }),
            refetchOnWindowFocus: false,
            refetchOnReconnect: false,
        }),
};
