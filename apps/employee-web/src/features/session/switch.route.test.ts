// The first step of the change (ADR 0023): the whole server of the app answers. Only `fetch` is a fake (FQ03).
import { afterEach, expect, test, vi } from "vitest";
import { useMockApi } from "../../../test/request";
import { loadServerFirst } from "../../../test/server";

loadServerFirst();
afterEach(() => vi.unstubAllGlobals());

async function open(path = "/switch") {
    const { default: server } = await import("@tanstack/react-start/server-entry");
    return server.fetch(new Request(`http://localhost:3202${path}`, { headers: { accept: "text/html" } }));
}
const stateOf = (response: Response) => response.headers.get("location")?.split("#")[1];

test("AB15: /switch keeps a new state in a cookie for 2 minutes and sends the same one to the HR app", async () => {
    const api = useMockApi();
    const response = await open();
    expect(response.status).toBe(303);
    const state = stateOf(response);
    expect(response.headers.get("location")).toBe(`http://localhost:3201/switch/send#${state}`);
    expect(state).toMatch(/^[A-Za-z0-9_-]{43}$/);
    const cookies = response.headers.getSetCookie();
    expect(cookies).toHaveLength(1); // it changes only this cookie
    expect(cookies[0]).toMatch(new RegExp(`^__Host-hris-employee-switch=${state};`));
    expect(cookies[0]).toMatch(/; Path=\/;.*HttpOnly; Secure; SameSite=Lax/i);
    expect(cookies[0]).toContain("Max-Age=120");
    expect(cookies[0]).not.toMatch(/Domain=/i);
    expect(response.headers.get("cache-control")).toBe("no-store");
    expect(api.seen).toHaveLength(0);
    expect(stateOf(await open())).not.toBe(state);
});

test("AB13: no part of the request chooses where /switch goes", async () => {
    useMockApi();
    const response = await open("/switch?redirect=https://evil.test&to=//evil.test");
    expect(response.headers.get("location")).toMatch(/^http:\/\/localhost:3201\/switch\/send#/);
});
