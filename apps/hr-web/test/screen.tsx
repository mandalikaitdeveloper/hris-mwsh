import { Toaster } from "@hris/ui/toaster";
import { AppError } from "@hris/web-core/app-error";
import { createQueryClient } from "@hris/web-core/query-client";
import type { QueryKey } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { toast } from "sonner";
import { vi } from "vitest";
import { SessionContext } from "#/components/layout/session-context";
import { contextRightsQueries } from "#/features/session/context-rights.queries";
import { RefreshContext } from "#/features/session/use-refresh";
import { company } from "@hris/web-core/active-context";
import { renderAt, session } from "./frame";
import { COMPANY } from "./mock-api";

/** A refused answer of a server function. */
export const failure = (shape: Partial<AppError>) =>
    new AppError({ status: 409, code: "conflict", message: "Pesan", details: [], requestId: "", ...shape });

/** A page of a feature inside the signed-in frame, with `keys` as the rights of its context. */
export async function renderScreen(path: string, ui: () => ReactNode, keys: string[]) {
    toast.dismiss(); // one store per test file
    const inGroup = path.startsWith("/group");
    const queryClient = createQueryClient(() => {});
    const rights = { permissions: inGroup ? [] : keys, references: [] };
    queryClient.setQueryData(contextRightsQueries.of(company(COMPANY)).queryKey, rights);
    const refresh = vi.fn<(...keys: QueryKey[]) => void>();
    const view = await renderAt(
        path,
        () => (
            <SessionContext value={session({ group_keys: inGroup ? keys : [] })}>
                <RefreshContext value={refresh}>
                    {ui()}
                    <Toaster />
                </RefreshContext>
            </SessionContext>
        ),
        queryClient,
    );
    return { ...view, refresh };
}
