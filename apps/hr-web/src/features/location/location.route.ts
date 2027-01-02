import { AppError } from "@hris/web-core/app-error";
import { noop, type QueryClient } from "@tanstack/react-query";
import { notFound } from "@tanstack/react-router";
import { createIsomorphicFn } from "@tanstack/react-start";
import { z } from "zod";
import { loadRecord } from "#/features/organization/organization.route";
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

const checkId = (id: string) => {
    if (!z.uuid().safeParse(id).success) throw notFound();
};

/** The loader of the page of one Location. Another Company and an unknown id are the not-found page (FD03). */
export function loadLocation(client: QueryClient, place: Place, id: string) {
    checkId(place.companyId);
    return loadRecord(client, id, locationQueries.detail(place, id));
}

/**
 * The loader of the new page of the Group mode. Only the API knows whether the Company exists, so the page reads the
 * first page of its list. The list that the person goes back to is then ready too.
 */
export async function loadPreparedCompany(client: QueryClient, companyId: string) {
    checkId(companyId);
    const list = locationQueries.list({ mode: "group", companyId }, toFilters({}));
    await client.infiniteQuery(list).catch((cause: unknown) => {
        if (cause instanceof AppError && cause.status === 404) throw notFound();
        throw cause;
    });
}
