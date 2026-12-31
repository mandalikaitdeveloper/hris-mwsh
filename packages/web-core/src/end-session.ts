/** The one path at the end of a session, for both apps (BR25). Browser only. */
import type { QueryClient } from "@tanstack/react-query";

type Options = {
    queryClient: QueryClient;
    /** The tab channel of the app (`createTabSync`). */
    tabs: { ended: () => void };
    signInPath: string;
};

/** Why the sign-in page shows: the alerts of the copy table of `ui.md`. */
export type EndReason = "ended" | "restart" | "switch";

/** Make it once per page, beside the query client: it keeps whether the page already left. */
export function createEndSession({ queryClient, tabs, signInPath }: Options) {
    let left = false;
    return function end(reason: EndReason) {
        const { pathname, search } = window.location;
        // The sign-in pages show a dead session themselves. A redirect from them would loop (AC35).
        if (left || pathname === signInPath || pathname.startsWith(`${signInPath}/`)) return;
        left = true;
        queryClient.clear();
        tabs.ended();
        // The browser can bring this page back as it was. It then loads again and the server decides (AB17).
        window.addEventListener("pageshow", (event) => {
            if ((event as PageTransitionEvent).persisted) window.location.reload(); // reason: a `pageshow` event
        });
        // Only the own path: a fragment can hold a key. A full load leaves nothing of the person in memory (FS14).
        window.location.assign(`${signInPath}?${new URLSearchParams({ reason, redirect: pathname + search })}`);
    };
}
