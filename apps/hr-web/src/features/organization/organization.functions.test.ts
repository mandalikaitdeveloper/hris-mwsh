import { type Operation, operations } from "@hris/api-client";
import { company } from "@hris/web-core/active-context";
import { createApi } from "@hris/web-core/server";
import { afterEach, describe, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import {
    answerWith,
    DIREKSI,
    groupBase,
    HR,
    JABATAN,
    MANAGER,
    refusal,
    STRUCTURE,
    GROUP_ROLE,
    GROUP_ROLE_RIGHTS,
    GROUP_ROLES,
    ROLE_RIGHTS,
} from "./fake-api";
import { copyStructureFn, previewCopyFn } from "./copy.functions";
import {
    addGroupRoleFn,
    getGroupRoleFn,
    listGroupRolesFn,
    removeGroupRoleFn,
    renameGroupRoleFn,
    replaceGroupRoleKeysFn,
} from "./group-roles.functions";
import { companyOptionsFn } from "./organization.functions";
import { structureCalls } from "./organization.mode";
import { listCompanyOptions } from "./organization.server";
import {
    addPositionFn,
    listPositionsFn,
    orderPositionsFn,
    removePositionFn,
    renamePositionFn,
} from "./positions.functions";

afterEach(() => vi.unstubAllGlobals());

const own = structureCalls({ mode: "company", companyId: COMPANY });
const prepared = structureCalls({ mode: "group", companyId: COMPANY });
const division = { name: "Keuangan", parent_id: DIREKSI };
const changed = { ...division, version: 2 };
const role = { division_id: HR, position_id: MANAGER };
const inGroup = { context: { kind: "group" } } as const;
const position = { id: MANAGER, name: "Manajer", version: 3 };

const GROUP_BASE = groupBase(COMPANY);
const COMPANY_KEYS = ["organization:read", "organization:write", "organization:delete", "organization:grant"];
const GROUP_KEYS = [
    ...["read", "write", "delete", "grant"].map((action) => `organization_setup:${action}`),
    ...["read", "write", "delete", "grant"].map((action) => `group_role:${action}`),
];
const ROLE_ANSWER = STRUCTURE.roles[1];

type Case = [
    name: string,
    call: () => Promise<unknown>,
    operation: string,
    answer: { status: number; body?: unknown },
    body?: unknown,
];
const keysBody = { keys: ["tree:see"], reason: "duty_added" as const, version: 5 };
const inBothModes = (calls: typeof own, base: string): Case[] => [
    ["read", () => calls.read(), `GET ${base}`, { status: 200, body: STRUCTURE }],
    [
        "add a Division",
        () => calls.addDivision(division),
        `POST ${base}/divisions`,
        { status: 201, body: STRUCTURE.divisions[1] },
        division,
    ],
    [
        "change a Division",
        () => calls.changeDivision(HR, changed),
        `PATCH ${base}/divisions/${HR}`,
        { status: 200, body: STRUCTURE.divisions[1] },
        changed,
    ],
    ["remove a Division", () => calls.removeDivision(HR), `DELETE ${base}/divisions/${HR}`, { status: 204 }],
    ["add a Jabatan", () => calls.addRole(role), `POST ${base}/roles`, { status: 201, body: ROLE_ANSWER }, role],
    ["remove a Jabatan", () => calls.removeRole(JABATAN), `DELETE ${base}/roles/${JABATAN}`, { status: 204 }],
    [
        "read the rights of a Jabatan",
        () => calls.readRole(JABATAN),
        `GET ${base}/roles/${JABATAN}`,
        { status: 200, body: ROLE_RIGHTS },
    ],
    [
        "replace the rights of a Jabatan",
        () => calls.replaceKeys(JABATAN, keysBody),
        `PUT ${base}/roles/${JABATAN}/keys`,
        { status: 200, body: ROLE_RIGHTS },
        keysBody,
    ],
];
const OWN = inBothModes(own, "/hr/organization");
const PREPARED = inBothModes(prepared, GROUP_BASE);
const named = { name: "HR Pusat", version: 7 };
const companies = { source_company_id: COMPANY, target_company_id: OTHER_COMPANY };
const request = {
    ...companies,
    fingerprint: "a".repeat(64),
    include_keys: true,
    reason: "first_setup" as const,
};
const COPY_CASES: Case[] = [
    [
        "check a copy",
        () => previewCopyFn({ data: { ...inGroup, body: companies } }),
        "POST /hr/group/organization/copy/preview",
        {
            status: 200,
            body: {
                new_divisions: [],
                new_roles: [],
                skipped: { divisions: [], roles: [] },
                fingerprint: request.fingerprint,
            },
        },
        companies,
    ],
    [
        "copy a structure",
        () => copyStructureFn({ data: { ...inGroup, body: request } }),
        "POST /hr/group/organization/copy",
        { status: 200, body: { divisions_added: 1, roles_added: 0, divisions_skipped: 0, roles_skipped: 0 } },
        request,
    ],
];
const GROUP_ROLE_CASES: Case[] = [
    [
        "list Group roles",
        () => listGroupRolesFn({ data: inGroup }),
        "GET /hr/group/roles",
        { status: 200, body: { items: GROUP_ROLES } },
    ],
    [
        "read a Group role",
        () => getGroupRoleFn({ data: { ...inGroup, id: GROUP_ROLE } }),
        `GET /hr/group/roles/${GROUP_ROLE}`,
        { status: 200, body: GROUP_ROLE_RIGHTS },
    ],
    [
        "add a Group role",
        () => addGroupRoleFn({ data: { ...inGroup, body: { name: "HR Pusat" } } }),
        "POST /hr/group/roles",
        { status: 201, body: GROUP_ROLES[1] },
        { name: "HR Pusat" },
    ],
    [
        "rename a Group role",
        () => renameGroupRoleFn({ data: { ...inGroup, id: GROUP_ROLE, body: named } }),
        `PATCH /hr/group/roles/${GROUP_ROLE}`,
        { status: 200, body: GROUP_ROLES[1] },
        named,
    ],
    [
        "replace the rights of a Group role",
        () => replaceGroupRoleKeysFn({ data: { ...inGroup, id: GROUP_ROLE, body: keysBody } }),
        `PUT /hr/group/roles/${GROUP_ROLE}/keys`,
        { status: 200, body: GROUP_ROLE_RIGHTS },
        keysBody,
    ],
    [
        "remove a Group role",
        () => removeGroupRoleFn({ data: { ...inGroup, id: GROUP_ROLE } }),
        `DELETE /hr/group/roles/${GROUP_ROLE}`,
        { status: 204 },
    ],
];
const order = { positions: STRUCTURE.positions.map(({ id, version }) => ({ id, version })) };
const POSITIONS: Case[] = [
    [
        "list Positions",
        () => listPositionsFn({ data: inGroup }),
        "GET /hr/group/positions",
        { status: 200, body: { items: STRUCTURE.positions } },
    ],
    [
        "add a Position",
        () => addPositionFn({ data: { ...inGroup, body: { name: "Staff" } } }),
        "POST /hr/group/positions",
        { status: 201, body: STRUCTURE.positions[1] },
        { name: "Staff" },
    ],
    [
        "rename a Position",
        () => renamePositionFn({ data: { ...inGroup, id: MANAGER, body: { name: position.name, version: 3 } } }),
        `PATCH /hr/group/positions/${MANAGER}`,
        { status: 200, body: STRUCTURE.positions[1] },
        { name: position.name, version: 3 },
    ],
    [
        "order the Positions",
        () => orderPositionsFn({ data: { ...inGroup, body: order } }),
        "PUT /hr/group/positions/order",
        { status: 200, body: { items: STRUCTURE.positions } },
        order,
    ],
    [
        "remove a Position",
        () => removePositionFn({ data: { ...inGroup, id: MANAGER } }),
        `DELETE /hr/group/positions/${MANAGER}`,
        { status: 204 },
    ],
];

const OPTIONS: Case[] = [
    [
        "find a Company",
        () => companyOptionsFn({ data: { ...inGroup, q: "PT" } }),
        "GET /hr/group/companies/options",
        { status: 200, body: { items: [{ id: COMPANY, label: "PT A", hint: "PTA" }] } },
    ],
];

/** The name in the contract of a call such as "GET /hr/group/roles/<id>". */
const contractName = (call: string) =>
    call
        .replace(/(\/companies\/)[0-9a-f-]{36}/, "$1{company_id}")
        .replace(/[0-9a-f]{8}-[0-9a-f-]{27}/, "{id}") as Operation; // reason: the test below checks that it exists

const EVERY_FUNCTION: [mode: "company" | "group", ...Case][] = [
    ...OWN.map((one): [mode: "company", ...Case] => ["company", ...one]),
    ...[...PREPARED, ...POSITIONS, ...GROUP_ROLE_CASES, ...COPY_CASES, ...OPTIONS].map(
        (one): [mode: "group", ...Case] => ["group", ...one],
    ),
];

describe.each(EVERY_FUNCTION)("%s mode: %s", (mode, _name, call, operation, answer, body) => {
    const keys = { companyKeys: COMPANY_KEYS, groupKeys: GROUP_KEYS, groupReferences: ["company"] };

    test("without a session: 401 and no API call (FQ04)", async () => {
        const api = useMockApi(keys);
        const { error } = await inRequest<unknown>(call, { cookie: "" });
        expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
        expect(api.seen).toHaveLength(0);
    });

    test("with the rights of the other mode only: 403 and no API call (FQ04, FS01)", async () => {
        const api = useMockApi(mode === "company" ? { groupKeys: GROUP_KEYS } : { companyKeys: COMPANY_KEYS });
        const { error } = await inRequest<unknown>(call);
        expect(error).toMatchObject({ status: 403, code: "permission_denied" });
        expect(api.calls()).toHaveLength(0);
    });

    test("with every right except the one of its operation: 403 and no API call (FQ04, FS01)", async () => {
        const name = contractName(operation);
        expect(Object.keys(operations)).toContain(name);
        // Some operations share a key. With a key of its own, only the guard that names this operation refuses.
        const gates: Record<string, object> = operations;
        const gate = gates[name] as object;
        gates[name] = { permission: "test:only-this-operation" };
        try {
            const { calls } = answerWith(useMockApi(keys), { [operation]: answer });
            const { error } = await inRequest<unknown>(call);
            expect(error).toMatchObject({ status: 403, code: "permission_denied" });
            expect(calls).toHaveLength(0);
        } finally {
            gates[name] = gate;
        }
    });

    test("one API call with its body; only the Company mode sends the Company header (FQ07)", async () => {
        const { calls } = answerWith(useMockApi(keys), { [operation]: answer });
        const { error } = await inRequest<unknown>(call);
        expect(error).toBeUndefined();
        expect(calls).toEqual([{ operation, companyId: mode === "company" ? COMPANY : null, body }]);
    });
});

test("a Jabatan and a Group role have one shape for the editor, with named fields only (FD02)", async () => {
    answerWith(useMockApi({ companyKeys: COMPANY_KEYS, groupKeys: GROUP_KEYS }), {
        [`GET /hr/organization/roles/${JABATAN}`]: { status: 200, body: { ...ROLE_RIGHTS, secret: "x" } },
        [`GET /hr/group/roles/${GROUP_ROLE}`]: { status: 200, body: { ...GROUP_ROLE_RIGHTS, secret: "x" } },
    });
    const { modules, keys, holders } = ROLE_RIGHTS;
    expect((await inRequest(() => own.readRole(JABATAN))).value).toEqual({
        id: JABATAN,
        name: "HR · Manager",
        is_system: false,
        is_own: false,
        modules,
        keys,
        people_count: 3,
        holders,
        version: 5,
    });
    const read = () => getGroupRoleFn({ data: { ...inGroup, id: GROUP_ROLE } });
    expect((await inRequest(read)).value).toEqual(GROUP_ROLE_RIGHTS);
});

test("the structure holds the named fields only (FD02)", async () => {
    const extra = { ...STRUCTURE, secret: "x", divisions: STRUCTURE.divisions.map((one) => ({ ...one, secret: "x" })) };
    answerWith(useMockApi({ groupKeys: GROUP_KEYS }), { [`GET ${GROUP_BASE}`]: { status: 200, body: extra } });
    expect((await inRequest(() => prepared.read())).value).toEqual(STRUCTURE);
});

test.each([
    [404, "not_found"],
    [409, "division_cycle"],
    [422, "validation_failed"],
    [500, "internal"],
] as const)(
    "a %s of a save keeps its code and its field, without the text of the API (FF06, FS06)",
    async (status, code) => {
        const details = [{ path: "parent_id", code: "invalid" as const, message: "Divisi tidak dapat dipindahkan." }];
        answerWith(useMockApi({ companyKeys: COMPANY_KEYS }), {
            [`PATCH /hr/organization/divisions/${HR}`]: { status, body: refusal(code, details) },
        });
        const { error } = await inRequest(() => own.changeDivision(HR, changed));
        expect(error).toMatchObject({ status, code, details });
        expect((error as Error).message).not.toContain("internal text");
    },
);

test("a Company of somebody else is 404 from the API", async () => {
    useMockApi({ companyKeys: COMPANY_KEYS });
    const other = structureCalls({ mode: "company", companyId: OTHER_COMPANY });
    expect((await inRequest(() => other.read())).error).toMatchObject({ status: 404 });
});

test("an id that is no id never reaches the API (FS09, FF05)", async () => {
    const { calls } = answerWith(useMockApi({ companyKeys: COMPANY_KEYS }), {});
    expect((await inRequest(() => own.removeDivision("../../accounts"))).error).toBeDefined();
    expect(calls).toHaveLength(0);
});

test("the read of an open form is a background read (S31)", async () => {
    const api = useMockApi({ companyKeys: COMPANY_KEYS });
    await inRequest(() => own.read({ background: true }));
    expect(api.seen.map(({ headers }) => headers.get("x-background-read"))).toEqual(["true", "true"]);
});

test("without the reference, the choice of the Company is 403; no text of a key is needed (S27)", async () => {
    const api = useMockApi({ groupKeys: GROUP_KEYS });
    const { error } = await inRequest(() => companyOptionsFn({ data: { ...inGroup, q: "PT" } }));
    expect(error).toMatchObject({ status: 403 });
    expect(api.calls()).toHaveLength(0);
});

test("the choice sends its ids as one value, as the contract joins them", async () => {
    // The mapping of the open references comes with T21, so this calls the server code directly.
    const { searches } = answerWith(useMockApi(), {
        "GET /hr/group/companies/options": {
            status: 200,
            body: { items: [{ id: COMPANY, label: "PT A", hint: "PTA", secret: "x" }] },
        },
    });
    const api = createApi({ baseUrl: "http://api.test", webServerSecret: "x", requestId: "r", token: "token-1" });
    const found = await listCompanyOptions(api, { ids: [COMPANY, OTHER_COMPANY] });
    expect(found).toEqual([{ id: COMPANY, label: "PT A", hint: "PTA" }]);
    expect(searches).toEqual([`?ids=${COMPANY},${OTHER_COMPANY}`]);
});

test("the choice of the Company refuses a Company context at its guard", async () => {
    useMockApi({ companyKeys: COMPANY_KEYS });
    // reason: a call by hand, with a context that the type refuses
    const byHand = companyOptionsFn as (input: { data: object }) => Promise<unknown>;
    expect((await inRequest(() => byHand({ data: { context: company(COMPANY) } }))).error).toMatchObject({
        status: 403,
    });
});
