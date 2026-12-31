/** What one browser tab does when its session starts and ends (BR25, BR36). Made once, beside the query client. */
import { createEndSession, type EndReason } from "@hris/web-core/end-session";
import { createTabSync } from "@hris/web-core/tab-sync";
import type { QueryClient, QueryKey } from "@tanstack/react-query";
import { TAB_APP } from "#/lib/tab-channel";

const SIGN_IN = "/login";

export function createPageSession(queryClient: QueryClient) {
    let sync: ReturnType<typeof createTabSync> | undefined;
    let signingOut = false;
    // A closed channel throws on a message, so nobody keeps it.
    const ended = () => {
        sync?.ended();
        sync = undefined;
    };
    const end = createEndSession({ queryClient, tabs: { ended }, signInPath: SIGN_IN });
    const invalidate = (keys: readonly QueryKey[]) => {
        for (const queryKey of keys) void queryClient.invalidateQueries({ queryKey });
    };

    return {
        /** The signed-in layout opens the tab channel of its Account (FD10). Returns the cleanup. */
        open(accountId: string) {
            const channel = createTabSync(TAB_APP, accountId, invalidate);
            sync = channel;
            return () => {
                channel.close();
                if (sync === channel) sync = undefined;
            };
        },
        /** After a mutation: this tab reads these keys again, and so do the other tabs of the person (FD05, FD10). */
        refresh(...keys: QueryKey[]) {
            invalidate(keys);
            sync?.changed(...keys);
        },
        end(reason: EndReason) {
            if (!signingOut) end(reason);
        },
        /** Call it when the sign-out starts: a read that then answers 401 is no end of its own. */
        leaving() {
            signingOut = true;
        },
        /** The sign-out is done, or failed with the cookie already gone. A full load keeps nothing (FS14). */
        leave() {
            queryClient.clear();
            ended();
            window.addEventListener("pageshow", (event) => {
                if ((event as PageTransitionEvent).persisted) window.location.reload(); // reason: a `pageshow` event
            });
            window.location.assign(SIGN_IN);
        },
    };
}

export type PageSession = ReturnType<typeof createPageSession>;
