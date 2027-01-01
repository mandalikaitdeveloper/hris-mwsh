// The offer of the browser to install the app. Chromium sends it once, often before the start page exists, so it is
// kept from the first line of the browser code. It holds no person and no data, and the server never sets it (FA07).
type InstallEvent = Event & { prompt: () => Promise<unknown> };

const held: { event?: InstallEvent } = {};
const listeners = new Set<() => void>();
const keep = (event?: InstallEvent) => {
    held.event = event;
    for (const listener of listeners) listener();
};

if (typeof window !== "undefined") {
    window.addEventListener("beforeinstallprompt", (event) => {
        event.preventDefault(); // the app shows its own invitation (DS-EMP07)
        keep(event as InstallEvent); // reason: the DOM types of TypeScript do not know this event
    });
    window.addEventListener("appinstalled", () => keep());
}

export const installPrompt = {
    subscribe: (listener: () => void) => {
        listeners.add(listener);
        return () => listeners.delete(listener);
    },
    get: () => held.event,
    /** Call it in a click only. The event works once. */
    open: () => {
        const { event } = held;
        keep();
        void event?.prompt();
    },
};
