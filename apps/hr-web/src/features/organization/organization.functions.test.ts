import { company } from "@hris/web-core/active-context";
import { createApi } from "@hris/web-core/server";
import { afterEach, describe, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { answerWith, DIREKSI, groupBase, HR, JABATAN, MANAGER, refusal, STRUCTURE } from "./fake-api";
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
const COMPANY_KEYS = ["organization:read", "organization:write", "organization:delete"];
const GROUP_KEYS = ["organization_setup:read", "organization_setup:write", "organization_setup:delete"];
const ROLE_ANSWER = STRUCTURE.roles[1];

type Case = [
    name: string,
    call: () => Promise<unknown>,
    operation: string,
    answer: { status: number; body?: unknown },
    body?: unknown,
];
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
];
const OWN = inBothModes(own, "/hr/organization");
const PREPARED = inBothModes(prepared, GROUP_BASE);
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

const EVERY_FUNCTION: [mode: "company" | "group", ...Case][] = [
    ...OWN.map((one): [mode: "company", ...Case] => ["company", ...one]),
    ...[...PREPARED, ...POSITIONS].map((one): [mode: "group", ...Case] => ["group", ...one]),
];

describe.each(EVERY_FUNCTION)("%s mode: %s", (mode, _name, call, operation, answer, body) => {
    const keys = { companyKeys: COMPANY_KEYS, groupKeys: GROUP_KEYS };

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

    test("one API call with its body; only the Company mode sends the Company header (FQ07)", async () => {
        const { calls } = answerWith(useMockApi(keys), { [operation]: answer });
        const { error } = await inRequest<unknown>(call);
        expect(error).toBeUndefined();
        expect(calls).toEqual([{ operation, companyId: mode === "company" ? COMPANY : null, body }]);
    });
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
