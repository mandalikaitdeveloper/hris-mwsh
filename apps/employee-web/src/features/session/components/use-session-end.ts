import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { watchSessionEnd } from "@hris/web-core/session-watch";
import { createTabSync } from "@hris/web-core/tab-sync";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import type { RouterContext } from "#/lib/router-context";
import { TAB_APP } from "#/lib/tab-channel";
import { currentSessionFn } from "../session.functions";
import type { CurrentSession } from "../session.server";

/** The read of the watcher. No session is the same end as a 401 of a read. */
async function readAgain(background: boolean): Promise<CurrentSession> {
    const next = await currentSessionFn({ data: { background } });
    if (next) return next;
    throw new AppError({
        status: 401,
        code: "unauthenticated",
        message: ERROR_TEXT.unauthenticated,
        details: [],
        requestId: "",
    });
}

/** The signed-in layout of the employee app: its tab channel and the one path at the end, without a warning (BR25). */
export function useSessionEnd(
    session: CurrentSession,
    // reason for the name: `tabs` is a ref that the router context carries, and the hook writes into it
    { tabs: tabsRef, endSession }: Pick<RouterContext, "tabs" | "endSession">,
) {
    const queryClient = useQueryClient();

    useEffect(() => {
        const sync = createTabSync(TAB_APP, session.account_id, (keys) => {
            for (const queryKey of keys) void queryClient.invalidateQueries({ queryKey });
        });
        tabsRef.current = sync;
        return () => {
            sync.close();
            tabsRef.current = undefined;
        };
    }, [session.account_id, tabsRef, queryClient]);

    useEffect(
        () =>
            watchSessionEnd({
                session,
                onState: ({ state }) => {
                    if (state === "over") endSession("ended");
                },
                refresh: readAgain,
            }),
        [session, endSession],
    );
}
