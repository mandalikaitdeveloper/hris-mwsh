/** Test only: the operations of the import of Locations on top of the fake API of the app (FQ03). */
import type { components } from "@hris/api-client";
import { vi } from "vitest";

type Schemas = components["schemas"];
type Api = { handle: (input: RequestInfo | URL, init?: RequestInit) => Promise<Response> };

/** The two Companies of `test/mock-api.ts`. */
const COMPANY = "11111111-1111-4111-8111-111111111111";
const OTHER_COMPANY = "22222222-2222-4222-8222-222222222222";
export const IMPORT = "66666666-6666-4666-8666-666666666666";
export const ownImportBase = "/hr/locations/imports";
export const groupImportBase = "/hr/group/locations/imports";

export const companyEntry = (
    over: Partial<Schemas["LocationImportCompanyDTO"]> = {},
): Schemas["LocationImportCompanyDTO"] => ({
    id: COMPANY,
    code: "PTA",
    name: "PT Contoh Satu",
    status: "previewed",
    failure: null,
    new: 8,
    existing: 3,
    wrong: 0,
    wrong_on_update: 0,
    added: 0,
    updated: 0,
    unchanged: 0,
    skipped: 0,
    ...over,
});
export const otherEntry = (over: Partial<Schemas["LocationImportCompanyDTO"]> = {}) =>
    companyEntry({ id: OTHER_COMPANY, code: "PTB", name: "PT Contoh Dua", new: 2, existing: 0, ...over });

export const wrongRow = (line: number, over: Partial<Schemas["LocationImportRowDTO"]> = {}) => ({
    line,
    company_code: null,
    column: "Kode",
    message: "Kode wajib diisi.",
    update_only: false,
    ...over,
});

export const importOf = (over: Partial<Schemas["LocationImportDTO"]> = {}): Schemas["LocationImportDTO"] => ({
    id: IMPORT,
    status: "previewed",
    companies: [companyEntry()],
    rejected_rows: [],
    wrong: 0,
    wrong_on_update: 0,
    ignored_columns: [],
    ...over,
});

export const COLUMN: Schemas["LocationImportColumnDTO"] = {
    name: "Kode",
    required: true,
    example: "JKT-01",
    help: "Paling banyak 20 karakter.",
};

type Answer = { status: number; body?: unknown; csv?: string };
export type Sent = {
    operation: string;
    companyId: string | null;
    type: string;
    body: unknown;
    file?: { name: string; text: string };
};

/** `answers` holds one answer per "METHOD /path". A multipart body is read as a form, everything else as JSON. */
export function answerImports(api: Api, answers: Record<string, Answer>) {
    const calls: Sent[] = [];
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        const request = new Request(input, init);
        const operation = `${request.method} ${new URL(request.url).pathname}`;
        const answer = answers[operation];
        if (!answer) return api.handle(request);
        const type = request.headers.get("content-type") ?? "";
        const sent: Sent = { operation, companyId: request.headers.get("x-company-id"), type, body: undefined };
        if (type.startsWith("multipart/form-data")) {
            const form = await request.formData();
            const file = form.get("file") as File;
            sent.file = { name: file.name, text: await file.text() };
            sent.body = [...form.keys()];
        } else {
            const text = await request.text();
            sent.body = text ? JSON.parse(text) : undefined;
        }
        calls.push(sent);
        if (answer.csv !== undefined)
            return new Response(new TextEncoder().encode(answer.csv), {
                status: answer.status,
                headers: { "Content-Type": "text/csv; charset=utf-8", "X-Request-Id": "req-1" },
            });
        return Response.json(answer.body, { status: answer.status });
    });
    return { calls };
}
