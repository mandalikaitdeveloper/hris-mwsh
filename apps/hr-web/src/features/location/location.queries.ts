import { company, group } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";
import { contextOf, locationCalls, type Place } from "./location.mode";
import type { LocationFilters } from "./location.schema";

const WATCH_MS = 60_000;
/** Asking again gives the same answer: the session ended, the right is gone, or the record is gone. */
const ENDS_WATCH = [401, 403, 404];
const placeKey = (place: Place) => ["location", contextOf(place), place.companyId] as const;

/** Both modes show the same Locations, so a change in one reaches the other in the next tab too (FD10). */
export const locationKeys = (companyId: string) => [
    ["location", group, companyId] as const,
    ["location", company(companyId), companyId] as const,
];

/** Every key starts with the feature and the active context (FA06). */
export const locationQueries = {
    list: (place: Place, filters: LocationFilters) =>
        infiniteQueryOptions({
            queryKey: [...placeKey(place), "list", filters],
            queryFn: ({ pageParam, signal }) =>
                locationCalls(place).list({ ...filters, cursor: pageParam }, { signal }),
            initialPageParam: undefined as string | undefined,
            getNextPageParam: (last) => last.next_cursor ?? undefined,
            staleTime: 30_000,
        }),
    detail: (place: Place, id: string) =>
        queryOptions({
            queryKey: [...placeKey(place), "detail", id],
            queryFn: ({ signal }) => locationCalls(place).read(id, { signal }),
        }),
    /** The same record for an open form. Nobody asked for this read, so it must not extend the session (S31). */
    watch: (place: Place, id: string) =>
        queryOptions({
            queryKey: [...placeKey(place), "detail", id, "watch"],
            queryFn: ({ signal }) => locationCalls(place).read(id, { signal, background: true }),
            refetchInterval: ({ state: { error } }) =>
                error instanceof AppError && ENDS_WATCH.includes(error.status) ? false : WATCH_MS,
        }),
    /** The search of the region box. It starts at 3 characters (ui.md). */
    regions: (place: Place, q: string) =>
        queryOptions({
            queryKey: [...placeKey(place), "regions", q.trim()],
            queryFn: ({ signal }) => locationCalls(place).regions(q.trim(), { signal }),
            enabled: q.trim().length >= 3,
        }),
};
