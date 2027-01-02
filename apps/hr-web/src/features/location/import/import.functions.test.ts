import { type Operation, operations } from "@hris/api-client";
import { company, group } from "@hris/web-core/active-context";
import { afterEach, describe, expect, test, vi } from "vitest";
import { refusesBody } from "#/start";
import { COMPANY } from "../../../../test/mock-api";
import { inRequest, useMockApi } from "../../../../test/request";
import { refusal } from "../../organization/fake-api";
import {
    answerImports,
    COLUMN,
    companyEntry,
    groupImportBase,
    IMPORT,
    importOf,
    ownImportBase,
    wrongRow,
} from "./fake-api";
import { uploadGroupImportFn, uploadImportFn } from "./import.functions";
import { importCalls } from "./import.mode";

afterEach(() => vi.unstubAllGlobals());

const own = importCalls(company(COMPANY));
const prepared = importCalls(group);
const KEYS = { companyKeys: ["location:read", "location:import"], groupKeys: ["location_setup:import"] };
const CSV = "﻿Kode;Nama\r\nJKT-01;Outlet Contoh\r\n";
const file = (text = CSV) => new File([text], "Data Rahasia Budi.csv", { type: "text/csv" });

type Case = [
    name: string,
    call: () => Promise<unknown>,
    operation: string,
    answer: { status: number; body?: unknown; csv?: string },
];
const inMode = (calls: typeof own, base: string): Case[] => [
    ["columns", () => calls.columns(), `GET ${base}/columns`, { status: 200, body: { items: [COLUMN] } }],
    ["template", () => calls.template(), `GET ${base}/template`, { status: 200, csv: CSV }],
    ["upload", () => calls.upload(file()), `POST ${base}`, { status: 201, body: importOf() }],
    ["status", () => calls.read(IMPORT), `GET ${base}/${IMPORT}`, { status: 200, body: importOf() }],
    ["start", () => calls.start(IMPORT, "update"), `POST ${base}/${IMPORT}/start`, { status: 202, body: importOf() }],
    ["rows", () => calls.rows(IMPORT), `GET ${base}/${IMPORT}/rows`, { status: 200, csv: CSV }],
];
const EVERY_FUNCTION: [mode: "company" | "group", ...Case][] = [
    ...inMode(own, ownImportBase).map((one): [mode: "company", ...Case] => ["company", ...one]),
    ...inMode(prepared, groupImportBase).map((one): [mode: "group", ...Case] => ["group", ...one]),
];
const contractName = (call: string) => call.replace(IMPORT, "{import_id}") as Operation; // reason: checked below

describe.each(EVERY_FUNCTION)("%s mode: %s", (mode, _name, call, operation, answer) => {
    test("without a session: 401 and no API call (FQ04)", async () => {
        const api = useMockApi(KEYS);
        const { error } = await inRequest<unknown>(call, { cookie: "" });
        expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
        expect(api.seen).toHaveLength(0);
    });

    test("with the rights of the other mode only: 403 and no API call (FS01)", async () => {
        const other = mode === "company" ? { groupKeys: KEYS.groupKeys } : { companyKeys: KEYS.companyKeys };
        const api = useMockApi(other);
        const { error } = await inRequest<unknown>(call);
        expect(error).toMatchObject({ status: 403, code: "permission_denied" });
        expect(api.calls()).toHaveLength(0);
    });

    test("with every right except the one of its operation: 403 and no API call (FS12)", async () => {
        const name = contractName(operation);
        expect(Object.keys(operations)).toContain(name);
        const gates: Record<string, object> = operations;
        const gate = gates[name] as object;
        gates[name] = { permission: "test:only-this-operation" };
        try {
            const { calls } = answerImports(useMockApi(KEYS), { [operation]: answer });
            const { error } = await inRequest<unknown>(call);
            expect(error).toMatchObject({ status: 403, code: "permission_denied" });
            expect(calls).toHaveLength(0);
        } finally {
            gates[name] = gate;
        }
    });

    test("one API call; only the Company mode sends the Company header (FQ07)", async () => {
        const { calls } = answerImports(useMockApi(KEYS), { [operation]: answer });
        const { error } = await inRequest<unknown>(call);
        expect(error).toBeUndefined();
        expect(calls.map((one) => [one.operation, one.companyId])).toEqual([
            [operation, mode === "company" ? COMPANY : null],
        ]);
    });

    test.each([
        [404, "not_found"],
        [409, "invalid_state"],
        [422, "validation_failed"],
        [500, "internal"],
    ] as const)("the API answers %i: the mapped error, without its text (FD03, FS06)", async (status, code) => {
        answerImports(useMockApi(KEYS), { [operation]: { status, body: refusal(code) } });
        const { error } = await inRequest<unknown>(call);
        expect(error).toMatchObject({ status, code });
        expect(String((error as Error).message)).not.toContain("internal text of the API");
    });
});

describe.each([
    ["company", own, ownImportBase],
    ["group", prepared, groupImportBase],
] as const)("%s mode: the upload", (_mode, calls, base) => {
    test("passes the bytes as the field `file` of a multipart body, without the name of the file (ADR 0030, FS11)", async () => {
        const { calls: sent } = answerImports(useMockApi(KEYS), {
            [`POST ${base}`]: { status: 201, body: importOf() },
        });
        const { error } = await inRequest(() => calls.upload(file()));
        expect(error).toBeUndefined();
        expect(sent[0]?.type).toMatch(/^multipart\/form-data/);
        expect(sent[0]?.body).toEqual(["file"]);
        expect(sent[0]?.file).toEqual({ name: "impor.csv", text: CSV.slice(1) });
    });

    test("one byte above 1 MB is 413 and reaches no API (S06)", async () => {
        const api = useMockApi(KEYS);
        const { error } = await inRequest(() => calls.upload(file("a".repeat(1024 * 1024 + 1))));
        expect(error).toMatchObject({ status: 413, code: "payload_too_large" });
        expect(api.calls()).toHaveLength(0);
    });

    test.each([
        [413, "payload_too_large"],
        [429, "rate_limited"],
    ] as const)("the API answers %i: the mapped error", async (status, code) => {
        answerImports(useMockApi(KEYS), { [`POST ${base}`]: { status, body: refusal(code) } });
        const { error } = await inRequest(() => calls.upload(file()));
        expect(error).toMatchObject({ status, code });
    });
});

