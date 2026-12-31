/** Test only: the operations of the module `organization` on top of the fake API of the app (FQ03). */
import type { components } from "@hris/api-client";
import { vi } from "vitest";

type Schemas = components["schemas"];
/** `mockApi()` of the app. */
type Api = { handle: (input: RequestInfo | URL, init?: RequestInit) => Promise<Response> };
type Call = { operation: string; companyId: string | null; body: unknown };

export const DIREKSI = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1";
export const HR = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2";
export const MANAGER = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb2";
export const DIREKTUR = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb1";
export const JABATAN = "cccccccc-cccc-4ccc-8ccc-ccccccccccc2";

export const DIVISIONS: [Schemas["DivisionDTO"], Schemas["DivisionDTO"]] = [
    { id: DIREKSI, parent_id: null, name: "Direksi", version: 1 },
    { id: HR, parent_id: DIREKSI, name: "HR", version: 2 },
];

export const STRUCTURE: Schemas["OrganizationDTO"] = {
    divisions: DIVISIONS,
    roles: [
        {
            id: "cccccccc-cccc-4ccc-8ccc-ccccccccccc1",
            division_id: DIREKSI,
            position_id: DIREKTUR,
            position_name: "Direktur",
            people_count: 1,
            module_count: 0,
            version: 1,
        },
        {
            id: JABATAN,
            division_id: HR,
            position_id: MANAGER,
            position_name: "Manager",
            people_count: 3,
            module_count: 4,
            version: 5,
        },
    ],
    positions: [
        { id: DIREKTUR, name: "Direktur", rank: 1, version: 1 },
        { id: MANAGER, name: "Manager", rank: 2, version: 3 },
    ],
};

type Answer = { status: number; body?: unknown };

/** `answers` holds one answer per "METHOD /path". Everything else goes to the fake API of the app. */
export function answerWith(api: Api, answers: Record<string, Answer>) {
    const calls: Call[] = [];
    const searches: string[] = [];
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        const request = new Request(input, init);
        const operation = `${request.method} ${new URL(request.url).pathname}`;
        const answer = answers[operation];
        if (!answer) return api.handle(request);
        const text = await request.text();
        searches.push(new URL(request.url).search);
        calls.push({
            operation,
            companyId: request.headers.get("x-company-id"),
            body: text ? JSON.parse(text) : undefined,
        });
        if (answer.status === 204) return new Response(null, { status: 204 });
        return Response.json(answer.body, { status: answer.status });
    });
    return { calls, searches };
}

export const refusal = (code: Schemas["ErrorBody"]["code"], details: Schemas["Detail"][] = []) => ({
    code,
    message: "internal text of the API",
    details,
    request_id: "req-1",
});

export const groupBase = (companyId: string) => `/hr/group/companies/${companyId}/organization`;
