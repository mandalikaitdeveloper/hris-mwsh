import { type ActiveContext, group } from "@hris/web-core/active-context";
import { afterEach, describe, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY, UPLOAD } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import {
    activateCompanyFn,
    addCompanyFn,
    changeCompanyFn,
    changeGroupProfileFn,
    changeOwnCompanyFn,
    completeLogoFn,
    completeOwnLogoFn,
    deactivateCompanyFn,
    exportCompaniesFn,
    getCompanyFn,
    getGroupProfileFn,
    getGroupSetupFn,
    getOwnCompanyFn,
    listCompaniesFn,
    printCompaniesFn,
    removeLogoFn,
    removeOwnLogoFn,
    startLogoFn,
    startOwnLogoFn,
} from "./company.functions";
import type { CompanyReport } from "./company.schema";

afterEach(() => vi.unstubAllGlobals());

const id = COMPANY;
const inCompany = (companyId: string) => ({ kind: "company" as const, companyId });
const own = inCompany(COMPANY);
type Own = typeof own;
type Group = { kind: "group" };
const profile = { name: "PT Contoh Satu", address: "", phone: "", email: "" };
const form = { ...profile, code: "PTA" };
const file = { content_type: "image/png" as const, size: 3 };
const upload_id = UPLOAD.id;

const list = (context: ActiveContext = group) =>
    listCompaniesFn({ data: { context, search: { page: 1, limit: 20, sort: "name" } } });
const add = (context: ActiveContext = group) => addCompanyFn({ data: { context, body: form } });

const report = { sort: "code", status: "active", ids: [id], columns: ["code", "name"] } satisfies CompanyReport;
type GroupCall = (context?: ActiveContext) => Promise<unknown>;
const csv: GroupCall = (context = group) => exportCompaniesFn({ data: { context: context as Group, report } }); // reason: a caller can send any context
const print: GroupCall = (context = group) => printCompaniesFn({ data: { context: context as Group, report } }); // reason: the same

/** Each function with the operation that it calls, and with the context that it refuses. */
const EVERY_FUNCTION = [
    ["list", "GET /hr/group/companies", list, own],
    ["CSV", "POST /hr/group/companies/export", csv, own],
    ["print", "POST /hr/group/companies/print", print, own],
    [
        "detail",
        "GET /hr/group/companies/{company_id}",
        (context = group) => getCompanyFn({ data: { context, id } }),
        own,
    ],
    ["add", "POST /hr/group/companies", add, own],
    [
        "setup",
        "GET /hr/group/setup",
        (context: ActiveContext = group) => getGroupSetupFn({ data: { context: context as Group } }), // reason: a caller can send any context
        own,
    ],
    [
        "name of the Group",
        "GET /hr/group/profile",
        (context: ActiveContext = group) => getGroupProfileFn({ data: { context: context as Group } }), // reason: the same
        own,
    ],
    [
        "change of the name of the Group",
        "PUT /hr/group/profile",
        (context: ActiveContext = group) =>
            changeGroupProfileFn({ data: { context: context as Group, body: { name: "Grup Contoh", version: 0 } } }), // reason: the same
        own,
    ],
    [
        "change",
        "PATCH /hr/group/companies/{company_id}",
        (context = group) => changeCompanyFn({ data: { context, id, body: { ...form, version: 3 } } }),
        own,
    ],
    [
        "deactivate",
        "POST /hr/group/companies/{company_id}/deactivate",
        (context = group) => deactivateCompanyFn({ data: { context, id, body: { reason: "other", version: 3 } } }),
        own,
    ],
    [
        "activate",
        "POST /hr/group/companies/{company_id}/activate",
        (context = group) => activateCompanyFn({ data: { context, id, body: { reason: "other", version: 3 } } }),
        own,
    ],
    [
        "own profile",
        "GET /hr/company",
        (context: ActiveContext = own) => getOwnCompanyFn({ data: { context: context as Own } }),
        group,
    ], // reason: a caller can send any context
    [
        "change of the own profile",
        "PATCH /hr/company",
        (context: ActiveContext = own) =>
            changeOwnCompanyFn({ data: { context: context as Own, body: { ...profile, version: 3 } } }), // reason: the same
        group,
    ],
    [
        "start of a logo",
        "POST /hr/group/companies/{company_id}/logo/uploads",
        (context = group) => startLogoFn({ data: { context, id, body: file } }),
        own,
    ],
    [
        "completion of a logo",
        "POST /hr/group/companies/{company_id}/logo/uploads/{upload_id}/complete",
        (context = group) => completeLogoFn({ data: { context, id, upload_id } }),
        own,
    ],
    [
        "removal of a logo",
        "DELETE /hr/group/companies/{company_id}/logo",
        (context = group) => removeLogoFn({ data: { context, id } }),
        own,
    ],
    [
        "start of the own logo",
        "POST /hr/company/logo/uploads",
        (context: ActiveContext = own) => startOwnLogoFn({ data: { context: context as Own, body: file } }), // reason: the same
        group,
    ],
    [
        "completion of the own logo",
        "POST /hr/company/logo/uploads/{upload_id}/complete",
        (context: ActiveContext = own) => completeOwnLogoFn({ data: { context: context as Own, upload_id } }), // reason: the same
        group,
    ],
    [
        "removal of the own logo",
        "DELETE /hr/company/logo",
        (context: ActiveContext = own) => removeOwnLogoFn({ data: { context: context as Own } }), // reason: the same
        group,
    ],
] satisfies [string, string, (context?: ActiveContext) => Promise<unknown>, ActiveContext][];

