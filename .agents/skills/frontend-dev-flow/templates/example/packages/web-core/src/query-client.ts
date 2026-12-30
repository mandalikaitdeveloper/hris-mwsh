import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { AppError } from "./app-error";

/** Call it only inside `getRouter()`: one client per server request, one per browser tab (FA07). */
export function createQueryClient(onSessionEnd: () => void) {
    const onError = (cause: unknown) => {
        if (typeof window !== "undefined" && cause instanceof AppError && cause.status === 401) onSessionEnd();
    };
    return new QueryClient({
        queryCache: new QueryCache({ onError }),
        mutationCache: new MutationCache({ onError }),
        defaultOptions: {
            queries: {
                staleTime: 30_000,
                // Our server answered: the same question gets the same answer. Repeat only a lost network (FD13).
                retry: (count, cause) =>
                    (!(cause instanceof AppError) || cause.code === "no_connection") && count < 2,
            },
        },
    });
}
