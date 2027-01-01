import type { ActiveContext } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import type { QueryClient } from "@tanstack/react-query";
import { notFound } from "@tanstack/react-router";
import { z } from "zod";
import { companyQueries } from "./company.queries";

/** The loader of a page of one Company. The page waits for its record, and an unknown one is the not-found page (FD03). */
export async function loadCompany(queryClient: QueryClient, context: ActiveContext, id: string) {
    if (!z.uuid().safeParse(id).success) throw notFound();
    await queryClient.query(companyQueries.detail(context, id)).catch((cause: unknown) => {
        if (cause instanceof AppError && cause.status === 404) throw notFound();
        throw cause;
    });
}
