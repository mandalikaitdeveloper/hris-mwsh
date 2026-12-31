import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { UI_TEXT } from "@hris/web-core/messages";
import { NEW_BUILD_EVENT } from "@hris/web-core/server-fn-fetch";
import { RotateCcw } from "lucide-react";
import { useEffect, useState } from "react";
import { watchAppUpdate } from "#/lib/app-update";

/**
 * A newer release shows here: a service worker that waits, or a server that answered from a newer build. The app never
 * reloads by itself: a form can be open (FA14, FA15, DS-EMP06).
 */
export function UpdateStrip() {
    const [serverNewer, setServerNewer] = useState(false);
    const [waiting, setWaiting] = useState<{ activate: () => void }>();
    useEffect(() => {
        const show = () => setServerNewer(true);
        window.addEventListener(NEW_BUILD_EVENT, show);
        const stop = watchAppUpdate((activate) => setWaiting({ activate }));
        return () => {
            window.removeEventListener(NEW_BUILD_EVENT, show);
            stop();
        };
    }, []);
    if (!serverNewer && !waiting) return null;
    return (
        <Alert tone="info" icon={RotateCcw}>
            {UI_TEXT.newVersion}
            <Button
                variant="outline"
                size="lg"
                onClick={() => (waiting ? waiting.activate() : window.location.reload())}
            >
                <RotateCcw aria-hidden />
                Muat Ulang
            </Button>
        </Alert>
    );
}
