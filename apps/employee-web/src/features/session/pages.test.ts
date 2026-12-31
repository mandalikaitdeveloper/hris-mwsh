// The guards of the pages, through the whole server of the app. Only `fetch` is a fake (FQ03).
import { afterEach, expect, test, vi } from "vitest";
import { useMockApi } from "../../../test/request";

afterEach(() => vi.unstubAllGlobals());

const SESSION = "__Host-hris-employee-session";

async function serve(path: string, cookie = "") {
    const { default: server } = await import("@tanstack/react-start/server-entry");
    return server.fetch(new Request(`http://localhost:3202${path}`, { headers: { accept: "text/html", cookie } }));
}
const location = (response: Response) => response.headers.get("location");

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

test("the start page with a session holds the person and no token (AB18)", async () => {
    useMockApi();
    const response = await serve("/", `${SESSION}=token-1`);
    expect(response.status).toBe(200);
    const page = await response.text();
    expect(page).toContain("Selamat datang, Budi Santoso");
    expect(page).toContain("PT Contoh Satu");
    expect(page).not.toContain("token-1");
});
