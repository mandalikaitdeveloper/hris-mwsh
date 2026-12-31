// The build list and the service worker (AC54, FA13, FA14, FS14). Vitest cannot run a real one, so `src/sw.js` runs here
// against fakes of the browser. The real browser run is in docs/testing/browser-ui.md → PWA checks.
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";
import { expect, test, vi } from "vitest";
import { serviceWorker } from "../../service-worker.plugin";

const source = readFileSync(new URL("../sw.js", import.meta.url), "utf8");

const BUNDLE = [
    "assets/index-a1.js",
    "assets/styles-b2.css",
    "assets/poppins-c3.woff2",
    "assets/index-a1.js.map",
    "assets/photo-d4.png",
    "server.js",
    "index.html",
];

function build(bundle: string[] = BUNDLE) {
    const emitted: { fileName: string; source: string }[] = [];
    const hook = serviceWorker().generateBundle as (this: unknown, options: unknown, bundle: unknown) => void;
    hook.call({ emitFile: (file: (typeof emitted)[number]) => emitted.push(file) }, {}, keysOf(bundle));
    const [file] = emitted as [(typeof emitted)[number]]; // reason: the hook emits one file
    const list = JSON.parse(/const PRECACHE = (\[.*\]);/.exec(file.source)?.[1] ?? "[]") as string[];
    const version = /const VERSION = "(\w+)";/.exec(file.source)?.[1];
    return { ...file, list, version };
}
const keysOf = (names: string[]) => Object.fromEntries(names.map((name) => [name, {}]));

test("AC54: the build writes /sw.js with the hashed files, the offline page, and the public icon (FA13)", () => {
    const { fileName, list, source: written } = build();
    expect(fileName).toBe("sw.js");
    expect(list).toEqual([
        "/offline.html",
        "/bff/icon/192",
        "/assets/index-a1.js",
        "/assets/poppins-c3.woff2",
        "/assets/styles-b2.css",
    ]);
    expect(written.endsWith(source)).toBe(true);
});

test("AC54: another build gets another version, so the old cache is removed (FA14)", () => {
    expect(build().version).toBe(build().version);
    expect(build(["assets/index-z9.js"]).version).not.toBe(build().version);
});

test("AC54: the worker never stores an answer and never takes over by itself (FA13, FA14)", () => {
    expect(source).not.toMatch(/\bput\(/);
    expect(source).not.toMatch(/\badd\(/);
    expect(source.match(/skipWaiting\(/g)).toHaveLength(1);
});

type Listener = (event: unknown) => void;

function run(names: string[] = [], offline = false) {
    const listeners: Record<string, Listener> = {};
    const stored = new Map<string, string[]>(names.map((name) => [name, []]));
    const caches = {
        keys: async () => [...stored.keys()],
        delete: async (name: string) => stored.delete(name),
        open: async (name: string) => ({ addAll: async (files: string[]) => void stored.set(name, files) }),
        match: async (path: string) => ([...stored.values()].flat().includes(path) ? `cached ${path}` : undefined),
    };
    const self = {
        location: { origin: "http://app.test" },
        skipWaiting: vi.fn(),
        addEventListener: (type: string, listener: Listener) => (listeners[type] = listener),
    };
    const fetch = vi.fn(async (request: { url: string }) => {
        if (offline) throw new TypeError("offline");
        return `network ${new URL(request.url).pathname}`;
    });
    const PRECACHE = ["/offline.html", "/bff/icon/192", "/assets/index-a1.js"];
    runInNewContext(source, { self, caches, fetch, URL, VERSION: "v2", PRECACHE });
    const waitFor = async (type: string) => {
        let done: unknown;
        listeners[type]?.({ waitUntil: (promise: unknown) => (done = promise) });
        await done;
    };
    const request = (path: string, init: { method?: string; mode?: string; origin?: string } = {}) => {
        const respondWith = vi.fn();
        const url = (init.origin ?? "http://app.test") + path;
        listeners.fetch?.({ request: { url, method: init.method ?? "GET", mode: init.mode ?? "cors" }, respondWith });
        return respondWith.mock.calls[0]?.[0] as Promise<unknown> | undefined;
    };
    return { listeners, stored, self, fetch, waitFor, request };
}

test("AC54: the install stores the list and waits; only Muat Ulang starts the new version (FA14, DS-EMP06)", async () => {
    const worker = run();
    await worker.waitFor("install");
    expect(worker.stored.get("hris-static-v2")).toEqual(["/offline.html", "/bff/icon/192", "/assets/index-a1.js"]);
    expect(worker.self.skipWaiting).not.toHaveBeenCalled();
    worker.listeners.message?.({ data: "something else" });
    expect(worker.self.skipWaiting).not.toHaveBeenCalled();
    worker.listeners.message?.({ data: "activate" });
    expect(worker.self.skipWaiting).toHaveBeenCalledOnce();
});

test("AC54: the new version removes the old caches", async () => {
    const worker = run(["hris-static-v1", "hris-static-v2"]);
    await worker.waitFor("activate");
    expect([...worker.stored.keys()]).toEqual(["hris-static-v2"]);
});

test("AC54: a page comes from the network, and without one the offline page shows (DS-EMP05)", async () => {
    const online = run();
    await online.waitFor("install");
    await expect(online.request("/profil", { mode: "navigate" })).resolves.toBe("network /profil");

    const offline = run([], true);
    await offline.waitFor("install");
    await expect(offline.request("/", { mode: "navigate" })).resolves.toBe("cached /offline.html");
});

test("AC54, AB17: only files of the list go through the worker (FA13, FS14)", async () => {
    const worker = run();
    await worker.waitFor("install");
    await expect(worker.request("/assets/index-a1.js")).resolves.toBe("cached /assets/index-a1.js");
    expect(worker.request("/_serverFn/abc")).toBeUndefined();
    expect(worker.request("/bff/icon/512")).toBeUndefined();
    expect(worker.request("/assets/index-a1.js", { method: "POST" })).toBeUndefined();
    expect(worker.request("/assets/index-a1.js", { origin: "http://other.test" })).toBeUndefined();
});

test("the icon of the frame comes from the network, and from the cache without one", async () => {
    const online = run();
    await online.waitFor("install");
    await expect(online.request("/bff/icon/192")).resolves.toBe("network /bff/icon/192");

    const offline = run([], true);
    await offline.waitFor("install");
    await expect(offline.request("/bff/icon/192")).resolves.toBe("cached /bff/icon/192");
});

test("AC54: the offline page has no script and no data, and holds the words of the copy table", () => {
    const page = readFileSync(new URL("../../public/offline.html", import.meta.url), "utf8");
    expect(page).not.toMatch(/<script|\son\w+=|javascript:/i);
    for (const text of ["Tidak ada koneksi", "Periksa jaringan Anda, lalu coba lagi.", "Coba Lagi"]) {
        expect(page).toContain(text);
    }
    expect(page).not.toContain("Data yang belum disimpan");
    // Without a network, a file outside the build list does not load. The logo is the only one.
    const files = [...page.matchAll(/(?:url\(|src=|<link[^>]*href=)"([^"]+)"/g)].map((match) => match[1]);
    expect(files).toEqual(["/bff/icon/192"]);
    expect(build().list).toContain(files[0]);
});
