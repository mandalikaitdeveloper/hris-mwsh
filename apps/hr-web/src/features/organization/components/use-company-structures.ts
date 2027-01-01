import { useQueries } from "@tanstack/react-query";
import { useState } from "react";
import { createLimit } from "../limit";
import { structureCalls } from "../organization.mode";
import { organizationQueries } from "../organization.queries";

/** The chart of the Group reads each Company by itself, at most this many at once (L13). */
const AT_ONCE = 4;

export function useCompanyStructures(ids: string[], wanted: (id: string) => boolean) {
    const [limit] = useState(() => createLimit(AT_ONCE));
    return useQueries({
        queries: ids.map((companyId) => {
            const place = { mode: "group", companyId } as const;
            return {
                ...organizationQueries.structure(place),
                queryFn: ({ signal }: { signal: AbortSignal }) =>
                    limit(async () => {
                        signal.throwIfAborted(); // the person left while it waited
                        return structureCalls(place).read({ signal });
                    }),
                enabled: wanted(companyId),
            };
        }),
    });
}
