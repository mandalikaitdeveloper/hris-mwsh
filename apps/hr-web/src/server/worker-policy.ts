/**
 * A Nitro plugin (`vite.config.ts`). The map worker is a static file, so `start.ts` never sees it, and a worker takes its
 * policy from its own answer, not from the page. Without this, the worker could send a request to any host (ADR 0029).
 */
import { definePlugin } from "nitro";
import { env } from "./env";

const WORKER = /^\/assets\/maplibre-gl-worker-[\w-]+\.mjs$/;

export default definePlugin((app) => {
    app.hooks.hook("response", (response, event) => {
        if (!WORKER.test(new URL(event.req.url).pathname)) return;
        const map = env.MAP_STYLE_URL ? new URL(env.MAP_STYLE_URL).origin : "'none'";
        response.headers.set("Content-Security-Policy", `default-src 'none'; script-src 'self'; connect-src ${map}`);
        // The long cache of the static files would keep the policy of an older setting.
        response.headers.set("Cache-Control", "no-store");
    });
});
