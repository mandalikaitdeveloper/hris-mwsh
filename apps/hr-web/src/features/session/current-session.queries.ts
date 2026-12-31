import { queryOptions } from "@tanstack/react-query";
import { currentSessionFn } from "./current-session.functions";

/**
 * The session is one per Account, not per Company, so the key holds no active context. No refetch on focus or
 * reconnect: that read would move the idle end with nobody at the desk (S31). `watchSessionEnd` asks instead.
 */
export const currentSessionQueries = {
    current: () =>
        queryOptions({
            queryKey: ["current-session"],
            queryFn: ({ signal }) => currentSessionFn({ data: { background: false }, signal }),
            refetchOnWindowFocus: false,
            refetchOnReconnect: false,
        }),
};
