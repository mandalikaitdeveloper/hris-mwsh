import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { useEffect, useState } from "react";
import { watchAppUpdate } from "#/lib/app-update";

/** The app never reloads by itself: a form can be open (DS-EMP06). */
export function UpdateStrip() {
    const [update, setUpdate] = useState<{ activate: () => void }>();
    useEffect(() => watchAppUpdate((activate) => setUpdate({ activate })), []);
    if (!update) return null;
    return (
        <Alert tone="info">
            Versi baru tersedia.
            <Button variant="outline" onClick={update.activate}>
                Muat Ulang
            </Button>
        </Alert>
    );
}
