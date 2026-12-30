import { company } from "@hris/web-core/active-context";
import { afterEach, describe, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { requireOperation } from "#/server/operation";
import { inRequest, useMockApi } from "../../../test/request";
import {
    createDivisionFn,
    deactivateDivisionFn,
    getDivisionFn,
    listDivisionsFn,
    updateDivisionFn,
} from "./division.functions";

const context = company(COMPANY);
const id = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1";
const search = { status: "active", sort: "name", dir: "asc" } as const;
const idempotencyKey = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb";
const list = () => listDivisionsFn({ data: { context, search } });
const create = () => createDivisionFn({ data: { context, body: { name: "Umum" } } });

const EVERY_FUNCTION = [
    ["list", list],
    ["detail", () => getDivisionFn({ data: { context, id } })],
    ["create", create],
    ["update", () => updateDivisionFn({ data: { context, id, body: { name: "Umum", version: 1 } } })],
    [
        "deactivate",
        () => deactivateDivisionFn({ data: { context, id, body: { reason: "x", version: 1 }, idempotencyKey } }),
    ],
] as const;

afterEach(() => vi.unstubAllGlobals());

describe.each(EVERY_FUNCTION)("%s", (_name, call) => {
    test("without a session: 401 and no API call (FQ04)", async () => {
        const api = useMockApi();
        const { error } = await inRequest<unknown>(call, { cookie: "" });
        expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
        expect(api.seen).toHaveLength(0);
    });

    test("without the key: 403 and no API call (FQ04)", async () => {
        const api = useMockApi({ permissions: [] });
        const { error } = await inRequest<unknown>(call);
        expect(error).toMatchObject({ status: 403, code: "permission_denied" });
        expect(api.calls()).toHaveLength(0);
    });
});

test("a server route has the same guard", async () => {
    useMockApi({ permissions: [] });
    const guard = () => requireOperation("GET /hr/divisions", context);
    expect((await inRequest(guard, { cookie: "" })).error).toMatchObject({ status: 401 });
    expect((await inRequest(guard)).error).toMatchObject({ status: 403 });
});

test("a list returns the named fields, with one API call that carries the Company (FD02, FQ07)", async () => {
    const api = useMockApi();
    const { value } = await inRequest(list);
    expect(value?.items[0]).toEqual({ id, name: "Operasional", status: "active", version: 1, employee_count: 1200 });
    expect(api.calls()).toHaveLength(1);
    const headers = api.calls()[0]!.headers;
    expect(headers.get("x-company-id")).toBe(COMPANY);
    expect(headers.get("authorization")).toBe("Bearer token-1");
});

test("only a read that nobody asked for carries the background mark, on every API call (S31)", async () => {
    const api = useMockApi();
    const marks = () => api.seen.map(({ headers }) => headers.get("x-background-read"));
    await inRequest(() => getDivisionFn({ data: { context, id } }));
    expect(marks()).toEqual([null, null]);
    api.seen.length = 0;
    await inRequest(() => getDivisionFn({ data: { context, id, background: true } }));
    expect(marks()).toEqual(["true", "true"]);
});

test("a descending sort reaches the API as one value (D05)", async () => {
    const api = useMockApi();
    const url = vi.fn();
    const handle = api.handle;
    vi.stubGlobal("fetch", (input: RequestInfo | URL, init?: RequestInit) => {
        url(new Request(input, init).url);
        return handle(input, init);
    });
    await inRequest(() => listDivisionsFn({ data: { context, search: { ...search, dir: "desc" } } }));
    expect(new URL(url.mock.lastCall![0]).searchParams.get("sort")).toBe("-name");
});

test("a Company of somebody else is 404 from the API", async () => {
    useMockApi();
    const { error } = await inRequest(() => listDivisionsFn({ data: { context: company(OTHER_COMPANY), search } }));
    expect(error).toMatchObject({ status: 404 });
});

test("field details and known codes reach the form; upstream text does not (FF06, FS06)", async () => {
    const api = useMockApi();
    const details = [{ path: "name", code: "invalid" as const, message: "maksimal 100 karakter" }];
    api.failures.set("POST /hr/divisions", { status: 422, code: "validation_failed", details });
    expect((await inRequest(create)).error).toMatchObject({
        status: 422,
        details,
    });
    api.failures.set("POST /hr/divisions", { status: 500, code: "internal" });
    expect((await inRequest(create)).error).toMatchObject({ message: "Terjadi kendala di sistem. Coba lagi." });
});

test("a repeated deactivation sends the same Idempotency-Key and applies once (FS10)", async () => {
    const api = useMockApi();
    const deactivate = EVERY_FUNCTION[4][1];
    api.failures.set("POST /hr/divisions/{id}/deactivate", "throw");
    vi.spyOn(console, "error").mockImplementation(() => {});
    expect((await inRequest(deactivate)).error).toMatchObject({ status: 500 });
    expect((await inRequest(deactivate)).value).toMatchObject({ status: "inactive", version: 2 });
    expect(api.calls().map(({ headers }) => headers.get("idempotency-key"))).toEqual([idempotencyKey, idempotencyKey]);
});
