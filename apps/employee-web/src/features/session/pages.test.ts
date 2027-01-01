// The guards of the pages, through the whole server of the app. Only `fetch` is a fake (FQ03).
import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { loadServerFirst } from "../../../test/server";
import { receiveSwitchFn } from "./switch.functions";

loadServerFirst();
afterEach(() => vi.unstubAllGlobals());

const SESSION = "__Host-hris-employee-session";

async function serve(path: string, cookie = "") {
    const { default: server } = await import("@tanstack/react-start/server-entry");
    return server.fetch(new Request(`http://localhost:3202${path}`, { headers: { accept: "text/html", cookie } }));
}
const location = (response: Response) => response.headers.get("location");

/** The text of a page without its tags: the name stands in an element of its own inside the title. */
const textOf = (html: string) => html.replace(/<!--.*?-->|<[^>]+>/g, "");

test("the start page without a session goes to the sign-in page, and asks nothing", async () => {
    const api = useMockApi();
    const response = await serve("/");
    expect(response.status).toBe(307);
    expect(location(response)).toBe("/login");
    expect(api.seen).toHaveLength(0);
});

test("AC35: an old cookie gives the sign-in page once, without a loop, and is removed", async () => {
    useMockApi();
    const first = await serve("/", `${SESSION}=dead`);
    expect(location(first)).toBe("/login");
    expect(first.headers.getSetCookie().join()).toMatch(new RegExp(`${SESSION}=;.*Max-Age=0`, "i"));
    const signIn = await serve("/login", `${SESSION}=dead`);
    expect(signIn.status).toBe(200);
    expect(signIn.headers.getSetCookie().join()).toMatch(new RegExp(`${SESSION}=;.*Max-Age=0`, "i"));
});

test("AC42: the sign-in page with a live session goes to the start page", async () => {
    useMockApi();
    const response = await serve("/login", `${SESSION}=token-1`);
    expect(response.status).toBe(307);
    expect(location(response)).toBe("/");
});

test("the access link page opens for every browser, also with a live session", async () => {
    const api = useMockApi();
    const response = await serve("/access", `${SESSION}=token-1`);
    expect(response.status).toBe(200);
    expect(api.seen).toHaveLength(0);
});

test("BR25: the layout names the page for the way back after a sign-in", async () => {
    useMockApi();
    const response = await serve("/?tab=1");
    expect(location(response)).toBe("/login?redirect=%2F%3Ftab%3D1");
});

test("AB16: a change from the HR app ends at the start page of the person of the key", async () => {
    const api = useMockApi();
    // The key belongs to Sari; the browser still holds the session of Budi.
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        const request = new Request(input, init);
        const path = new URL(request.url).pathname;
        const sari = request.headers.get("authorization") === "Bearer token-sari";
        if (path === "/auth/employee/handoff") {
            return Response.json({ token: "token-sari", expires_at: null, idle_ends_at: "2099-01-31T00:00:00Z" });
        }
        if (path === "/me/session" && sari) {
            const me = await api.handle("http://api.test/me/session", { headers: { authorization: "Bearer token-1" } });
            return Response.json({ ...((await me.json()) as object), name: "Sari Wulandari" });
        }
        return api.handle(input, init);
    });
    const state = "s".repeat(43);
    const { cookies } = await inRequest(() => receiveSwitchFn({ data: { key: "key-1", state } }), {
        cookie: `${SESSION}=token-1; __Host-hris-employee-switch=${state}`,
    });
    const cookie = cookies.find((line) => line.startsWith(`${SESSION}=`))?.split(";")[0] ?? "";
    const page = await (await serve("/", cookie)).text();
    expect(textOf(page)).toContain("Selamat datang, Sari Wulandari");
    expect(page).not.toContain("Budi Santoso");
});

test("BR25: the page after the end of a session names nobody and shows no strip", async () => {
    useMockApi();
    const page = await (await serve("/login?reason=ended&redirect=%2F", `${SESSION}=dead`)).text();
    expect(page).toContain("Waktu masuk Anda sudah berakhir.");
    expect(page).not.toContain("Budi Santoso");
    expect(page).not.toContain("Tidak ada koneksi");
    expect(page).not.toContain("Versi baru tersedia");
});

test("the body font is preloaded once on a page", async () => {
    useMockApi();
    const page = await (await serve("/login")).text();
    expect(page.match(/<link rel="preload" as="font"/g)).toHaveLength(1);
});

test("the start page with a session holds the person and no token (AB18)", async () => {
    useMockApi();
    const response = await serve("/", `${SESSION}=token-1`);
    expect(response.status).toBe(200);
    const page = await response.text();
    expect(textOf(page)).toContain("Selamat datang, Budi Santoso");
    expect(page).toContain("PT Contoh Satu");
    expect(page).not.toContain("token-1");
});
