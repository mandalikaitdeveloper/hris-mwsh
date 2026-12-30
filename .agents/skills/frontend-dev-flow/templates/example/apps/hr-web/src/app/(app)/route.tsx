import { Button } from "@hris/ui/button";
import { createTabSync } from "@hris/web-core/tab-sync";
import { type QueryKey, useMutation, useQueryClient } from "@tanstack/react-query";
import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";
import { useCallback, useEffect, useRef } from "react";
import { signOutFn } from "#/features/session/session.functions";
import { sessionQueries } from "#/features/session/session.queries";
import { RefreshContext } from "#/features/session/use-refresh";

const APP = "hr-web";

/** UX only: each server function checks the session and the operation again (FS01). */
export const Route = createFileRoute("/(app)")({
    beforeLoad: async ({ context, location }) => {
        const session = await context.queryClient.query(sessionQueries.current());
        if (!session) throw redirect({ to: "/login", search: { redirect: location.href } });
        return { session };
    },
    component: SignedInLayout,
});

function SignedInLayout() {
    const { session } = Route.useRouteContext();
    const queryClient = useQueryClient();
    const tabs = useRef<ReturnType<typeof createTabSync>>(undefined);
    const accountId = session.account.id;

    const invalidate = useCallback(
        (keys: readonly QueryKey[]) => {
            for (const queryKey of keys) void queryClient.invalidateQueries({ queryKey });
        },
        [queryClient],
    );
    useEffect(() => {
        const sync = createTabSync(APP, accountId, invalidate);
        tabs.current = sync;
        return sync.close;
    }, [accountId, invalidate]);
    const refresh = useCallback(
        (...keys: QueryKey[]) => {
            invalidate(keys);
            tabs.current?.changed(...keys);
        },
        [invalidate],
    );

    const signOut = useMutation({
        mutationFn: () => signOutFn(),
        // Also after a failure: the cookie is gone. The full load drops every cache of this tab (FD05).
        onSettled: () => {
            tabs.current?.close();
            createTabSync(APP, "", () => {}).close(); // the other tabs load again
            window.location.assign("/login");
        },
    });
    return (
        <RefreshContext value={refresh}>
            <header className="flex h-14 items-center justify-between border-b border-border bg-card px-4 md:px-6">
                <span className="text-sm font-semibold">{session.account.name}</span>
                <Button variant="ghost" onClick={() => signOut.mutate()} disabled={signOut.isPending}>
                    Keluar
                </Button>
            </header>
            <main className="p-4 md:p-6">
                <Outlet />
            </main>
        </RefreshContext>
    );
}
