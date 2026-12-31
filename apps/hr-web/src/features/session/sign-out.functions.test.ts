import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { signOutFn } from "./sign-out.functions";

afterEach(() => vi.unstubAllGlobals());

const COOKIES = "__Host-hris-hr-session=token-1; __Host-hris-hr-device=device-1; __Host-hris-hr-company=group";

test("sign-out ends the session at the API and keeps the device and the Company (AC51, BR36)", async () => {
    const api = useMockApi();
    const { cookies } = await inRequest(signOutFn, { cookie: COOKIES });
    expect(api.seen.map(({ operation }) => operation)).toEqual(["POST /auth/sign-out"]);
    expect(cookies).toHaveLength(1);
    expect(cookies[0]).toMatch(/^__Host-hris-hr-session=;.*Max-Age=0/);
});

test("the cookie goes away also when the API fails", async () => {
    useMockApi().failures.set("POST /auth/sign-out", { status: 500, code: "internal" });
    expect((await inRequest(signOutFn)).cookies.join()).toContain("Max-Age=0");
});

test("without a session no request leaves, and the cookie still goes away", async () => {
    const api = useMockApi();
    expect((await inRequest(signOutFn, { cookie: "" })).cookies.join()).toContain("Max-Age=0");
    expect(api.seen).toHaveLength(0);
});
