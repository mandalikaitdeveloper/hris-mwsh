import { createTabSync } from "@hris/web-core/tab-sync";
import { useQueryClient } from "@tanstack/react-query";
import { TAB_APP } from "#/lib/tab-channel";

/** A new session: nothing of an older person stays, and the other tabs of this app load again (FD10, AB16). */
export function useSignedIn() {
    const queryClient = useQueryClient();
    return (sessionStarted = true) => {
        queryClient.clear();
        // No account id is known here. An empty one differs from every tab, so each one loads again.
        if (sessionStarted) createTabSync(TAB_APP, "", () => {}).ended();
    };
}
