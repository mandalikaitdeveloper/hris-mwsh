import { afterEach, expect, test, vi } from "vitest";
import { ACCOUNT } from "../../test/mock-api";
import { inRequest, useMockApi } from "../../test/request";
import { clearSession, readActor, readSession, readToken, writeSession } from "./session";

afterEach(() => vi.unstubAllGlobals());

const ATTRIBUTES = /; Path=\/;.*HttpOnly; Secure; SameSite=Lax/i;

test("the session cookie is __Host-, HttpOnly, Secure, Lax, and ends at the idle end (FS02)", async () => {
    const write = () => writeSession("token-1", "2099-01-02T03:04:05Z");
    const [cookie] = (await inRequest(write, { cookie: "" })).cookies;
    expect(cookie).toMatch(/^__Host-hris-employee-session=token-1;/);
    expect(cookie).toMatch(ATTRIBUTES);
    expect(cookie).toContain("Expires=Fri, 02 Jan 2099 03:04:05 GMT");
    expect(cookie).not.toMatch(/Domain=/i);
    expect((await inRequest(readToken)).value).toBe("token-1");
    expect((await inRequest(clearSession)).cookies.join()).toMatch(/__Host-hris-employee-session=;.*Max-Age=0/i);
});

test("the cookie of the HR app opens no session here (ADR 0010)", async () => {
    expect((await inRequest(readToken, { cookie: "__Host-hris-hr-session=token-1" })).value).toBeUndefined();
});

test("each session answer writes the cookie again with its idle end (BR37)", async () => {
    const api = useMockApi({ idleEndsAt: "2099-03-04T05:06:07Z" });
    const { value, cookies } = await inRequest(() => readSession("request-1"));
    expect(value).toMatchObject({ company_name: "PT Contoh Satu", idle_ends_at: "2099-03-04T05:06:07Z" });
    expect(cookies).toHaveLength(1);
    expect(cookies[0]).toMatch(/^__Host-hris-employee-session=token-1;/);
    expect(cookies[0]).toMatch(ATTRIBUTES);
    expect(cookies[0]).toContain("Expires=Wed, 04 Mar 2099 05:06:07 GMT");
    expect(api.seen[0]?.headers.has("x-background-read")).toBe(false);
});

test("a background read carries its mark, so it moves no end (S31)", async () => {
    const api = useMockApi();
    await inRequest(() => readSession("request-1", true));
    expect(api.seen[0]?.headers.get("x-background-read")).toBe("true");
});

test("a refused session writes no cookie", async () => {
    useMockApi();
    const { error, cookies } = await inRequest(() => readSession("request-1"), {
        cookie: "__Host-hris-employee-session=dead",
    });
    expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(cookies).toHaveLength(0);
});

test("the actor is the Account, without a key: /me/* takes the person from the session (S05)", async () => {
    const api = useMockApi();
    const { value, cookies } = await inRequest(() => readActor("request-1"));
    expect(value).toEqual({ account: { id: ACCOUNT, name: "Budi Santoso" }, permissions: [], references: [] });
    expect(api.seen[0]?.headers.get("authorization")).toBe("Bearer token-1");
    expect(api.seen[0]?.headers.has("x-company-id")).toBe(false);
    expect(cookies).toHaveLength(1); // the guard renews the cookie too
});
