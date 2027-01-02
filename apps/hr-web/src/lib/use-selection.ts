import type { Selection } from "@hris/ui/data-table";
import { useState } from "react";

/**
 * The selected rows of a list, in the memory of the page. `scope` holds the search, the filters, and the sort: a change of
 * it ends the selection, also through Back. Another page keeps it.
 */
export function useSelection(...scope: (string | undefined)[]): Selection {
    const now = JSON.stringify(scope);
    const [state, setState] = useState<{ scope: string; ids: string[] }>({ scope: now, ids: [] });
    if (state.scope !== now) setState({ scope: now, ids: [] });
    return {
        ids: state.scope === now ? state.ids : [],
        onChange: (ids) => setState({ scope: now, ids }),
    };
}
