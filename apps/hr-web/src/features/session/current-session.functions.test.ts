import { afterEach, expect, test, vi } from "vitest";
import { ACCOUNT, COMPANY } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { currentSessionFn } from "./current-session.functions";

afterEach(() => vi.unstubAllGlobals());

const read =
    (background = false) =>
    () =>
        currentSessionFn({ data: { background } });

test("the session answer holds the ends, the clock of the web server, and no token (FS02, ADR 0019)", async () => {
    useMockApi({
        groupKeys: ["account_setup:access"],
        groupReferences: ["group_role"],
        groupName: "Grup Contoh",
    });
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime("2027-01-01T01:00:00Z");
    const { value } = await inRequest(read());
    vi.useRealTimers();
    expect(value).toEqual({
        account_id: ACCOUNT,
        name: "Sari Wulandari",
        username: "sari",
        companies: [{ id: COMPANY, name: "PT Contoh Satu", logo_url: null }],
        group_keys: ["account_setup:access"],
        group_references: ["group_role"],
        group_name: "Grup Contoh",
        employee_app_url: "http://localhost:3202/switch",
        expires_at: "2099-01-01T00:00:00Z",
        idle_ends_at: "2099-01-01T00:00:00Z",
        server_now: "2027-01-01T01:00:00.000Z",
    });
    expect(JSON.stringify(value)).not.toContain("token");
});

test("no address of the employee app when it is closed to this Account (AC49, BR35)", async () => {
    const api = useMockApi();
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        const response = await api.handle(input, init);
        return Response.json({ ...((await response.json()) as object), employee_app_open: false });
    });
    expect((await inRequest(read())).value).toMatchObject({ employee_app_url: null });
});

test("only the check before the warning is a background read, so it never moves the end (S31, AC52)", async () => {
    const api = useMockApi();
    await inRequest(read());
    await inRequest(read(true));
    expect(api.seen.map(({ headers }) => headers.get("x-background-read"))).toEqual([null, "true"]);
});

test("without a cookie there is no session and no request", async () => {
    const api = useMockApi();
    expect((await inRequest(read(), { cookie: "" })).value).toBeNull();
    expect(api.seen).toHaveLength(0);
});

test("a dead cookie is no session, and it goes away, so no loop follows (AC35)", async () => {
    useMockApi();
    const { value, cookies } = await inRequest(read(), { cookie: "__Host-hris-hr-session=old" });
    expect(value).toBeNull();
    expect(cookies.join()).toMatch(/__Host-hris-hr-session=;.*Max-Age=0/);
});

test("a broken API keeps the session cookie", async () => {
    useMockApi().failures.set("GET /hr/session", { status: 503, code: "unavailable" });
    const { error, cookies } = await inRequest(read());
    expect(error).toMatchObject({ code: "unavailable" });
    expect(cookies).toEqual([]);
});
