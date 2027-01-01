import { company, group } from "@hris/web-core/active-context";
import { afterEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { mockApi } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { rememberContextFn, saveSidebarFn, sidebarFn, startFn } from "./start.functions";

afterEach(() => vi.unstubAllGlobals());

const PT_A = { id: OTHER_COMPANY, name: "PT Andalan" };
const PT_B = { id: COMPANY, name: "PT Contoh Satu" };
const SESSION = "__Host-hris-hr-session=token-1";
const lastUsed = (value: string) => ({ cookie: `${SESSION}; __Host-hris-hr-company=${value}` });

/** The mock knows one Company. This adds what a test needs to the real session answer. */
function stubSession(over: object, options?: Parameters<typeof useMockApi>[0]) {
    const api = mockApi(options);
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        const request = new Request(input, init);
        const response = await api.handle(request);
        if (!request.url.endsWith("/hr/session") || !response.ok) return response;
        return Response.json({ ...((await response.json()) as object), ...over });
    });
    return api;
}

test("the Company that this browser used last opens (AC47, BR34)", async () => {
    stubSession({ companies: [PT_A, PT_B] });
    expect((await inRequest(startFn, lastUsed(COMPANY))).value).toEqual({ signedIn: true, context: company(COMPANY) });
    // Another browser has no cookie: the first one by name opens.
    expect((await inRequest(startFn)).value).toEqual({ signedIn: true, context: company(OTHER_COMPANY) });
});

test("a Company that the Account lost gives the first one by name (AC48)", async () => {
    stubSession({ companies: [PT_A] });
    expect((await inRequest(startFn, lastUsed(COMPANY))).value).toEqual({
        signedIn: true,
        context: company(OTHER_COMPANY),
    });
});

test("with a Group right, a new browser and a lost last Company open the Group mode (AC60, BR34)", async () => {
    stubSession({ companies: [PT_A] }, { groupKeys: ["account_setup:access"] });
    expect((await inRequest(startFn)).value).toEqual({ signedIn: true, context: group });
    expect((await inRequest(startFn, lastUsed(COMPANY))).value).toEqual({ signedIn: true, context: group });
});

test("with a Group right, a last Company that is still allowed opens (AC60)", async () => {
    stubSession({ companies: [PT_A, PT_B] }, { groupKeys: ["account_setup:access"] });
    expect((await inRequest(startFn, lastUsed(COMPANY))).value).toEqual({ signedIn: true, context: company(COMPANY) });
});

test("a Group role only opens the Group mode, and no role opens no context (BR34)", async () => {
    stubSession({ companies: [] }, { groupKeys: ["account_setup:access"] });
    expect((await inRequest(startFn)).value).toEqual({ signedIn: true, context: group });
    stubSession({ companies: [] });
    expect((await inRequest(startFn)).value).toEqual({ signedIn: true, context: null });
});

test("without a session nothing is chosen", async () => {
    useMockApi();
    expect((await inRequest(startFn, { cookie: "" })).value).toEqual({ signedIn: false });
    expect((await inRequest(startFn, { cookie: "__Host-hris-hr-session=old" })).value).toEqual({ signedIn: false });
});

const remember = (context: ReturnType<typeof company> | typeof group) => () => rememberContextFn({ data: { context } });

test("a visit of an own Company writes the cookie (AC47)", async () => {
    useMockApi();
    const { cookies } = await inRequest(remember(company(COMPANY)));
    expect(cookies.join()).toMatch(new RegExp(`^__Host-hris-hr-company=${COMPANY};.*HttpOnly; Secure; SameSite=Lax`));
});

test("a foreign Company writes nothing (AC48, FS01)", async () => {
    useMockApi();
    const { error, cookies } = await inRequest(remember(company(OTHER_COMPANY)));
    expect(error).toMatchObject({ status: 404 });
    expect(cookies).toEqual([]);
});

test("a Company that the session no longer lists writes nothing (AC48)", async () => {
    stubSession({ companies: [PT_A] });
    expect((await inRequest(remember(company(COMPANY)))).cookies).toEqual([]);
});

test("the Group mode is remembered only with a Group role", async () => {
    useMockApi();
    expect((await inRequest(remember(group))).cookies).toEqual([]);
    useMockApi({ groupKeys: ["account_setup:access"] });
    expect((await inRequest(remember(group))).cookies.join()).toMatch(/^__Host-hris-hr-company=group;/);
});

test("without a session nothing is remembered: 401 (FQ04)", async () => {
    const api = useMockApi();
    const { error, cookies } = await inRequest(remember(company(COMPANY)), { cookie: "" });
    expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(cookies).toEqual([]);
    expect(api.seen).toHaveLength(0);
});

test("the width of the sidebar is a cookie of its own, read by the server", async () => {
    const save = (collapsed: boolean) => () => saveSidebarFn({ data: { collapsed } });
    const { cookies } = await inRequest(save(true));
    expect(cookies.join()).toMatch(/^__Host-hris-hr-sidebar=collapsed;.*HttpOnly; Secure; SameSite=Lax/);
    expect(cookies.join()).toContain(`Max-Age=${180 * 86400}`);
    expect((await inRequest(save(false))).cookies.join()).toMatch(/^__Host-hris-hr-sidebar=open;/);
    const at = (value: string) => inRequest(sidebarFn, { cookie: `__Host-hris-hr-sidebar=${value}` });
    expect((await at("collapsed")).value).toEqual({ collapsed: true });
    expect((await at("open")).value).toEqual({ collapsed: false });
    expect((await inRequest(sidebarFn, { cookie: "" })).value).toEqual({ collapsed: false });
});
