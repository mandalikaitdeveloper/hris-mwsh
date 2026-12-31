import { RotateCcw } from "lucide-react";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { UI_TEXT } from "@hris/web-core/messages";
import { NEW_BUILD_EVENT } from "@hris/web-core/server-fn-fetch";
import { useEffect, useState } from "react";

/** The server runs a newer release than this tab. The app never reloads by itself: a form can be open (FA15). */
export function UpdateStrip() {
    const [visible, setVisible] = useState(false);
    useEffect(() => {
        const show = () => setVisible(true);
        window.addEventListener(NEW_BUILD_EVENT, show);
        return () => window.removeEventListener(NEW_BUILD_EVENT, show);
    }, []);
    if (!visible) return null;
    return (
        <Alert tone="info">
            {UI_TEXT.newVersion}
            <Button variant="outline" onClick={() => window.location.reload()}>
                <RotateCcw aria-hidden />
                Muat Ulang
            </Button>
        </Alert>
    );
}
