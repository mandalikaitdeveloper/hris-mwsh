import { safeRedirect } from "@hris/web-core/safe-redirect";
import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { currentSessionFn, signInFn, signOutFn } from "./session.functions";

afterEach(() => vi.unstubAllGlobals());

test("sign-in writes a __Host- cookie and returns no token (FS02)", async () => {
    useMockApi();
    const sign = (password: string) => () => signInFn({ data: { email: "a@contoh.test", password } });
    const { value, cookies } = await inRequest(sign("rahasia"), { cookie: "" });
    expect(value).toBeUndefined();
    expect(cookies.join()).toMatch(/^__Host-hris-hr-session=token-1;.*HttpOnly; Secure; SameSite=Lax/i);
    expect((await inRequest(sign("salah"), { cookie: "" })).error).toMatchObject({ code: "invalid_credentials" });
});

test("a dead session is no actor, and its cookie goes away", async () => {
    useMockApi();
    const { value, cookies } = await inRequest(currentSessionFn, { cookie: "__Host-hris-hr-session=old" });
    expect(value).toBeNull();
    expect(cookies.join()).toContain("Max-Age=0");
});

test("sign-out clears the cookie also when the API fails", async () => {
    useMockApi().failures.set("POST /auth/sign-out", { status: 500, code: "internal" });
    expect((await inRequest(signOutFn)).cookies.join()).toContain("Max-Age=0");
});

test.each([
    ["/c/1/divisions?status=active", "/c/1/divisions?status=active"],
    ["https://evil.test", "/"],
    ["//evil.test", "/"],
    ["/\\evil.test", "/"],
    ["//[", "/"],
    ["/.//evil.test", "/"],
    ["/%2e//evil.test", "/"],
    ["javascript:alert(1)", "/"],
    [undefined, "/"],
])("redirect target %s goes to %s (FS04)", (target, expected) => {
    expect(safeRedirect(target)).toBe(expected);
});
