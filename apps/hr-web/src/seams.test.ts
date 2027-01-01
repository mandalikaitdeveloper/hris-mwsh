// Server seams between the sign-in, the frame, and the change between the apps. Only `fetch` is a fake (FQ03).
import { afterEach, expect, test, vi } from "vitest";
import { receiveSwitchFn } from "#/features/session/switch.functions";
import { COMPANY, OTHER_COMPANY } from "../test/mock-api";
import { inRequest, useMockApi } from "../test/request";
import { loadServerFirst } from "../test/server";

loadServerFirst();
afterEach(() => vi.unstubAllGlobals());

async function serve(path: string, cookie: string) {
    const { default: server } = await import("@tanstack/react-start/server-entry");
    return server.fetch(new Request(`http://localhost:3201${path}`, { headers: { accept: "text/html", cookie } }));
}
const SESSION = "__Host-hris-hr-session=token-1";

/** The API with two Companies, so that the last one is a choice. */
function useTwoCompanies() {
    const api = useMockApi();
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        const response = await api.handle(input, init);
        const companies = [
            { id: COMPANY, name: "PT Contoh Satu" },
            { id: OTHER_COMPANY, name: "PT Contoh Dua" },
        ];
        return Response.json({ ...((await response.json()) as object), companies }, { status: response.status });
    });
}

test("AC42, BR34: a live session on /login goes to /, and / goes on to the last Company", async () => {
    useTwoCompanies();
    // By name "PT Contoh Dua" comes first, so only the cookie leads to the other one.
    const cookie = `${SESSION}; __Host-hris-hr-company=${COMPANY}`;
    const first = await serve("/login", cookie);
    expect(first.headers.get("location")).toBe("/");
    const second = await serve("/", cookie);
    expect(second.headers.get("location")).toBe(`/c/${COMPANY}`);
});

/** The cookies of the browser after an answer: each `Set-Cookie` replaces one, and `Max-Age=0` removes it. */
function jarAfter(before: string, lines: string[]) {
    const jar = new Map(before.split("; ").map((pair) => [pair.split("=")[0], pair]));
    for (const line of lines) {
        const pair = line.split(";")[0] ?? "";
        if (/Max-Age=0/i.test(line)) jar.delete(pair.split("=")[0]);
        else jar.set(pair.split("=")[0], pair);
    }
    return [...jar.values()].join("; ");
}

test("AB16: after a change from the other app, the code page shows although a session was live", async () => {
    useMockApi();
    const state = "s".repeat(43);
    const cookie = `${SESSION}; __Host-hris-hr-switch=${state}`;
    const { cookies } = await inRequest(() => receiveSwitchFn({ data: { key: "key-1", state } }), { cookie });
    const page = await serve("/login/code", jarAfter(cookie, cookies));
    expect(page.status).toBe(200);
    expect(await page.text()).toContain("Kode Verifikasi");
});
