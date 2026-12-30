import type { QueryKey } from "@tanstack/react-query";
import { createContext, use } from "react";

export const RefreshContext = createContext<((...keys: QueryKey[]) => void) | null>(null);

/** `refresh(key)` after a mutation: this tab, and the other tabs of the same person (FD05, FD10). */
export function useRefresh() {
    const refresh = use(RefreshContext);
    if (!refresh) throw new Error("useRefresh needs the signed-in layout");
    return refresh;
}
