import { createContext, use } from "react";
import type { CurrentSession } from "#/features/session/current-session.functions";

export const SessionContext = createContext<CurrentSession | null>(null);

export function useSession() {
    const session = use(SessionContext);
    if (!session) throw new Error("useSession needs the signed-in layout");
    return session;
}
