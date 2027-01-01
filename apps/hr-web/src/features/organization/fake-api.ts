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

const right = (key: string, label: string, over: Partial<Schemas["RightDTO"]> = {}): Schemas["RightDTO"] => ({
    key,
    label,
    help: "",
    requires: [],
    grantable: true,
    ...over,
});
/** Invented keys: the web app knows none, it takes them from the answer (FS12). */
export const MODULES: [Schemas["RightsModuleDTO"], Schemas["RightsModuleDTO"]] = [
    {
        label: "Struktur Organisasi",
        levels: [
            right("tree:see", "Lihat"),
            right("tree:edit", "Kelola", { requires: ["tree:see"], help: "Menambah dan mengubah Divisi dan Jabatan." }),
        ],
        actions: [
            right("tree:erase", "Hapus permanen", { requires: ["tree:see"] }),
            right("tree:give", "Atur hak akses", { requires: ["tree:see"], grantable: false }),
        ],
    },
    {
        label: "Pengguna",
        levels: [
            right("people:see", "Lihat"),
            right("people:edit", "Kelola", { requires: ["people:see"], grantable: false }),
        ],
        actions: [],
    },
];
export const ROLE_RIGHTS: Schemas["CompanyRoleRightsDTO"] = {
    id: JABATAN,
    division_id: HR,
    division_name: "HR",
    position_id: MANAGER,
    position_name: "Manager",
    modules: MODULES,
    keys: ["tree:see"],
    is_own: false,
    people_count: 3,
    holders: [{ account_id: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", name: "Budi Santoso", username: "bud" }],
    version: 5,
};
export const GROUP_ROLE = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee2";
export const GROUP_ROLES: [Schemas["GroupRoleDTO"], Schemas["GroupRoleDTO"]] = [
    {
        id: "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee1",
        name: "Administrator Sistem",
        is_system: true,
        people_count: 1,
        module_count: 4,
        version: 1,
    },
    { id: GROUP_ROLE, name: "HR Pusat", is_system: false, people_count: 2, module_count: 3, version: 7 },
];
export const GROUP_ROLE_RIGHTS: Schemas["GroupRoleRightsDTO"] = {
    id: GROUP_ROLE,
    name: "HR Pusat",
    is_system: false,
    modules: MODULES,
    keys: ["tree:see"],
    is_own: false,
    people_count: 2,
    holders: [],
    version: 7,
};
