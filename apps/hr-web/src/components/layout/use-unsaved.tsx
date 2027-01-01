import { DiscardDialog } from "@hris/ui/discard-dialog";
import { useBlocker } from "@tanstack/react-router";
import { use, useRef, useState } from "react";
import { LeftContext } from "./session-context";

/**
 * Asks "Buang perubahan?" before a changed form is lost (DS-O05): by a button of the page (`askFirst`), a navigation, a
 * switch of the context (DS-HR04), or a reload. The end of the session and a sign-out ask nothing: they win over a draft
 * (FS14). Render `dialog` in the page.
 */
export function useUnsaved(dirty: boolean) {
    const [waiting, setWaiting] = useState<{ run: () => void }>();
    const leaving = useRef(false);
    const hasLeft = use(LeftContext);
    const blocker = useBlocker({
        shouldBlockFn: () => dirty && !leaving.current,
        enableBeforeUnload: () => dirty && !leaving.current && !hasLeft(),
        withResolver: true,
    });
    const blocked = blocker.status === "blocked";
    const dialog = (
        <DiscardDialog
            open={blocked || waiting !== undefined}
            onCancel={() => {
                setWaiting(undefined);
                if (blocked) blocker.reset();
            }}
            onDiscard={() => {
                setWaiting(undefined);
                if (blocked) blocker.proceed();
                else waiting?.run();
            }}
        />
    );
    return {
        dialog,
        askFirst: (run: () => void) => (dirty ? setWaiting({ run }) : run()),
        /** After a save that closes the form: the values are stored, so the next navigation asks nothing. */
        done: () => {
            leaving.current = true;
        },
    };
}
