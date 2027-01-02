import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouterState } from "@tanstack/react-router";
import { type ReactNode, useEffect, useSyncExternalStore } from "react";
import { NoAccessCard } from "#/features/session/components/no-access-card";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { currentSessionQueries } from "#/features/session/current-session.queries";
import { signOutFn } from "#/features/session/sign-out.functions";
import { RefreshContext } from "#/features/session/use-refresh";
import type { PageSession } from "./page-session";
import { LeftContext, SessionContext } from "./session-context";
import { SessionWarning } from "./session-warning";
import { Shell } from "./shell";
import { useSessionEnd } from "./use-session-end";

type Actions = { onSignOut: () => void; signingOut: boolean };
type LifeProps = {
    /** The answer of the guard. It stays in place while the cache is empty on the way out. */
    initial: CurrentSession;
    pageSession: PageSession;
    children: (session: CurrentSession, actions: Actions) => ReactNode;
};
type Props = Omit<LifeProps, "children"> & {
    appName: string;
    environment: string;
    collapsed: boolean;
    onCollapsedChange: (collapsed: boolean) => void;
    children: ReactNode;
};

/** Everything that lives as long as a signed-in page: the tab channel, the watch of the end, and the sign-out. */
export function SessionLife({ initial, pageSession, children }: LifeProps) {
    const queryClient = useQueryClient();
    const { data = initial } = useQuery({ ...currentSessionQueries.current(), initialData: initial });
    const session = data ?? initial;
    const end = useSessionEnd(data, pageSession);
    const left = useSyncExternalStore(pageSession.onLeft, pageSession.hasLeft, () => false);

    useEffect(() => pageSession.open(initial.account_id), [pageSession, initial.account_id]);

    const signOut = useMutation({
        mutationFn: () => signOutFn(),
        onMutate: () => pageSession.leaving(),
        // Also after a failure: the cookie is gone.
        onSettled: () => pageSession.leave(),
    });
    // One read that a person asked for moves the idle end (AC52).
    const stay = () => void queryClient.query({ ...currentSessionQueries.current(), staleTime: 0 }).catch(() => {});
    const actions = { onSignOut: () => signOut.mutate(), signingOut: signOut.isPending };

    // The next page may take a while. On a shared computer nothing of the person stays until then (FS14).
    if (left) return null;
    return (
        <SessionContext value={session}>
            {children(session, actions)}
            <SessionWarning end={end} fixedEnd={session.expires_at} onStay={stay} onSignOut={actions.onSignOut} />
        </SessionContext>
    );
}

/** The signed-in layout with the shell. */
export function SignedIn({ initial, pageSession, children, ...shell }: Props) {
    const bare = useRouterState({ select: ({ location }) => location.pathname === "/no-access" });
    return (
        <SessionLife initial={initial} pageSession={pageSession}>
            {(session, actions) =>
                bare ? (
                    <NoAccessCard {...actions} />
                ) : (
                    <RefreshContext value={pageSession.refresh}>
                        <LeftContext value={pageSession.hasLeft}>
                            <Shell session={session} {...shell} {...actions}>
                                {children}
                            </Shell>
                        </LeftContext>
                    </RefreshContext>
                )
            }
        </SessionLife>
    );
}
