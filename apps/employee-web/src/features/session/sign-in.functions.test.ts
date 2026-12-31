import { ERROR_TEXT } from "@hris/web-core/messages";
import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { liveSessionFn, signInFn } from "./sign-in.functions";

afterEach(() => vi.unstubAllGlobals());

const NO_COOKIE = { cookie: "" };
const SESSION = "__Host-hris-employee-session";

const signIn =
    (password = "rahasia") =>
    () =>
        signInFn({ data: { name: "budi", password } });

test("AB18: a sign-in writes the session cookie and returns nothing of it", async () => {
    const api = useMockApi();
    const { value, error, cookies } = await inRequest(signIn(), NO_COOKIE);
    expect(error).toBeUndefined();
    expect(value).toBeUndefined();
    expect(cookies.join()).toMatch(new RegExp(`${SESSION}=token-1;.*HttpOnly; Secure; SameSite=Lax`, "i"));
    expect(cookies.join()).toContain("Expires=Sat, 31 Jan 2099");
    expect(api.seen.map(({ operation }) => operation)).toEqual(["POST /auth/employee/sign-in"]);
    expect(api.seen[0]?.body).toEqual({ name: "budi", password: "rahasia" });
});

test("AB16: an older session of this browser ends at the API before the new cookie", async () => {
    const api = useMockApi();
    await inRequest(signIn(), { cookie: `${SESSION}=old-token` });
    expect(api.seen.map(({ operation }) => operation)).toEqual(["POST /auth/employee/sign-in", "POST /auth/sign-out"]);
    expect(api.seen[1]?.headers.get("authorization")).toBe("Bearer old-token");
});

test("AB16: a failed end of the older session does not stop the sign-in", async () => {
    const api = useMockApi();
    api.failures.set("POST /auth/sign-out", "throw");
    const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
    const { error, cookies } = await inRequest(signIn(), { cookie: `${SESSION}=old-token` });
    expect(error).toBeUndefined();
    expect(cookies.join()).toContain(`${SESSION}=token-1`);
    expect(warn.mock.calls).toHaveLength(1);
    const line = JSON.parse(String(warn.mock.calls[0]?.[0])) as Record<string, unknown>;
    expect(line.message).toBe("the older session did not end at the API");
    expect(Object.keys(line).sort()).toEqual(["level", "message", "requestId", "time"]);
    warn.mockRestore();
});

test("a refused sign-in writes no cookie and ends no older session", async () => {
    const api = useMockApi();
    const { error, cookies } = await inRequest(signIn("salah"), { cookie: `${SESSION}=old-token` });
    expect(error).toMatchObject({ status: 401, message: ERROR_TEXT.invalid_credentials });
    expect(cookies).toEqual([]);
    expect(api.seen).toHaveLength(1);
});

test.each([
    [{ status: 429, code: "rate_limited" } as const, { status: 429, code: "rate_limited" }],
    ["throw" as const, { status: 503, code: "unavailable" }],
])("signIn maps a failure %o", async (failure, expected) => {
    const api = useMockApi();
    api.failures.set("POST /auth/employee/sign-in", failure);
    const { error, cookies } = await inRequest(signIn(), NO_COOKIE);
    expect(error).toMatchObject(expected);
    expect(cookies).toEqual([]);
});

test.each([
    [" ", "x"],
    ["budi", ""],
])("signIn refuses the input %o / %o before any API call (FF05)", async (name, password) => {
    const api = useMockApi();
    const { error } = await inRequest(() => signInFn({ data: { name, password } }), NO_COOKIE);
    expect(error).toBeDefined();
    expect(api.seen).toHaveLength(0);
});

test("AC42: a live session says so, and without a cookie nothing is asked", async () => {
    const api = useMockApi();
    expect((await inRequest(liveSessionFn)).value).toBe(true);
    api.seen.length = 0;
    expect((await inRequest(liveSessionFn, NO_COOKIE)).value).toBe(false);
    expect(api.seen).toHaveLength(0);
});

test("AC35: a dead cookie is removed and answers no", async () => {
    useMockApi();
    const { value, cookies } = await inRequest(liveSessionFn, { cookie: `${SESSION}=dead` });
    expect(value).toBe(false);
    expect(cookies.join()).toMatch(new RegExp(`${SESSION}=;.*Max-Age=0`, "i"));
});

test("a defect of the API is an error, not a signed-out page", async () => {
    useMockApi().failures.set("GET /me/session", { status: 500, code: "internal" });
    const { error, cookies } = await inRequest(liveSessionFn);
    expect(error).toMatchObject({ status: 500 });
    expect(cookies).toEqual([]);
});
