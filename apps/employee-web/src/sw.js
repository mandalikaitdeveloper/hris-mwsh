// The build puts VERSION and PRECACHE above this line (`service-worker.plugin.ts`).
/* global VERSION, PRECACHE */
const CACHE = `hris-static-${VERSION}`;
const OFFLINE = "/offline.html";

self.addEventListener("install", (event) => {
    // No skipWaiting here: the new version waits until the user presses "Muat Ulang".
    event.waitUntil(caches.open(CACHE).then((cache) => cache.addAll(PRECACHE)));
});

self.addEventListener("activate", (event) => {
    const removeOld = async () => {
        const names = await caches.keys();
        await Promise.all(names.filter((name) => name !== CACHE).map((name) => caches.delete(name)));
    };
    event.waitUntil(removeOld());
});

self.addEventListener("message", (event) => {
    if (event.data === "activate") void self.skipWaiting();
});

self.addEventListener("fetch", (event) => {
    const { request } = event;
    const url = new URL(request.url);
    if (request.method !== "GET" || url.origin !== self.location.origin) return;
    // A page always comes from the network. Nothing that the server answers here is stored.
    if (request.mode === "navigate") {
        event.respondWith(fetch(request).catch(() => caches.match(OFFLINE)));
        return;
    }
    // Only a file of the list. A server function, a stream, and a photo go past the service worker.
    if (PRECACHE.includes(url.pathname)) {
        event.respondWith(caches.match(url.pathname).then((hit) => hit ?? fetch(request)));
    }
});
