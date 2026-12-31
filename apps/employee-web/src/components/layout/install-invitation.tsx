import { Button } from "@hris/ui/button";
import { IconTitle } from "@hris/ui/icon-title";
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
        <div className="text-body flex flex-col gap-4 rounded-md border border-border bg-card p-[min(1rem,5vw)]">
            <IconTitle icon={Smartphone}>
                <div className="flex flex-col gap-2">
                    <p>{PWA_TEXT.install}</p>
                    {device.ios && <p>{PWA_TEXT.iosSteps}</p>}
                </div>
            </IconTitle>
            <div className="flex flex-wrap justify-end gap-2">
                <Button variant="ghost" size="lg" onClick={dismiss}>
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
