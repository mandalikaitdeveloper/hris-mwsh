import { noop, type QueryClient } from "@tanstack/react-query";
import { createIsomorphicFn } from "@tanstack/react-start";
import type { Place } from "./location.mode";
import { locationQueries } from "./location.queries";
import { type LocationSearch, toFilters } from "./location.schema";

const waitOnServer = createIsomorphicFn()
    .server((answer: Promise<unknown>): Promise<unknown> | undefined => answer)
    .client(() => undefined);

/**
 * The first page of the list, for a loader. It is `startQuery` of `web-core` for an infinite query: the server waits, so
 * the HTML holds the rows, and the browser does not wait. The component reads the error from its query.
 */
export const startLocations = (client: QueryClient, place: Place, search: LocationSearch) =>
    waitOnServer(client.infiniteQuery(locationQueries.list(place, toFilters(search))).catch(noop));
