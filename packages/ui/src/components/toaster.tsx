import { Toaster as Sonner } from "sonner";

/** One per app. A toast says a success or "nothing changed", never an error (DS-M01). */
export function Toaster() {
    return (
        <Sonner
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
