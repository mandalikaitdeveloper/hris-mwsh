import type { ActiveContext } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { queryOptions } from "@tanstack/react-query";
import { importCalls } from "./import.mode";
import type { Import } from "./import.server";

const POLL_MS = 2000;
/** Asking again gives the same answer: the session ended, the right is gone, or the import is gone. */
const ENDS = [401, 403, 404];

export const isRunning = (data: Import | undefined) =>
    data?.companies.some(({ status }) => status === "pending" || status === "running") ?? false;

const importKey = (context: ActiveContext) => ["location", context, "import"] as const;

export const importQueries = {
    columns: (context: ActiveContext) =>
        queryOptions({
            queryKey: [...importKey(context), "columns"],
            queryFn: ({ signal }) => importCalls(context).columns({ signal }),
            staleTime: 5 * 60_000,
        }),
    /** The step of the wizard comes from this answer. It is read every 2 seconds only while a run goes on. */
    status: (context: ActiveContext, id: string) =>
        queryOptions({
            queryKey: [...importKey(context), id],
            queryFn: ({ signal }) => importCalls(context).read(id, { signal }),
            refetchInterval: ({ state: { data, error } }) =>
                isRunning(data) && !(error instanceof AppError && ENDS.includes(error.status)) ? POLL_MS : false,
        }),
};
