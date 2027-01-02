// The whole server of the app: routes, `start.ts`, and the server routes. Only `fetch` is a fake (FQ03).
import { mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useMockApi } from "../test/request";
import { loadServerFirst } from "../test/server";

loadServerFirst();
const saved = { ...process.env };
beforeEach(() => vi.resetModules()); // `env.ts` reads the variables once per server start
afterEach(() => {
    process.env = { ...saved };
    vi.unstubAllGlobals();
});

async function serve(path: string, init?: RequestInit) {
    const { default: server } = await import("@tanstack/react-start/server-entry");
    return server.fetch(new Request(`http://localhost:3201${path}`, init));
}
const html = { headers: { accept: "text/html" } };

/** Every public page of ui.md → Screens, and the pages that are not built yet. */
const PUBLIC_PAGES = [
    "/login",
    "/login/code",
    "/login/setup",
    "/switch",
    "/switch/send",
    "/switch/receive",
    "/halaman-yang-tidak-ada",
];

async function refusesFrame(path: string) {
    const { headers } = await serve(path, html);
    expect(headers.get("content-security-policy")).toContain("frame-ancestors 'none'");
    expect(headers.get("content-security-policy")).toMatch(/script-src 'self'/);
    expect(headers.get("cache-control")).toBe("no-store");
    expect(headers.get("cross-origin-opener-policy")).toBe("same-origin");
    // "Lokasi Saat Ini" of a Location reads the position of the own device (BR29). Camera and microphone stay closed.
    expect(headers.get("permissions-policy")).toBe("camera=(), geolocation=(self), microphone=()");
    expect(headers.get("referrer-policy")).toBe("no-referrer");
    expect(headers.get("x-content-type-options")).toBe("nosniff");
    expect(headers.get("x-app-build")).toBeTruthy();
}

test.each(PUBLIC_PAGES)("AB19: %s refuses a frame and carries the security headers (FS08)", async (path) => {
    useMockApi();
    await refusesFrame(path);
});

test.each(["/login", "/health", "/bff/icon/192"])("AB19: %s refuses a frame too", async (path) => {
    useMockApi();
    const { headers } = await serve(path);
    expect(headers.get("content-security-policy")).toContain("frame-ancestors 'none'");
});

/** The policy of one answer. The nonce is new each time. */
async function policy(origin?: string, mapStyle?: string) {
    vi.resetModules();
    process.env.FILE_STORAGE_ORIGIN = origin ?? "";
    process.env.MAP_STYLE_URL = mapStyle ?? "";
    const { headers } = await serve("/health");
    return (headers.get("content-security-policy") ?? "").replace(/'nonce-[^']+'/, "'nonce'").split("; ");
}

test("W2: the policy allows the one bucket of the storage, for the transfer and the logo only (FS08, ADR 0024)", async () => {
    useMockApi();
    const closed = await policy();
    expect(closed).toContain("img-src 'self' data:");
    expect(closed.join()).not.toContain("connect-src");
    const open = await policy("https://files.example.test/bucket/");
    expect(open.filter((directive) => !closed.includes(directive))).toEqual([
        "img-src 'self' data: https://files.example.test/bucket/",
        "connect-src 'self' https://files.example.test/bucket/",
    ]);
    expect(closed.filter((directive) => !open.includes(directive))).toEqual(["img-src 'self' data:"]);
});

const STYLE = "https://tiles.example.test/styles/liberty";

test("without MAP_STYLE_URL the policy is the one of a deployment without a map (FS08, ADR 0029)", async () => {
    useMockApi();
    expect((await policy()).join("; ")).toBe(
        "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
            "img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'",
    );
});

test("MAP_STYLE_URL opens its origin, blob images, and the own worker, and nothing else (FS08, ADR 0029)", async () => {
    useMockApi();
    const closed = await policy();
    const open = await policy(undefined, STYLE);
    expect(open.filter((directive) => !closed.includes(directive))).toEqual([
        "img-src 'self' data: blob:",
        "connect-src 'self' https://tiles.example.test",
        "worker-src 'self'",
    ]);
    expect(closed.filter((directive) => !open.includes(directive))).toEqual(["img-src 'self' data:"]);
    expect((await serve("/health")).headers.get("referrer-policy")).toBe("no-referrer");
});

test("the map and the storage share one img-src and one connect-src (FS08)", async () => {
    useMockApi();
    const both = await policy("https://files.example.test/bucket/", STYLE);
    expect(both).toContain("img-src 'self' data: https://files.example.test/bucket/ blob:");
    expect(both).toContain("connect-src 'self' https://files.example.test/bucket/ https://tiles.example.test");
    expect(both.filter((directive) => directive.startsWith("connect-src"))).toHaveLength(1);
});

test("a POST of another site is 403 and reaches no API (FS07)", async () => {
    const api = useMockApi();
    const post = (site: string) =>
        serve("/login", { method: "POST", headers: { "sec-fetch-site": site, origin: "http://evil.test" } });
    expect((await post("cross-site")).status).toBe(403);
    expect((await post("same-site")).status).toBe(403);
    expect(api.seen).toHaveLength(0);
});

