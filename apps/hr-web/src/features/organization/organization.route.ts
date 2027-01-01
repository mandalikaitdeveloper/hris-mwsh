import { AppError } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { startQuery } from "@hris/web-core/start-query";
import type { FetchQueryOptions, QueryClient, QueryKey } from "@tanstack/react-query";
import { notFound } from "@tanstack/react-router";
import { z } from "zod";
import { groupRights } from "#/components/layout/use-rights";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { organizationQueries } from "./organization.queries";

/** The Companies of the chart of the Group. A person with the Group roles only would get a 403 (L14). */
export function loadCompanies(queryClient: QueryClient, session: CurrentSession) {
    if (can(groupRights(session), "GET /hr/group/companies/{company_id}/organization"))
        return startQuery(queryClient, organizationQueries.companies(""));
}

/** The loader of a page of one record. The page waits for it, and an unknown one is the not-found page (FD03). */
export async function loadRecord<T, E, D, K extends QueryKey>(
    queryClient: QueryClient,
    id: string,
    options: FetchQueryOptions<T, E, D, K>,
) {
    if (!z.uuid().safeParse(id).success) throw notFound();
    await queryClient.query(options).catch((cause: unknown) => {
        if (cause instanceof AppError && cause.status === 404) throw notFound();
        throw cause;
    });
}
