import { company, group } from "@hris/web-core/active-context";
import { afterEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../test/mock-api";
import { inRequest, useMockApi } from "../../test/request";
import { requireOperation } from "./operation";

afterEach(() => vi.unstubAllGlobals());

const call = () => requireOperation("POST /hr/accounts/{id}/access-link", company(COMPANY));

test("no session is 401 and no API call (FS01)", async () => {
    const api = useMockApi();
    expect((await inRequest(call, { cookie: "" })).error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(api.seen).toHaveLength(0);
});

test("a session without the key is 403 after the session read only (FS01)", async () => {
    const api = useMockApi();
    expect((await inRequest(call)).error).toMatchObject({ status: 403, code: "permission_denied" });
    expect(api.calls()).toHaveLength(0);
});

test("the key of the Company context passes, and the client sends that Company", async () => {
    useMockApi({ companyKeys: ["account:access"] });
    const { value } = await inRequest(call);
    expect(value).toMatchObject({ actor: { permissions: ["account:access"] }, token: "token-1" });
});

const IN_GROUP = { groupReferences: ["company"] };
const IN_COMPANY = { companyReferences: ["company_role"] };
/** The same references of the other mode open nothing (ADR 0008). */
const NOT_IN_GROUP = { companyReferences: ["company"] };
const NOT_IN_COMPANY = { groupReferences: ["company_role"] };

test.each([
    ["GET /hr/group/companies/options", group, IN_GROUP, NOT_IN_GROUP],
    ["GET /hr/organization/roles/options", company(COMPANY), IN_COMPANY, NOT_IN_COMPANY],
] as const)("an open reference opens its choice, only in its own mode: %s (S27)", async (name, context, own, other) => {
    const choose = () => requireOperation(name, context);
    useMockApi(own);
    expect((await inRequest(choose)).error).toBeUndefined();
    useMockApi(other);
    expect((await inRequest(choose)).error).toMatchObject({ status: 403 });
});

test("a Company that the Account may not use is 404", async () => {
    useMockApi({ companyKeys: ["account:access"] });
    const other = () => requireOperation("POST /hr/accounts/{id}/access-link", company(OTHER_COMPANY));
    expect((await inRequest(other)).error).toMatchObject({ status: 404, code: "not_found" });
});
