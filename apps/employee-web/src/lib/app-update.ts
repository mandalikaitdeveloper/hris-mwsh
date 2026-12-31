import { NEW_BUILD_EVENT } from "@hris/web-core/server-fn-fetch";

/** Registers the service worker. `onReady` runs when a new version waits; its argument starts that version. */
export function watchAppUpdate(onReady: (activate: () => void) => void): () => void {
    if (!import.meta.env.PROD || !("serviceWorker" in navigator)) return () => {};
    const { serviceWorker } = navigator;
    const stop = new AbortController();
    const { signal } = stop;

    const start = async () => {
        const registration = await serviceWorker.register("/sw.js", { updateViaCache: "none" });
        const offer = () => {
            const { waiting } = registration;
            // Without a controller this is the first install, not an update.
            if (!waiting || !serviceWorker.controller || signal.aborted) return;
            onReady(() => {
                // Another tab can have started it already: then no `controllerchange` comes any more.
                if (waiting.state !== "installed") return window.location.reload();
                serviceWorker.addEventListener("controllerchange", () => window.location.reload(), { once: true });
                waiting.postMessage("activate");
            });
        };
        offer();
        registration.addEventListener(
            "updatefound",
            () => registration.installing?.addEventListener("statechange", offer, { signal }),
            { signal },
        );
        // An installed app stays open for days, so ask again when the user comes back to it.
        const check = () => {
            if (!document.hidden) void registration.update().catch(() => {});
        };
        document.addEventListener("visibilitychange", check, { signal });
        window.addEventListener(NEW_BUILD_EVENT, check, { signal }); // a server function answered from a newer release
    };
    // Without a service worker the app still works; only the offline page is missing.
    start().catch(() => {});
    return () => stop.abort();
}
