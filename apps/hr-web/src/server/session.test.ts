import { company, group } from "@hris/web-core/active-context";
import { afterEach, expect, test, vi } from "vitest";
import { ACCOUNT, COMPANY } from "../../test/mock-api";
import { inRequest, useMockApi } from "../../test/request";
import {
    clearChallenge,
    clearSession,
    readActor,
    readChallenge,
    readCompanyChoice,
    readDevice,
    readToken,
    writeChallenge,
    writeCompanyChoice,
    writeDevice,
    writeSession,
} from "./session";

afterEach(() => vi.unstubAllGlobals());

const ATTRIBUTES = /; Path=\/;.*HttpOnly; Secure; SameSite=Lax/i;
const CHALLENGE = { challenge: "challenge-1", next: "setup", needs_password: true } as const;

/** The value that a browser sends back, from the real `Set-Cookie` line. */
const pair = (cookie: string) => cookie.split(";")[0] ?? "";

test("the session cookie is __Host-, HttpOnly, Secure, Lax, and ends with the session (FS02)", async () => {
    const write = () => writeSession("token-1", "2099-01-02T03:04:05Z");
    const [cookie] = (await inRequest(write, { cookie: "" })).cookies;
    expect(cookie).toMatch(/^__Host-hris-hr-session=token-1;/);
    expect(cookie).toMatch(ATTRIBUTES);
    expect(cookie).toContain("Expires=Fri, 02 Jan 2099 03:04:05 GMT");
    expect(cookie).not.toMatch(/Domain=/i);
    expect((await inRequest(readToken)).value).toBe("token-1");
    expect((await inRequest(clearSession)).cookies.join()).toMatch(/__Host-hris-hr-session=;.*Max-Age=0/i);
});

test("the challenge keeps three fields for 10 minutes and is read back through its schema (FS02)", async () => {
    const [cookie] = (await inRequest(() => writeChallenge(CHALLENGE), { cookie: "" })).cookies;
    expect(cookie).toMatch(/^__Host-hris-hr-challenge=/);
    expect(cookie).toMatch(ATTRIBUTES);
    expect(cookie).toContain("Max-Age=600");
    expect((await inRequest(readChallenge, { cookie: pair(cookie ?? "") })).value).toEqual(CHALLENGE);
    expect((await inRequest(clearChallenge)).cookies.join()).toContain("Max-Age=0");
});

test.each([
    "",
    "__Host-hris-hr-challenge=not-json",
    `__Host-hris-hr-challenge=${encodeURIComponent('{"challenge":"c","next":"session","needs_password":false}')}`,
    `__Host-hris-hr-challenge=${encodeURIComponent('{"challenge":"c","next":"code"}')}`,
])("a missing or broken challenge cookie is no challenge: %s", async (cookie) => {
    expect((await inRequest(readChallenge, { cookie })).value).toBeUndefined();
});

test("the device token stays 30 days (BR36)", async () => {
    const [cookie] = (await inRequest(() => writeDevice("device-1"), { cookie: "" })).cookies;
    expect(cookie).toMatch(/^__Host-hris-hr-device=device-1;/);
    expect(cookie).toMatch(ATTRIBUTES);
    expect(cookie).toContain(`Max-Age=${30 * 86400}`);
    expect((await inRequest(readDevice, { cookie: pair(cookie ?? "") })).value).toBe("device-1");
});

test("the last Company stays 180 days; another value is no choice (AC48)", async () => {
    const [cookie] = (await inRequest(() => writeCompanyChoice(COMPANY), { cookie: "" })).cookies;
    expect(cookie).toMatch(new RegExp(`^__Host-hris-hr-company=${COMPANY};`));
    expect(cookie).toMatch(ATTRIBUTES);
    expect(cookie).toContain(`Max-Age=${180 * 86400}`);
    const read = (value: string) => inRequest(readCompanyChoice, { cookie: `__Host-hris-hr-company=${value}` });
    expect((await read(COMPANY)).value).toBe(COMPANY);
    expect((await read("group")).value).toBe("group");
    expect((await read("../evil")).value).toBeUndefined();
});

const RIGHTS = {
    companyKeys: ["account:access"],
    companyReferences: ["company_role"],
    groupKeys: ["account_setup:access"],
    groupReferences: ["company", "group_role"],
};

test("the rights of a Company context are its keys and its open references (S27)", async () => {
    const api = useMockApi(RIGHTS);
    const { value } = await inRequest(() => readActor("request-1", company(COMPANY)));
    expect(value).toEqual({
        account: { id: ACCOUNT, name: "Sari Wulandari" },
        permissions: ["account:access"],
        references: ["company_role"],
    });
    expect(api.seen[0]?.headers.get("x-company-id")).toBe(COMPANY);
    expect(api.seen[0]?.headers.get("authorization")).toBe("Bearer token-1");
});

test("the rights of the Group mode are its own, and no Company header is sent", async () => {
    const api = useMockApi(RIGHTS);
    const { value } = await inRequest(() => readActor("request-1", group));
    expect(value).toMatchObject({
        permissions: ["account_setup:access"],
        references: ["company", "group_role"],
    });
    expect(api.seen[0]?.headers.has("x-company-id")).toBe(false);
});

test("without a context there is no key and no reference", async () => {
    useMockApi(RIGHTS);
    const { value } = await inRequest(() => readActor("request-1"));
    expect(value).toMatchObject({ permissions: [], references: [] });
});
