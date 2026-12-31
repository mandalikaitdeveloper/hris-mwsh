import { ERROR_TEXT } from "@hris/web-core/messages";
import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { finishWithCodeFn, liveSessionFn, signInFn, signInStateFn, startOverFn } from "./sign-in.functions";

afterEach(() => vi.unstubAllGlobals());

const NO_COOKIE = { cookie: "" };
const CHALLENGE = "__Host-hris-hr-challenge";
const SESSION = "__Host-hris-hr-session";
const DEVICE = "__Host-hris-hr-device";

const challenge = (next: "code" | "setup" = "code", needs_password = false) =>
    `${CHALLENGE}=${encodeURIComponent(JSON.stringify({ challenge: "challenge-1", next, needs_password }))}`;

const signIn =
    (password = "rahasia") =>
    () =>
        signInFn({ data: { name: "sari", password } });
const totp = () => finishWithCodeFn({ data: { way: "totp", code: "123 456", trust_device: false } });

/** No answer of a server function holds a secret of the sign-in (AB18). */
const SECRETS = /token-1|challenge-1|device-1|device-2|AAAAA/;

test.each(["code", "setup"] as const)(
    "signIn with next %s keeps the challenge in its cookie and returns only next (AB18)",
    async (next) => {
        const api = useMockApi({ next });
        const { value, cookies } = await inRequest(signIn(), NO_COOKIE);
        expect(value).toEqual({ next });
        expect(JSON.stringify(value)).not.toMatch(SECRETS);
        expect(cookies.join()).toContain(`${CHALLENGE}=`);
        expect(decodeURIComponent(cookies.join())).toContain(
            `{"challenge":"challenge-1","next":"${next}","needs_password":false}`,
        );
        expect(cookies.join()).not.toContain(`${SESSION}=`);
        expect(api.calls()).toHaveLength(1);
        expect(api.seen[0]?.body).toEqual({ name: "sari", password: "rahasia" });
    },
);

test("signIn with a session writes the session cookie, removes the challenge, sends the device token (AB18)", async () => {
    const api = useMockApi({ next: "session" });
    const { value, cookies } = await inRequest(signIn(), { cookie: `${DEVICE}=device-1` });
    expect(value).toEqual({ next: "session" });
    expect(cookies.join()).toMatch(new RegExp(`${SESSION}=token-1;.*HttpOnly; Secure; SameSite=Lax`, "i"));
    expect(cookies.join()).toMatch(new RegExp(`${CHALLENGE}=;.*Max-Age=0`, "i"));
    expect(cookies.join()).not.toContain(`${DEVICE}=`); // the trust keeps its own 30 days (BR23)
    expect(api.seen[0]?.body).toEqual({ name: "sari", password: "rahasia", device_token: "device-1" });
});

test("AB16: an older session of this browser ends at the API before the new one is stored", async () => {
    const api = useMockApi({ next: "session" });
    await inRequest(signIn(), { cookie: `${SESSION}=old-token` });
    const signOut = api.seen.find(({ operation }) => operation === "POST /auth/sign-out");
    expect(signOut?.headers.get("authorization")).toBe("Bearer old-token");
});

test("AB16: a failed end of the older session does not stop the sign-in", async () => {
    const api = useMockApi({ next: "session" });
    api.failures.set("POST /auth/sign-out", "throw");
    const { value, cookies } = await inRequest(signIn(), { cookie: `${SESSION}=old-token` });
    expect(value).toEqual({ next: "session" });
    expect(cookies.join()).toContain(`${SESSION}=token-1`);
});

test("AC43: no role and a wrong password give the same text, and no cookie", async () => {
    const api = useMockApi();
    const wrong = await inRequest(signIn("salah"), NO_COOKIE);
    api.failures.set("POST /auth/hr/sign-in", { status: 401, code: "invalid_credentials" }); // no role
    const noRole = await inRequest(signIn(), NO_COOKIE);
    for (const { error, cookies } of [wrong, noRole]) {
        expect(error).toMatchObject({ status: 401, message: ERROR_TEXT.invalid_credentials });
        expect(cookies).toEqual([]);
    }
});

test.each([
    [{ status: 429, code: "rate_limited" } as const, { status: 429, code: "rate_limited" }],
    ["throw" as const, { status: 503, code: "unavailable" }],
])("signIn maps a failure %o", async (failure, expected) => {
    const api = useMockApi();
    api.failures.set("POST /auth/hr/sign-in", failure);
    const { error, cookies } = await inRequest(signIn(), NO_COOKIE);
    expect(error).toMatchObject(expected);
    expect(cookies).toEqual([]);
});

test("signIn refuses an empty name before any API call (FF05)", async () => {
    const api = useMockApi();
    const { error } = await inRequest(() => signInFn({ data: { name: " ", password: "x" } }), NO_COOKIE);
    expect(error).toBeDefined();
    expect(api.seen).toHaveLength(0);
});

test("a code finishes the sign-in: the session cookie comes, the challenge goes (AB18)", async () => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(totp, { cookie: challenge() });
    expect(value).toEqual({ next: "session" });
    expect(cookies.join()).toContain(`${SESSION}=token-1`);
    expect(cookies.join()).toMatch(new RegExp(`${CHALLENGE}=;.*Max-Age=0`, "i"));
    expect(api.calls()).toHaveLength(1);
    expect(api.seen[0]?.body).toEqual({ challenge: "challenge-1", code: "123456", trust_device: false });
});