/** All rights of both modes. */
const ALL = {
    groupKeys: ["company_setup:read", "company_setup:write", "company_setup:change_status", "company_setup:export"],
    companyKeys: ["company:read", "company:write"],
};

describe.each(EVERY_FUNCTION)("%s", (_name, operation, call, foreign) => {
    test("without a session: 401 and no API call (FQ04)", async () => {
        const api = useMockApi(ALL);
        const { error } = await inRequest<unknown>(() => call(), { cookie: "" });
        expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
        expect(api.seen).toHaveLength(0);
    });

    test("without the right: 403 and no API call (FQ04)", async () => {
        const api = useMockApi();
        const { error } = await inRequest<unknown>(() => call());
        expect(error).toMatchObject({ status: 403, code: "permission_denied" });
        expect(api.calls()).toHaveLength(0);
    });

    test("the rights of the other mode do not open it (ADR 0008)", async () => {
        const api = useMockApi(ALL);
        const { error } = await inRequest<unknown>(() => call(foreign));
        expect(error).toMatchObject({ status: 403 });
        expect(api.calls()).toHaveLength(0);
    });

    test("with the right: one call of its operation (FQ07)", async () => {
        const api = useMockApi(ALL);
        const { error } = await inRequest<unknown>(() => call());
        expect(error).toBeUndefined();
        expect(api.calls().map((seen) => seen.operation)).toEqual([operation]);
        expect(api.calls()[0]?.headers.get("x-company-id")).toBe(operation.includes("/group/") ? null : COMPANY);
    });
});

test("the list sends its URL state and returns the named fields (FD02, FU06)", async () => {
    const api = useMockApi(ALL);
    const search = { q: "pt", status: "active", page: 2, limit: 50, sort: "-code" } as const;
    const { value } = await inRequest(() => listCompaniesFn({ data: { context: group, search } }));
    expect(value).toEqual({
        items: [{ id, code: "PTA", name: "PT Contoh Satu", logo_url: null, status: "active" }],
        total: 1,
    });
    expect(Object.fromEntries(new URLSearchParams(api.calls()[0]?.search))).toEqual({
        q: "pt",
        status: "active",
        page: "2",
        limit: "50",
        sort: "-code",
    });
});

