import { DiscardDialog } from "@hris/ui/discard-dialog";
import { useBlocker } from "@tanstack/react-router";
import { useRef, useState } from "react";

/**
 * Asks "Buang perubahan?" before a changed form is lost (DS-O05): by a button of the page (`askFirst`), a navigation, a
 * switch of the context (DS-HR04), or a reload. Render `dialog` in the page.
 */
export function useUnsaved(dirty: boolean) {
    const [waiting, setWaiting] = useState<{ run: () => void }>();
    const leaving = useRef(false);
    const blocker = useBlocker({
        shouldBlockFn: () => dirty && !leaving.current,
        enableBeforeUnload: () => dirty && !leaving.current,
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
