import { Button } from "@hris/ui/button";
import { useHydrated } from "@tanstack/react-router";
import { Smartphone, X } from "lucide-react";
import { useState, useSyncExternalStore } from "react";
import { installPrompt } from "#/lib/install-prompt";
import { PWA_TEXT } from "#/lib/pwa.labels";

/** A flag of this device without personal data, so a sign-out keeps it (FS14). */
const DISMISSED = "hris-employee-install-dismissed";

function readDevice() {
    const { userAgent, platform, maxTouchPoints } = navigator;
    let dismissed = false;
    try {
        dismissed = window.localStorage.getItem(DISMISSED) !== null;
    } catch {
        // A browser can refuse its storage. Then the invitation shows again.
    }
    return {
        // An iPad names itself a Mac; only its touch screen tells them apart.
        // An Android phone in an emulation can name itself a Mac with a touch screen too.
        ios:
            !userAgent.includes("Android") &&
            (/iPhone|iPad|iPod/.test(userAgent) || (platform === "MacIntel" && maxTouchPoints > 1)),
        standalone:
            window.matchMedia("(display-mode: standalone)").matches ||
            (navigator as { standalone?: boolean }).standalone === true, // reason: an iOS property without a type
        dismissed,
    };
}

/** For the start page after a sign-in (DS-EMP07, AC54). It renders nothing when an install is not on offer. */
export function InstallInvitation() {
    const offer = useSyncExternalStore(installPrompt.subscribe, installPrompt.get, () => undefined);
    // The device is read after the hydration only: the server knows nothing of it.
    const hydrated = useHydrated();
    const [closed, setClosed] = useState(false);
    const device = hydrated ? readDevice() : undefined;

    if (closed || !device || device.standalone || device.dismissed || (!device.ios && !offer)) return null;

    const dismiss = () => {
        try {
            window.localStorage.setItem(DISMISSED, "1");
        } catch {
            // Closed for this visit at least.
        }
        setClosed(true);
    };
    return (
        <div className="flex flex-col gap-4 rounded-md bg-muted p-[min(1rem,5vw)]">
            <div className="flex flex-col gap-2">
                <p className="flex gap-2">
                    <Smartphone aria-hidden className="mt-0.5 size-5 shrink-0 text-primary" />
                    <span>{PWA_TEXT.install}</span>
                </p>
                {device.ios && <p className="pl-7">{PWA_TEXT.iosSteps}</p>}
            </div>
            <div className="flex flex-wrap justify-end gap-2">
                <Button
                    variant="ghost"
                    size="lg"
                    // Alone at the end (iOS), its room would read as padding of the box: the text lines up with the text above.
                    className={
                        device.ios
                            ? "-mr-[min(1rem,5vw)] -mb-[calc((var(--control-touch)-1.5rem)/2)] px-[min(1rem,5vw)]"
                            : undefined
                    }
                    onClick={dismiss}
                >
                    <X aria-hidden />
                    Nanti
                </Button>
                {!device.ios && (
                    <Button size="lg" onClick={installPrompt.open}>
                        <Smartphone aria-hidden />
                        Pasang
                    </Button>
                )}
            </div>
        </div>
    );
}