test("a report sends its filter, its ids, and its columns (AC13, FD02)", async () => {
    const api = useMockApi(ALL);
    const { value } = await inRequest(() => print());
    expect(api.calls()[0]?.body).toEqual(report);
    expect(value).toEqual({
        columns: [{ key: "code", label: "Kode" }],
        rows: [["PTA"]],
        total: 1,
        printed_at: "2027-01-02T01:30:00Z",
    });
});

test("the summary names Companies only, in one call (T19, FD02, FQ07)", async () => {
    const api = useMockApi(ALL);
    const { value } = await inRequest(() => getGroupSetupFn({ data: { context: { kind: "group" } } }));
    expect(value).toEqual({
        group_name: "Grup Contoh",
        active_companies: 1,
        without_structure: [{ id, name: "PT Contoh Satu" }],
        without_people: [],
        without_locations: [{ id, name: "PT Contoh Satu" }],
    });
    expect(api.calls()).toHaveLength(1);
});

test("a record returns the named fields only (FD02)", async () => {
    useMockApi(ALL);
    const { value } = await inRequest(() => getCompanyFn({ data: { context: group, id } }));
    expect(Object.keys(value ?? {}).sort()).toEqual([
        "address",
        "code",
        "email",
        "id",
        "logo_url",
        "name",
        "phone",
        "status",
        "version",
    ]);
});

test("the start gives the browser the transfer only, and sends the kind and the size only (FD02, ADR 0024)", async () => {
    const api = useMockApi(ALL);
    const body = { ...file, name: "Logo PT Contoh.png" };
    const { value } = await inRequest(() => startLogoFn({ data: { context: group, id, body } }));
    expect(value).toEqual({ id: UPLOAD.id, url: UPLOAD.url, headers: UPLOAD.headers });
    expect(api.calls()[0]?.body).toEqual(file);
});

test.each([
    ["another kind", { content_type: "image/svg+xml", size: 3 }],
    ["no size", { content_type: "image/png", size: 0 }],
])("a start with %s never reaches the API (FF05)", async (_name, body) => {
    const api = useMockApi(ALL);
    // reason: a call by hand, with a body that the type refuses
    const byHand = startLogoFn as (input: { data: object }) => Promise<unknown>;
    expect((await inRequest(() => byHand({ data: { context: group, id, body } }))).error).toBeDefined();
    expect(api.calls()).toHaveLength(0);
});

test("the own profile never sends a code or a status, also when a caller adds them (BR3, AC3, FS09)", async () => {
    const api = useMockApi(ALL);
    const body = { ...profile, version: 3, code: "NEW", status: "inactive" };
    await inRequest(() => changeOwnCompanyFn({ data: { context: own, body } }));
    expect(api.calls()[0]?.body).toEqual({ ...profile, version: 3 });
});

test("only the watch of an open form carries the background mark (S31, FD11)", async () => {
    const api = useMockApi(ALL);
    await inRequest(() => getCompanyFn({ data: { context: group, id } }));
    await inRequest(() => getCompanyFn({ data: { context: group, id, background: true } }));
    await inRequest(() => getOwnCompanyFn({ data: { context: own, background: true } }));
    expect(api.calls().map(({ headers }) => headers.get("x-background-read"))).toEqual([null, "true", "true"]);
});

test("a Company of somebody else is 404 (AC4)", async () => {
    useMockApi(ALL);
    const context = inCompany(OTHER_COMPANY);
    const { error } = await inRequest(() => getOwnCompanyFn({ data: { context } }));
    expect(error).toMatchObject({ status: 404 });
});

test("a taken code reaches its field; a text of a defect does not reach the page (AC2, FF06, FS06)", async () => {
    const api = useMockApi(ALL);
    const details = [{ path: "code", code: "taken" as const, message: "Kode ini sudah dipakai." }];
    api.failures.set("POST /hr/group/companies", { status: 409, code: "code_taken", details });
    expect((await inRequest(() => add())).error).toMatchObject({ status: 409, code: "code_taken", details });
    api.failures.set("POST /hr/group/companies", { status: 500, code: "internal" });
    expect((await inRequest(() => add())).error).toMatchObject({ message: "Terjadi kendala di sistem. Coba lagi." });
});