test("a 422 of a file keeps the detail code and the path (ui.md → Wrong file)", async () => {
    const details = [{ path: "Kecamatan", code: "column_missing" as const, message: "x" }];
    answerImports(useMockApi(KEYS), {
        [`POST ${ownImportBase}`]: { status: 422, body: refusal("validation_failed", details) },
    });
    const { error } = await inRequest(() => own.upload(file()));
    expect(error).toMatchObject({ details: [{ path: "Kecamatan", code: "column_missing" }] });
});

test("the status returns the named fields only (FD02)", async () => {
    const extra = {
        ...importOf({ rejected_rows: [{ ...wrongRow(2), secret: "x" } as never], ignored_columns: ["PIC"] }),
        companies: [{ ...companyEntry(), secret: "x" }],
        secret: "x",
    };
    answerImports(useMockApi(KEYS), { [`GET ${ownImportBase}/${IMPORT}`]: { status: 200, body: extra } });
    expect((await inRequest(() => own.read(IMPORT))).value).toEqual(
        importOf({ rejected_rows: [wrongRow(2)], ignored_columns: ["PIC"] }),
    );
});

test("the start sends the choice in its body", async () => {
    const { calls } = answerImports(useMockApi(KEYS), {
        [`POST ${groupImportBase}/${IMPORT}/start`]: { status: 202, body: importOf() },
    });
    await inRequest(() => prepared.start(IMPORT, "skip"));
    expect(calls[0]?.body).toEqual({ existing: "skip" });
});

test.each([
    ["template", () => own.template()],
    ["rows", () => own.rows(IMPORT)],
])(
    "the download of the %s is a file with the bytes of the API, and no header of the API (FA10)",
    async (kind, call) => {
        const path = kind === "template" ? `${ownImportBase}/template` : `${ownImportBase}/${IMPORT}/rows`;
        answerImports(useMockApi(KEYS), { [`GET ${path}`]: { status: 200, csv: CSV } });
        const value = (await inRequest(call)).value as Response;
        expect(Object.fromEntries(value.headers)).toEqual({
            "content-type": "text/csv; charset=utf-8",
            "content-disposition": "attachment",
        });
        expect([...new Uint8Array(await value.arrayBuffer())]).toEqual([...new TextEncoder().encode(CSV)]);
    },
);

test.each([
    ["a bad id", () => own.read("x")],
    ["a bad choice", () => own.start(IMPORT, "all" as never)],
])("%s never reaches the API (FF05)", async (_name, call) => {
    const api = useMockApi(KEYS);
    expect((await inRequest<unknown>(call)).error).toBeDefined();
    expect(api.calls()).toHaveLength(0);
});

test("the Group upload refuses a Company context, and the reverse (ADR 0008)", async () => {
    const api = useMockApi(KEYS);
    for (const [fn, context] of [
        [uploadGroupImportFn, company(COMPANY)],
        [uploadImportFn, group],
    ] as const) {
        const form = new FormData();
        form.set("context", JSON.stringify(context));
        form.set("file", file());
        expect((await inRequest(() => fn({ data: form }))).error).toBeDefined();
    }
    expect(api.calls()).toHaveLength(0);
});

test("each upload is a POST, and only their addresses may pass the body limit (S06, plan N6)", () => {
    expect([uploadImportFn.method, uploadGroupImportFn.method]).toEqual(["POST", "POST"]);
    const post = (path: string) =>
        new Request(`http://localhost:3201${path}`, {
            method: "POST",
            headers: { "content-length": String(1024 * 1024) },
            body: "contoh",
        });
    expect(refusesBody(post(uploadImportFn.url))).toBe(false);
    expect(refusesBody(post(uploadGroupImportFn.url))).toBe(false);
    expect(refusesBody(post(`${uploadImportFn.url}x`))).toBe(true);
});

const sentAs = (context: string | null, sent: File | string | null = file()) => {
    const form = new FormData();
    if (context !== null) form.set("context", context);
    if (sent !== null) form.set("file", sent);
    return form;
};

describe.each([
    ["company", uploadImportFn, company(COMPANY), group],
    ["group", uploadGroupImportFn, group, company(COMPANY)],
] as const)("%s mode: a refused form of an upload", (_mode, upload, right, wrong) => {
    const context = JSON.stringify(right);
    test.each([
        ["a broken context", sentAs("{"), 422],
        ["no context", sentAs(null), 422],
        ["a context of no kind", sentAs('{"kind":"x"}'), 422],
        // The guard refuses first: the person has no such operation in that context.
        ["the context of the other mode", sentAs(JSON.stringify(wrong)), 403],
        ["no file", sentAs(context, null), 422],
        ["a text in place of the file", sentAs(context, "Kode"), 422],
        ["no form at all", { context: right } as unknown as FormData, 422],
    ])("%s is refused, never 500, and reaches no API (FF05)", async (_name, data, status) => {
        const api = useMockApi(KEYS);
        const { error } = await inRequest<unknown>(() => upload({ data }));
        expect(error).toMatchObject({ status });
        expect(api.calls()).toHaveLength(0);
    });
});
