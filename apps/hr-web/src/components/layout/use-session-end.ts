/** The one watch for the end of the session in the signed-in layout (BR25, BR37, AC33). */
import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import type { SessionEnd } from "@hris/web-core/session-end";
import { watchSessionEnd } from "@hris/web-core/session-watch";
import { useEffect, useState } from "react";
import { type CurrentSession, currentSessionFn } from "#/features/session/current-session.functions";
import type { PageSession } from "./page-session";

const gone = () =>
    new AppError({
        status: 401,
        code: "unauthenticated",
        message: ERROR_TEXT.unauthenticated,
        details: [],
        requestId: "",
    });

/** The read of the watcher: its timer and its signs call it, not the effect itself (FT05). */
async function readAgain(background: boolean) {
    const answer = await currentSessionFn({ data: { background } });
    if (!answer) throw gone();
    return answer;
}

/** `session` is `null` when a read found no session any more. */
export function useSessionEnd(session: CurrentSession | null, pageSession: PageSession) {
    const [state, setState] = useState<SessionEnd>({ state: "ok", minutes: 0 });
    useEffect(() => {
        if (!session) return pageSession.end("ended");
        return watchSessionEnd({
            session,
            onState: (next) => {
                setState(next);
                if (next.state === "over") pageSession.end("ended");
            },
            refresh: readAgain,
        });
    }, [session, pageSession]);
    return state;
}
