import { type ComponentProps, type ComponentType, useEffect, useState } from "react";
import type { Toaster as Sonner } from "sonner";

// No page needs the code of the toasts at its start (FA16). `sonner` keeps a toast that comes before its `Toaster`.
const load = () => import("sonner");

/** Each toast tells the `Toaster` of the page, so a load that failed once is not the last one. */
const TOAST_EVENT = "hris:toast";

/** Says a success or "nothing changed", never an error (DS-M01). */
export const toast = {
    success: (text: string) => {
        window.dispatchEvent(new Event(TOAST_EVENT));
        void load().then(
            (part) => part.toast.success(text),
            () => {}, // without the code there is no toast; the page itself shows the new data
        );
    },
};

/** One per app. */
export function Toaster() {
    const [View, setView] = useState<ComponentType<ComponentProps<typeof Sonner>>>();
    useEffect(() => {
        const mount = () =>
            void load().then(
                (part) => setView(() => part.Toaster),
                () => {},
            );
        mount();
        window.addEventListener(TOAST_EVENT, mount);
        return () => window.removeEventListener(TOAST_EVENT, mount);
    }, []);
    if (!View) return null;
    return (
        <View
            position="top-center"
            containerAriaLabel="Notifikasi"
            toastOptions={{
                unstyled: true,
                classNames: {
                    toast: "flex w-full items-center gap-2 rounded-md border border-border bg-popover p-3 text-body text-popover-foreground shadow-elevated",
                },
            }}
        />
    );
}
