import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { appLinksFn, redeemFn } from "./access.functions";

afterEach(() => vi.unstubAllGlobals());

const NO_COOKIE = { cookie: "" };
const redeem =
    (token = "link-token", password = "kata sandi baru yang panjang") =>
    () =>
        redeemFn({ data: { token, password } });

test("AC44: a redeem sends the token and the password, returns nothing, and signs nobody in", async () => {
    const api = useMockApi();
    const { value, error, cookies } = await inRequest(redeem(), NO_COOKIE);
    expect(error).toBeUndefined();
    expect(value).toBeUndefined();
    expect(cookies).toEqual([]);
    expect(api.seen.map(({ operation }) => operation)).toEqual(["POST /auth/links/redeem"]);
    expect(api.seen[0]?.body).toEqual({ token: "link-token", password: "kata sandi baru yang panjang" });
});

test.each([
    [{ status: 404, code: "not_found" } as const, { status: 404, code: "not_found" }],
    [
        { status: 422, code: "validation_failed", details: [{ path: "password", code: "invalid", message: "x" }] },
        { status: 422, details: [{ path: "password", code: "invalid", message: "x" }] },
    ],
    [{ status: 429, code: "rate_limited" } as const, { status: 429, code: "rate_limited" }],
    ["throw" as const, { status: 503, code: "unavailable" }],
])("AC45: a redeem maps the answer %o", async (failure, expected) => {
    const api = useMockApi();
    api.failures.set("POST /auth/links/redeem", failure as never); // reason: `details` is a literal here
    expect((await inRequest(redeem(), NO_COOKIE)).error).toMatchObject(expected);
});

test.each([
    ["", "rahasia-yang-panjang"],
    ["t".repeat(129), "rahasia-yang-panjang"],
    ["link-token", ""],
])("redeem refuses a wrong input before any API call (FF05): %#", async (token, password) => {
    const api = useMockApi();
    expect((await inRequest(redeem(token, password), NO_COOKIE)).error).toBeDefined();
    expect(api.seen).toHaveLength(0);
});

test("AC44: the two buttons go to the sign-in page of each app", async () => {
    const api = useMockApi();
    const { value } = await inRequest(appLinksFn, NO_COOKIE);
    expect(value).toEqual({ employee: "/login", hr: "http://localhost:3201/login" });
    expect(api.seen).toHaveLength(0);
});