test("a server function call of another site is 403 (FS07)", async () => {
    useMockApi();
    const response = await serve("/_serverFn/any", { headers: { "sec-fetch-site": "cross-site" } });
    expect(response.status).toBe(403);
});

/** A request as a browser of the own origin sends it. `length` is the `Content-Length` header; `null` sends none. */
const upload = (length: number | null, headers: Record<string, string> = {}) => ({
    method: "POST",
    headers: {
        "sec-fetch-site": "same-origin",
        ...(length === null ? {} : { "content-length": String(length) }),
        ...headers,
    },
    body: "contoh",
});

test.each(["/login", "/_serverFn/any", "/health"])(
    "S06: a body above 64 KB, or without a length, is 413 at %s and reaches no API",
    async (path) => {
        const api = useMockApi();
        expect((await serve(path, upload(64 * 1024 + 1))).status).toBe(413);
        expect((await serve(path, upload(null))).status).toBe(413);
        expect((await serve(path, upload(6, { "transfer-encoding": "chunked" }))).status).toBe(413);
        expect(api.seen).toHaveLength(0);
    },
);

test("S06: a body of 64 KB passes the limit, and a GET without a body is never refused", async () => {
    useMockApi();
    expect((await serve("/login", upload(64 * 1024))).status).not.toBe(413);
    expect((await serve("/health")).status).toBe(204);
});

test("S06: only a path of the upload list may pass the limit, and without a query trick", async () => {
    const { refusesBody } = await import("./start");
    const uploads = ["/_serverFn/test-upload"];
    const post = (path: string, length: number | null) => new Request(`http://localhost:3201${path}`, upload(length));
    expect(refusesBody(post("/_serverFn/test-upload", 1024 * 1024), uploads)).toBe(false);
    expect(refusesBody(post("/_serverFn/test-upload", null), uploads)).toBe(false);
    expect(refusesBody(post("/_serverFn/test-upload-2", 1024 * 1024), uploads)).toBe(true);
    expect(refusesBody(post("/_serverFn/other?x=/_serverFn/test-upload", 1024 * 1024), uploads)).toBe(true);
    // The list of the app is empty: the import adds its one path with its server function.
    expect(refusesBody(post("/_serverFn/test-upload", 1024 * 1024))).toBe(true);
});

test("/health answers 204 without a call of the API (FA10)", async () => {
    const api = useMockApi();
    expect((await serve("/health")).status).toBe(204);
    expect(api.seen).toHaveLength(0);
});

test.each(["Contoh HR", "Perusahaan <Dua>"])(
    "AC57: the name %s of the deployment is in the title, without a new build",
    async (name) => {
        useMockApi();
        process.env.APP_NAME = name;
        const page = await (await serve("/login", html)).text();
        const escaped = name.replaceAll("<", "&lt;").replaceAll(">", "&gt;");
        expect(page).toContain(`<title>Masuk · ${escaped}</title>`);
    },
);

test.each(["192", "512", "maskable-512", "apple-180"])("the icon %s defaults to the file of the app", async (size) => {
    delete process.env.APP_ICON_DIR;
    const response = await serve(`/bff/icon/${size}`);
    expect(response.status).toBe(302);
    expect(response.headers.get("location")).toBe(`/icon-${size}.png`);
});

test("the icon comes from APP_ICON_DIR when it holds the file, else the default", async () => {
    const dir = await mkdtemp(join(tmpdir(), "hr-icons-"));
    await writeFile(join(dir, "icon-192.png"), "png-of-the-deployment");
    process.env.APP_ICON_DIR = dir;
    const own = await serve("/bff/icon/192");
    expect(own.status).toBe(200);
    expect(own.headers.get("content-type")).toBe("image/png");
    expect(await own.text()).toBe("png-of-the-deployment");
    expect((await serve("/bff/icon/512")).headers.get("location")).toBe("/icon-512.png");
});

test.each(["64", "192.png", "..%2F..%2Fetc%2Fpasswd", "toString"])("there is no icon %s", async (size) => {
    delete process.env.APP_ICON_DIR;
    expect((await serve(`/bff/icon/${size}`)).status).toBe(404);
});

test("N21: no schema of the app is made before Zod is jitless, because the policy has no 'unsafe-eval'", async () => {
    /** The place of each schema that would probe `eval`. */
    const early: string[] = [];
    vi.doMock("zod", async (original) => {
        const real = await original<typeof import("zod")>();
        real.config({ jitless: false }); // an earlier test of this worker may have set it
        const object: typeof real.z.object = (...input) => {
            if (!real.config().jitless) early.push(new Error().stack?.split("\n")[2]?.trim() ?? "?");
            return real.z.object(...input);
        };
        return { ...real, z: { ...real.z, object } };
    });
    await import("./router");
    expect(early).toEqual([]);
    vi.doUnmock("zod");
});
