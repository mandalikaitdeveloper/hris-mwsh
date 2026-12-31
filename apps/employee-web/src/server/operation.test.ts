import { afterEach, expect, test, vi } from "vitest";
import { ACCOUNT } from "../../test/mock-api";
import { inRequest, useMockApi } from "../../test/request";
import { requireSession } from "./operation";

afterEach(() => vi.unstubAllGlobals());

test("no session is 401 and no API call (FS01)", async () => {
    const api = useMockApi();
    expect((await inRequest(requireSession, { cookie: "" })).error).toMatchObject({
        status: 401,
        code: "unauthenticated",
    });
    expect(api.seen).toHaveLength(0);
});

test("a dead session is 401 (FS01)", async () => {
    useMockApi();
    const cookie = "__Host-hris-employee-session=dead";
    expect((await inRequest(requireSession, { cookie })).error).toMatchObject({ status: 401 });
});

test("a live session gives the actor after one session read (FQ07)", async () => {
    const api = useMockApi();
    const { value } = await inRequest(requireSession);
    expect(value).toMatchObject({ actor: { account: { id: ACCOUNT } }, token: "token-1" });
    expect(api.seen.map(({ operation }) => operation)).toEqual(["GET /me/session"]);
});
