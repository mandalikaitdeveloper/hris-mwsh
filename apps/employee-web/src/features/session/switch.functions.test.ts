import { afterEach, expect, test, vi } from "vitest";
import { IDLE_END } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { receiveSwitchFn, sendSwitchFn } from "./switch.functions";

afterEach(() => vi.unstubAllGlobals());

const STATE = "s".repeat(43);

/** One line, with the request id and nothing else: no token and no cause (FS11). */
function expectOlderSessionWarning(warn: { mock: { calls: unknown[][] } }) {
    expect(warn.mock.calls).toHaveLength(1);
    const line = JSON.parse(String(warn.mock.calls[0]?.[0])) as Record<string, unknown>;
    expect(line.message).toBe("the older session did not end at the API");
    expect(Object.keys(line).sort()).toEqual(["level", "message", "requestId", "time"]);
}
const NAME = "__Host-hris-employee-session";
const SESSION = `${NAME}=token-1`;
/** A session of another person, older than the change. */
const OLDER = `${NAME}=old-token`;
const SWITCH = `__Host-hris-employee-switch=${STATE}`;

const send = () => sendSwitchFn({ data: { state: STATE } });
const receive =
    (data = { key: "key-1", state: STATE }) =>
    () =>
        receiveSwitchFn({ data });
const sessionLines = (cookies: string[]) => cookies.filter((c) => c.startsWith(`${NAME}=`));
const removesState = (cookies: string[]) => cookies.some((c) => /^__Host-hris-employee-switch=;.*Max-Age=0/i.test(c));
const NEW_SESSION = new RegExp(`^${NAME}=token-1;.*HttpOnly; Secure; SameSite=Lax`, "i");

test("send: without a session it is 401, and the API is not called (FQ04)", async () => {
    const api = useMockApi();
    const { error } = await inRequest(send, { cookie: "" });
    expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(api.seen).toHaveLength(0);
});

test("AB13: send makes one key and returns only the address of the HR app", async () => {
    const api = useMockApi();
    const { value } = await inRequest(send, { cookie: SESSION });
    expect(value).toEqual({ address: `http://localhost:3201/switch/receive#key-1.${STATE}` });
    expect(api.calls().map((call) => call.operation)).toEqual(["POST /me/session/handoff"]);
    expect(api.calls()[0]?.headers.get("authorization")).toBe("Bearer token-1");
});

test.each([
    [401, "unauthenticated"],
    [403, "permission_denied"],
    [500, "internal"],
] as const)("send: the API answer %i is the AppError %s without a text of the API", async (status, code) => {
    useMockApi().failures.set("POST /me/session/handoff", { status, code });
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

test("AB13, AB18: receive uses the key once, writes the session cookie, and returns no token", async () => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(receive(), { cookie: SWITCH });
    expect(value).toEqual({ signedIn: true });
    expect(api.seen.map((call) => [call.operation, call.body])).toEqual([
        ["POST /auth/employee/handoff", { key: "key-1" }],
    ]);
    expect(sessionLines(cookies)).toEqual([expect.stringMatching(NEW_SESSION)]);
    expect(sessionLines(cookies)[0]).toContain(`Expires=${new Date(IDLE_END).toUTCString()}`);
    expect(removesState(cookies)).toBe(true);
});

test("AB16: an older session ends at the API before the new cookie is written", async () => {
    const api = useMockApi();
    const { cookies } = await inRequest(receive(), { cookie: `${OLDER}; ${SWITCH}` });
    expect(api.seen.map((call) => call.operation)).toEqual(["POST /auth/employee/handoff", "POST /auth/sign-out"]);
    expect(api.seen[1]?.headers.get("authorization")).toBe("Bearer old-token");
    expect(sessionLines(cookies)).toEqual([expect.stringMatching(NEW_SESSION)]);
});

test.each([500, "throw"] as const)("AB16: a sign-out that fails (%s) does not stop the change", async (failure) => {
    const api = useMockApi();
    api.failures.set("POST /auth/sign-out", failure === "throw" ? failure : { status: failure, code: "internal" });
    const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
    const { value, cookies } = await inRequest(receive(), { cookie: `${OLDER}; ${SWITCH}` });
    expect(value).toEqual({ signedIn: true });
    expect(sessionLines(cookies)).toEqual([expect.stringMatching(NEW_SESSION)]);
    expectOlderSessionWarning(warn);
    warn.mockRestore();
});

test("AB16: a wrong state ends nobody's session", async () => {
    const api = useMockApi();
    const cookie = `${OLDER}; __Host-hris-employee-switch=${"t".repeat(43)}`;
    const { value, cookies } = await inRequest(receive(), { cookie });
    expect(value).toBeNull();
    expect(api.seen).toHaveLength(0);
    expect(sessionLines(cookies)).toEqual([]);
});

test("AB16: a refused key ends nobody's session", async () => {
    const api = useMockApi();
    api.failures.set("POST /auth/employee/handoff", { status: 401, code: "invalid_credentials" });
    const { cookies } = await inRequest(receive(), { cookie: `${OLDER}; ${SWITCH}` });
    expect(api.seen.map((call) => call.operation)).toEqual(["POST /auth/employee/handoff"]);
    expect(sessionLines(cookies)).toEqual([]);
});

test.each([
    ["no state in this browser", SESSION],
    ["the state of another browser", `__Host-hris-employee-switch=${"t".repeat(43)}`],
    ["a used state: its cookie is gone", "__Host-hris-employee-switch="],
])("AB15: %s: the API never sees the key", async (_, cookie) => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(receive(), { cookie });
    expect(value).toBeNull();
    expect(api.seen).toHaveLength(0);
    expect(sessionLines(cookies)).toEqual([]);
    expect(removesState(cookies)).toBe(true);
});

test("AB15: a wrong key is refused, the state is used up, and the error holds neither value", async () => {
    const api = useMockApi();
    api.failures.set("POST /auth/employee/handoff", { status: 401, code: "invalid_credentials" });
    const { error, cookies } = await inRequest(receive(), { cookie: SWITCH });
    expect(error).toMatchObject({ status: 401, code: "invalid_credentials" });
    expect(removesState(cookies)).toBe(true);
    expect(sessionLines(cookies)).toEqual([]);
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