test("a trusted code sends the device label and keeps the new device token (BR23, AB18)", async () => {
    const seen: unknown[] = [];
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        seen.push(await new Request(input, init).json());
        const ends = { expires_at: "2099-01-01T00:00:00Z", idle_ends_at: "2099-01-01T00:00:00Z" };
        return Response.json({ token: "token-1", device_token: "device-2", ...ends });
    });
    const call = () => finishWithCodeFn({ data: { way: "totp", code: "123456", trust_device: true } });
    const { value, cookies } = await inRequest(call, { cookie: `${challenge()}; ${DEVICE}=device-1` });
    expect(value).toEqual({ next: "session" });
    expect(cookies.join()).toContain(`${DEVICE}=device-2`);
    expect(seen[0]).toMatchObject({ trust_device: true, device_token: "device-1", device_label: "Peramban lain" });
});

test("a recovery code is sent as typed and trusts no device (AC7)", async () => {
    const api = useMockApi();
    const call = () => finishWithCodeFn({ data: { way: "recovery", code: "AAAAA-BBBBB-CCC00" } });
    await inRequest(call, { cookie: challenge("code", true) });
    expect(api.seen[0]?.body).toEqual({ challenge: "challenge-1", code: "AAAAA-BBBBB-CCC00" });
});

test("AC50: a needed password goes with the code", async () => {
    const api = useMockApi();
    const call = () =>
        finishWithCodeFn({ data: { way: "totp", code: "123456", password: "rahasia", trust_device: false } });
    await inRequest(call, { cookie: challenge("code", true) });
    expect(api.seen[0]?.body).toMatchObject({ code: "123456", password: "rahasia" });
});

test("the password alone goes with the device token (AC32)", async () => {
    const api = useMockApi();
    const call = () => finishWithCodeFn({ data: { way: "password", password: "rahasia" } });
    await inRequest(call, { cookie: `${challenge("code", true)}; ${DEVICE}=device-1` });
    expect(api.seen[0]?.body).toEqual({ challenge: "challenge-1", password: "rahasia", device_token: "device-1" });
});

test("a code ends an older session of this browser first (AB16)", async () => {
    const api = useMockApi();
    await inRequest(totp, { cookie: `${challenge()}; ${SESSION}=old-token` });
    const operations = api.seen.map(({ operation }) => operation);
    expect(operations).toEqual(["POST /auth/hr/sign-in/code", "POST /auth/sign-out"]);
    expect(api.seen[1]?.headers.get("authorization")).toBe("Bearer old-token");
});

test("a dead challenge asks for a new start and calls nothing", async () => {
    const api = useMockApi();
    const { value } = await inRequest(totp, NO_COOKIE);
    expect(value).toEqual({ next: "restart" });
    expect(api.seen).toHaveLength(0);
});

test.each([
    [{ status: 401, code: "invalid_credentials" } as const, { status: 401, code: "invalid_credentials" }],
    [{ status: 429, code: "rate_limited" } as const, { status: 429, code: "rate_limited" }],
    ["throw" as const, { status: 503, code: "unavailable" }],
])("a code maps a failure %o and keeps the challenge", async (failure, expected) => {
    const api = useMockApi();
    api.failures.set("POST /auth/hr/sign-in/code", failure);
    const { error, cookies } = await inRequest(totp, { cookie: challenge() });
    expect(error).toMatchObject(expected);
    expect(cookies).toEqual([]);
});

test.each([
    ["totp", "12345"],
    ["recovery", "123456"],
] as const)("a %s code of the wrong form calls nothing (FF05)", async (way, code) => {
    const api = useMockApi();
    const call = () => finishWithCodeFn({ data: { way, code, trust_device: false } });
    expect((await inRequest(call, { cookie: challenge() })).error).toBeDefined();
    expect(api.seen).toHaveLength(0);
});

test("startOver removes the started sign-in and calls nothing", async () => {
    const api = useMockApi();
    const { cookies } = await inRequest(startOverFn, { cookie: challenge() });
    expect(cookies.join()).toMatch(new RegExp(`${CHALLENGE}=;.*Max-Age=0`, "i"));
    expect(api.seen).toHaveLength(0);
});

test("the page learns next, needs_password, and whether a device exists, never a secret (AC50, AB18)", async () => {
    useMockApi();
    const cookie = `${challenge("setup", true)}; ${DEVICE}=device-1`;
    const { value } = await inRequest(signInStateFn, { cookie });
    expect(value).toEqual({ next: "setup", needs_password: true, has_device: true });
    expect((await inRequest(signInStateFn, { cookie: challenge() })).value).toMatchObject({ has_device: false });
    expect((await inRequest(signInStateFn, NO_COOKIE)).value).toBeNull();
});

test("AC42: a live session says so, without one nothing is asked", async () => {
    const api = useMockApi();
    expect((await inRequest(liveSessionFn)).value).toBe(true);
    api.seen.length = 0;
    expect((await inRequest(liveSessionFn, NO_COOKIE)).value).toBe(false);
    expect(api.seen).toHaveLength(0);
});

test("AC35: a dead cookie is removed and the page stays", async () => {
    useMockApi();
    const { value, cookies } = await inRequest(liveSessionFn, { cookie: `${SESSION}=old-token` });
    expect(value).toBe(false);
    expect(cookies.join()).toMatch(new RegExp(`${SESSION}=;.*Max-Age=0`, "i"));
});

test("a defect of the API at the guard is an error, not a signed-out page", async () => {
    useMockApi().failures.set("GET /hr/session", { status: 500, code: "internal" });
    const { error, cookies } = await inRequest(liveSessionFn);
    expect(error).toMatchObject({ status: 500 });
    expect(cookies).toEqual([]);
});
