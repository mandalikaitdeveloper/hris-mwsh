import { Alert } from "@hris/ui/alert";
import { AppError } from "@hris/web-core/app-error";
import { useQueryClient } from "@tanstack/react-query";
import { WifiOff } from "lucide-react";
import { useEffect, useState } from "react";
import { PWA_TEXT } from "#/lib/pwa.labels";

/** What the cache of TanStack Query says about one request: it got no answer, it got one, or it says nothing. */
function reached(event: { type: string; action?: { type: string; manual?: boolean; error?: unknown } }) {
    const { action } = event;
    if (event.type !== "updated" || !action) return undefined;
    if (action.type === "success") return action.manual ? undefined : true; // `setQueryData` asks no server
    if (action.type !== "error") return undefined;
    return !(action.error instanceof AppError && action.error.code === "no_connection");
}

/**
 * Stays while the server cannot be reached (DS-EMP05). `navigator.onLine` alone only says that a network exists, so a
 * failed request counts too, until one gets an answer.
 */
export function NetworkStrip() {
    const queryClient = useQueryClient();
    const [offline, setOffline] = useState(false);
    useEffect(() => {
        const lost = () => setOffline(true);
        const back = () => setOffline(false);
        window.addEventListener("offline", lost);
        window.addEventListener("online", back);
        if (!navigator.onLine) lost();
        const read = (event: Parameters<typeof reached>[0]) => {
            const answered = reached(event);
            if (answered !== undefined) setOffline(!answered);
        };
        const stopQueries = queryClient.getQueryCache().subscribe(read);
        const stopMutations = queryClient.getMutationCache().subscribe(read);
        return () => {
            window.removeEventListener("offline", lost);
            window.removeEventListener("online", back);
            stopQueries();
            stopMutations();
        };
    }, [queryClient]);
    if (!offline) return null;
    return <Alert icon={WifiOff}>{PWA_TEXT.offline}</Alert>;
}
