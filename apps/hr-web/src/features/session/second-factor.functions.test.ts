import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { confirmFactorFn, newRecoveryCodesFn, setUpFactorFn } from "./second-factor.functions";

afterEach(() => vi.unstubAllGlobals());

const NO_COOKIE = { cookie: "" };
const CHALLENGE = "__Host-hris-hr-challenge";
const SESSION = "__Host-hris-hr-session";
const challenge = (next: "code" | "setup" = "setup", needs_password = false) =>
    `${CHALLENGE}=${encodeURIComponent(JSON.stringify({ challenge: "challenge-1", next, needs_password }))}`;

const setUp = () => setUpFactorFn();
const confirm = (password?: string) => () => confirmFactorFn({ data: { code: "123 456", password } });
const renew = () => newRecoveryCodesFn({ data: { code: "123456" } });

test("AB18: the setup sends the challenge of the cookie and returns the secret and its address only", async () => {
    const api = useMockApi();
    const { value } = await inRequest(setUp, { cookie: challenge() });
    expect(value).toEqual({
        next: "scan",
        secret: "JBSWY3DPEHPK3PXP",
        otpauth_url: "otpauth://totp/HRIS:sari?secret=JBSWY3DPEHPK3PXP",
    });
    expect(api.calls()).toHaveLength(1);
    expect(api.seen[0]?.body).toEqual({ challenge: "challenge-1" });
});

test.each([
    ["no started sign-in", ""],
    ["a started sign-in that needs a code", challenge("code")],
])("the setup and its confirm answer restart with %s, and call nothing", async (_name, cookie) => {
    const api = useMockApi();
    for (const call of [setUp, confirm()]) {
        const { value } = await inRequest<unknown>(call, { cookie });
        expect(value).toEqual({ next: "restart" });
    }
    expect(api.seen).toEqual([]);
});

test("AB18, AC46: the confirm gives the browser the codes and nothing else; the session goes into its cookie", async () => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(confirm("rahasia"), { cookie: challenge("setup", true) });
    expect(value).toEqual({ next: "codes", recovery_codes: expect.any(Array) });
    expect((value as { recovery_codes: string[] }).recovery_codes).toHaveLength(10);
    expect(JSON.stringify(value)).not.toMatch(/token-1|challenge-1/);
    expect(cookies.join()).toMatch(new RegExp(`${SESSION}=token-1;.*HttpOnly; Secure; SameSite=Lax`, "i"));
    expect(cookies.join()).toMatch(new RegExp(`${CHALLENGE}=;.*Max-Age=0`, "i"));
    expect(api.seen[0]?.body).toEqual({ challenge: "challenge-1", code: "123456", password: "rahasia" });
});

test("AB16: the confirm ends an older session of this browser first", async () => {
    const api = useMockApi();
    await inRequest(confirm(), { cookie: `${challenge()}; ${SESSION}=old-token` });
    const signOut = api.seen.find(({ operation }) => operation === "POST /auth/sign-out");
    expect(signOut?.headers.get("authorization")).toBe("Bearer old-token");
});

test("a lost answer of the first code is unavailable, keeps the challenge, and writes no session", async () => {
    const api = useMockApi();
    api.failures.set("POST /auth/hr/sign-in/setup/confirm", "throw");
    const { error, cookies } = await inRequest(confirm(), { cookie: challenge() });
    expect(error).toMatchObject({ status: 503, code: "unavailable" });
    expect(cookies).toEqual([]);
});

test("AC58: new codes need a session: 401 and no call without one", async () => {
    const api = useMockApi();
    const { error } = await inRequest(renew, NO_COOKIE);
    expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(api.seen).toEqual([]);
});

test("AC58: new codes send the code once and return the codes only", async () => {
    const api = useMockApi();
    const { value } = await inRequest(renew);
    expect(Object.keys(value as object)).toEqual(["recovery_codes"]);
    expect(api.calls()).toHaveLength(1);
    expect(api.seen.at(-1)?.body).toEqual({ code: "123456" });
});

test.each([
    [422, "validation_failed"],
    [429, "rate_limited"],
] as const)("AC58: a %s of the API becomes an AppError without its text", async (status, code) => {
    const api = useMockApi();
    const details = status === 422 ? [{ path: "code", code: "invalid" as const, message: "wrong" }] : undefined;
    api.failures.set("POST /hr/account/recovery-codes", { status, code, details });
    const { error } = await inRequest(renew);
    expect(error).toMatchObject({ status, code });
    expect((error as Error).message).not.toContain("internal text");
});
