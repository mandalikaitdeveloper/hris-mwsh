import { createContext, use } from "react";
import type { CurrentSession } from "#/features/session/current-session.functions";

export const SessionContext = createContext<CurrentSession | null>(null);

/** Whether the page is on its way to the sign-in page (`PageSession.hasLeft`). A draft then asks nothing (FS14). */
export const LeftContext = createContext<() => boolean>(() => false);

export function useSession() {
    const session = use(SessionContext);
    if (!session) throw new Error("useSession needs the signed-in layout");
    return session;
}
