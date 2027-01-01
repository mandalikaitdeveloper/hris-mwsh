import { company, group } from "@hris/web-core/active-context";
import { afterEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { contextRightsFn } from "./context-rights.functions";

afterEach(() => vi.unstubAllGlobals());

const read = (context: ReturnType<typeof company>) => () => contextRightsFn({ data: { context } });
const KEYS = {
    companyKeys: ["company:read"],
    companyReferences: ["company_role"],
    groupKeys: ["company_setup:read"],
    groupReferences: ["company"],
};

test("the rights belong to the asked context, with one call that names the Company (FS01, FQ07)", async () => {
    const api = useMockApi(KEYS);
    expect((await inRequest(read(company(COMPANY)))).value).toEqual({
        permissions: ["company:read"],
        references: ["company_role"],
    });
    expect(api.seen.map(({ operation, headers }) => [operation, headers.get("x-company-id")])).toEqual([
        ["GET /hr/session", COMPANY],
    ]);
    expect((await inRequest(read(group))).value).toEqual({
        permissions: ["company_setup:read"],
        references: ["company"],
    });
});

test("a Company of somebody else is 404, without a word about it (DS-HR06)", async () => {
    useMockApi(KEYS);
    expect((await inRequest(read(company(OTHER_COMPANY)))).error).toMatchObject({ status: 404, code: "not_found" });
});

test("without a session: 401 and no API call (FQ04)", async () => {
    const api = useMockApi(KEYS);
    const { error } = await inRequest(read(company(COMPANY)), { cookie: "" });
    expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(api.seen).toHaveLength(0);
});
