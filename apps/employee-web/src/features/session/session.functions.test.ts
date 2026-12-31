import { afterEach, expect, test, vi } from "vitest";
import { ACCOUNT } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { currentSessionFn, signOutFn } from "./session.functions";

afterEach(() => vi.unstubAllGlobals());

const SESSION = "__Host-hris-employee-session";
const CLEARED = new RegExp(`${SESSION}=;.*Max-Age=0`, "i");

const current =
    (background = false) =>
    () =>
        currentSessionFn({ data: { background } });
const signOut = () => signOutFn();

test("AB18: the page gets the person, the ends, and the clock of this server, never a token", async () => {
    useMockApi();
    const before = Date.now();
    const { value } = await inRequest(current());
    expect(value).toEqual({
        account_id: ACCOUNT,
        name: "Budi Santoso",
        company_name: "PT Contoh Satu",
        hr_app_href: null,
        expires_at: null,
        idle_ends_at: "2099-01-31T00:00:00Z",
        server_now: expect.any(String),
    });
    expect(Date.parse((value as { server_now: string }).server_now)).toBeGreaterThanOrEqual(before);
    expect(JSON.stringify(value)).not.toContain("token-1");
});

test("AC49: the address of the other app comes only when the HR app is open to this person", async () => {
    useMockApi({ hrAppOpen: true });
    const { value } = await inRequest(current());
    expect(value).toMatchObject({ hr_app_href: "http://localhost:3201/switch" });
});

test.each([
    [true, "true"],
    [false, null],
])("the background mark %o reaches the API (S31)", async (background, header) => {
    const api = useMockApi();
    await inRequest(current(background));
    expect(api.seen[0]?.headers.get("x-background-read")).toBe(header);
});

test("without a cookie the answer is null and nothing is asked", async () => {
    const api = useMockApi();
    expect((await inRequest(current(), { cookie: "" })).value).toBeNull();
    expect(api.seen).toHaveLength(0);
});

test("AC35: a dead cookie answers null and is removed", async () => {
    useMockApi();
    const { value, cookies } = await inRequest(current(), { cookie: `${SESSION}=dead` });
    expect(value).toBeNull();
    expect(cookies.join()).toMatch(CLEARED);
});

test("a defect of the API is an error, and the cookie stays", async () => {
    useMockApi().failures.set("GET /me/session", { status: 500, code: "internal" });
    const { error, cookies } = await inRequest(current());
    expect(error).toMatchObject({ status: 500 });
    expect(cookies.join()).not.toMatch(CLEARED);
});

test("a sign-out ends the session at the API and removes the cookie (BR36)", async () => {
    const api = useMockApi();
    const { error, cookies } = await inRequest(signOut);
    expect(error).toBeUndefined();
    expect(api.seen.map(({ operation }) => operation)).toEqual(["POST /auth/sign-out"]);
    expect(api.seen[0]?.headers.get("authorization")).toBe("Bearer token-1");
    expect(cookies.join()).toMatch(CLEARED);
});

test("FS14: the cookie goes away also when the API does not answer", async () => {
    useMockApi().failures.set("POST /auth/sign-out", "throw");
    const { error, cookies } = await inRequest(signOut);
    expect(error).toMatchObject({ status: 503 });
    expect(cookies.join()).toMatch(CLEARED);
});

test("a sign-out without a cookie asks nothing", async () => {
    const api = useMockApi();
    const { error } = await inRequest(signOut, { cookie: "" });
    expect(error).toBeUndefined();
    expect(api.seen).toHaveLength(0);
});
