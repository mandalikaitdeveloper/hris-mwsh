// The Nitro plugin, with its one hook. The built app proves that Nitro runs the hook on a static file.
import { afterEach, beforeEach, expect, test, vi } from "vitest";

const saved = { ...process.env };
beforeEach(() => vi.resetModules()); // `env.ts` reads the variables once per server start
afterEach(() => {
    process.env = { ...saved };
});

const WORKER = "/assets/maplibre-gl-worker-CLgqgpg1.mjs";
const LONG = "public, max-age=31536000, immutable";

/** The headers of a static answer after the plugin saw it. */
async function answer(path: string, mapStyle: string) {
    process.env.MAP_STYLE_URL = mapStyle;
    const { default: plugin } = await import("./worker-policy");
    let hook: ((response: Response, event: { req: Request }) => void) | undefined;
    plugin({ hooks: { hook: (_name: string, run: typeof hook) => void (hook = run) } } as never);
    const response = new Response("", { headers: { "cache-control": LONG } });
    hook?.(response, { req: new Request(`http://localhost:3201${path}`) });
    return response.headers;
}

test("the map worker may connect to the origin of the style only, and is never kept (FS08, ADR 0029)", async () => {
    const headers = await answer(WORKER, "https://tiles.example.test/styles/liberty?key=1");
    expect(headers.get("content-security-policy")).toBe(
        "default-src 'none'; script-src 'self'; connect-src https://tiles.example.test",
    );
    // The policy comes from the setting of this server start, so a kept copy would hold an old one.
    expect(headers.get("cache-control")).toBe("no-store");
});

test("without MAP_STYLE_URL the map worker may connect to nothing", async () => {
    const headers = await answer(WORKER, "");
    expect(headers.get("content-security-policy")).toBe("default-src 'none'; script-src 'self'; connect-src 'none'");
});

test.each(["/assets/map-engine-DgrX0dRZ.js", "/assets/styles-DIZPjOi6.css", "/login"])(
    "%s keeps its headers",
    async (path) => {
        const headers = await answer(path, "https://tiles.example.test/styles/liberty");
        expect(headers.get("content-security-policy")).toBeNull();
        expect(headers.get("cache-control")).toBe(LONG);
    },
);
