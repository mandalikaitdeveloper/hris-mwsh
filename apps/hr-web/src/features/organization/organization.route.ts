import { AppError } from "@hris/web-core/app-error";
import type { FetchQueryOptions, QueryClient, QueryKey } from "@tanstack/react-query";
import { notFound } from "@tanstack/react-router";
import { z } from "zod";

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
