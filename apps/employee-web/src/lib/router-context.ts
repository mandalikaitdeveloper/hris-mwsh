import { createEndSession, type EndReason } from "@hris/web-core/end-session";
import { createQueryClient } from "@hris/web-core/query-client";
import { createTabSync } from "@hris/web-core/tab-sync";
import type { QueryClient } from "@tanstack/react-query";
import { TAB_APP } from "./tab-channel";

export type RouterContext = {
    queryClient: QueryClient;
    /** The signed-in layout puts its tab channel here, so the end of a session closes that channel. */
    tabs: { current?: { ended: () => void } };
    /** The one path at the end of a session (BR25). Browser only. */
    endSession: (reason: EndReason) => void;
};

/** Call it only inside `getRouter()`: one query client per server request, one per browser tab (FA07). */
export function createRouterContext(): RouterContext {
    const tabs: RouterContext["tabs"] = {};
    const queryClient: QueryClient = createQueryClient(() => endSession("ended"));
    // A paused save would look like one that is on its way. Without a network it fails at once, with its text (DS-EMP05).
    const { mutations } = queryClient.getDefaultOptions();
    queryClient.setDefaultOptions({
        ...queryClient.getDefaultOptions(),
        mutations: { ...mutations, networkMode: "always" },
    });
    const endSession = createEndSession({
        queryClient,
        // Without a signed-in layout, a channel of no account tells the other tabs.
        tabs: { ended: () => (tabs.current ?? createTabSync(TAB_APP, "", () => {})).ended() },
        signInPath: "/login",
    });
    return { queryClient, tabs, endSession };
}
