import type { components } from "@hris/api-client";
import { afterEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../test/request";
import { receiveSwitchFn, sendSwitchFn } from "./switch.functions";

afterEach(() => vi.unstubAllGlobals());

const STATE = "s".repeat(43);
const SESSION = "__Host-hris-hr-session=token-1";
const SWITCH = `__Host-hris-hr-switch=${STATE}`;
const BOTH = `${SESSION}; ${SWITCH}`;

const send = () => sendSwitchFn({ data: { state: STATE } });
const receive =
    (data = { key: "key-1", state: STATE }) =>
    () =>
        receiveSwitchFn({ data });
const challengeOf = (cookies: string[]) => {
    const line = cookies.find((cookie) => cookie.startsWith("__Host-hris-hr-challenge="));
    return line ? JSON.parse(decodeURIComponent(line.split(";")[0]?.split("=")[1] ?? "")) : undefined;
};
const removesState = (cookies: string[]) => cookies.some((c) => /^__Host-hris-hr-switch=;.*Max-Age=0/i.test(c));

test("send: without a session it is 401, and the API is not called (FQ04)", async () => {
    const api = useMockApi();
    const { error } = await inRequest(send, { cookie: "" });
    expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(api.seen).toHaveLength(0);
});

test("AB13: send makes one key and returns only the address of the other app", async () => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(send);
    expect(value).toEqual({ address: `http://localhost:3202/switch/receive#key-1.${STATE}` });
    expect(cookies).toEqual([]);
    expect(api.calls().map((call) => call.operation)).toEqual(["POST /hr/session/handoff"]);
    expect(api.calls()[0]?.headers.get("authorization")).toBe("Bearer token-1");
});

test.each([
    [401, "unauthenticated"],
    [403, "permission_denied"],
    [500, "internal"],
] as const)("send: the API answer %i is the AppError %s without a text of the API", async (status, code) => {
    useMockApi().failures.set("POST /hr/session/handoff", { status, code });
    const { error } = await inRequest(send);
    expect(error).toMatchObject({ status, code });
    expect(String((error as Error).message)).not.toContain("internal text of the API");
});

test("send: a state of the wrong form makes no key", async () => {
    const api = useMockApi();
    const { error } = await inRequest(() => sendSwitchFn({ data: { state: "a b#c" } }));
    expect(error).toBeDefined();
    expect(api.calls()).toHaveLength(0);
});

test("AB13, AB18: receive uses the key once, keeps the challenge in its cookie, and returns no token", async () => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(receive(), { cookie: SWITCH });
    expect(value).toEqual({ next: "code" });
    expect(api.seen.map((call) => [call.operation, call.body])).toEqual([["POST /auth/hr/handoff", { key: "key-1" }]]);
    expect(challengeOf(cookies)).toEqual({ challenge: "challenge-1", next: "code", needs_password: false });
    expect(removesState(cookies)).toBe(true);
});

const names = (cookies: string[]) => cookies.map((cookie) => cookie.split("=")[0]);
const sessionLines = (cookies: string[]) => cookies.filter((c) => c.startsWith("__Host-hris-hr-session="));

test("AB16: an old session ends at the API and in the browser before the challenge is kept", async () => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(receive(), { cookie: BOTH });
    expect(value).toEqual({ next: "code" });
    expect(api.seen.map((call) => call.operation)).toEqual(["POST /auth/hr/handoff", "POST /auth/sign-out"]);
    expect(api.seen[1]?.headers.get("authorization")).toBe("Bearer token-1");
    expect(sessionLines(cookies)).toEqual([expect.stringMatching(/^__Host-hris-hr-session=;.*Max-Age=0/i)]);
    expect(names(cookies).indexOf("__Host-hris-hr-session")).toBeLessThan(
        names(cookies).indexOf("__Host-hris-hr-challenge"),
    );
});

test.each([500, "throw"] as const)("AB16: a sign-out that fails (%s) still removes the cookie", async (failure) => {
    const api = useMockApi();
    api.failures.set("POST /auth/sign-out", failure === "throw" ? failure : { status: failure, code: "internal" });
    const log = vi.spyOn(console, "error").mockImplementation(() => {});
    const { value, cookies } = await inRequest(receive(), { cookie: BOTH });
    expect(value).toEqual({ next: "code" });
    expect(sessionLines(cookies)).toHaveLength(1);
    expect(challengeOf(cookies)).toBeDefined();
    // The API client logs a lost answer too.
    const lines = log.mock.calls.join();
    expect(lines).toContain("the older session did not end at the API");
    expect(lines).not.toContain("token-1");
    log.mockRestore();
});

test("AB16: a wrong state ends nobody's session", async () => {
    const api = useMockApi();
    const cookie = `${SESSION}; __Host-hris-hr-switch=${"t".repeat(43)}`;
    const { value, cookies } = await inRequest(receive(), { cookie });
    expect(value).toBeNull();
    expect(api.seen).toHaveLength(0);
    expect(sessionLines(cookies)).toEqual([]);
});

test("AB16: a refused key ends nobody's session", async () => {
    const api = useMockApi();
    api.failures.set("POST /auth/hr/handoff", { status: 401, code: "invalid_credentials" });
    const { cookies } = await inRequest(receive(), { cookie: BOTH });
    expect(api.seen.map((call) => call.operation)).toEqual(["POST /auth/hr/handoff"]);
    expect(sessionLines(cookies)).toEqual([]);
});

test.each([
    ["code", true],
    ["setup", true],
] as const)("AC50: the challenge %s keeps needs_password for the next page", async (next, needs_password) => {
    const step = { challenge: "challenge-2", next, needs_password } satisfies components["schemas"]["HRHandoffStep"];
    vi.stubGlobal("fetch", async () => Response.json(step));
    const { value, cookies } = await inRequest(receive(), { cookie: SWITCH });
    expect(value).toEqual({ next });
    expect(challengeOf(cookies)).toEqual(step);
});

test.each([
    ["no state in this browser", SESSION],
    ["the state of another browser", `__Host-hris-hr-switch=${"t".repeat(43)}`],
    ["a used state: its cookie is gone", "__Host-hris-hr-switch="],
])("AB15: %s: the API never sees the key", async (_, cookie) => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(receive(), { cookie });
    expect(value).toBeNull();
    expect(api.seen).toHaveLength(0);
    expect(challengeOf(cookies)).toBeUndefined();
    expect(removesState(cookies)).toBe(true);
});

test("AB15: a wrong key is refused, and the state is used up", async () => {
    const api = useMockApi();
    api.failures.set("POST /auth/hr/handoff", { status: 401, code: "invalid_credentials" });
    const { error, cookies } = await inRequest(receive(), { cookie: SWITCH });
    expect(error).toMatchObject({ status: 401, code: "invalid_credentials" });
    expect(removesState(cookies)).toBe(true);
    expect(challengeOf(cookies)).toBeUndefined();
    expect(JSON.stringify(error)).not.toContain("key-1");
    expect(JSON.stringify(error)).not.toContain(STATE);
});

test.each([
    { key: "", state: STATE },
    { key: "a.b", state: STATE },
    { key: "key-1", state: "x".repeat(101) },
])("AB15: a value of the wrong form %j makes no call", async (data) => {
    const api = useMockApi();
    const { error } = await inRequest(receive(data), { cookie: SWITCH });
    expect(error).toBeDefined();
    expect(api.seen).toHaveLength(0);
});
