import { type Operation, operations } from "@hris/api-client";
import { company, group } from "@hris/web-core/active-context";
import { afterEach, describe, expect, test, vi } from "vitest";
import { answerWith, refusal } from "#/features/organization/fake-api";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { giveGroupRoleFn, groupRoleOptionsFn, resetFactorFn, takeGroupRoleFn } from "./account.functions";
import { peopleCalls } from "./account.mode";
import {
    ACCOUNT_ANSWER,
    GROUP_ACCOUNT_ANSWER,
    GROUP_PERSON,
    GROUP_ROLE,
    HR_STAFF,
    LINK_ANSWER,
    OWN_PERSON,
    PERSON,
    PROFILE,
    TOKEN,
} from "./fake-people";
import type { PeopleReport } from "./account.schema";

afterEach(() => vi.unstubAllGlobals());

const own = peopleCalls(company(COMPANY));
const every = peopleCalls(group);
const inGroup = { context: { kind: "group" } } as const;

const COMPANY_KEYS = ["account:read", "account:write", "account:access", "account:export"];
const GROUP_KEYS = ["read", "write", "access", "reset_factor", "export"].map((action) => `account_setup:${action}`);
const REFERENCES = ["company", "company_role", "group_role"];
const KEYS = {
    companyKeys: COMPANY_KEYS,
    groupKeys: GROUP_KEYS,
    companyReferences: REFERENCES,
    groupReferences: REFERENCES,
};

const page = { status: 200, body: { items: [], total: 0, page: 1, limit: 20 } };
const place = { page: 2, limit: 50, sort: "-name" } as const;
const printed = {
    status: 200,
    body: { columns: [{ key: "name", label: "Nama" }], rows: [["Budi"]], total: 1, printed_at: "2027-01-02T01:30:00Z" },
};
const report = { q: "bud", sort: "-name", ids: [PERSON], columns: ["username", "name"] } satisfies PeopleReport;
const options = { status: 200, body: { items: [{ id: HR_STAFF, label: "HR · Staff", hint: "" }] } };
const added = { status: 201, body: { account: PROFILE, link: LINK_ANSWER } };
const givenRole = { status: 200, body: { id: HR_STAFF, name: "HR · Staff", version: 6 } };
const person = { name: "Budi Santoso", email: "" };
const give = { company_id: COMPANY, role_id: HR_STAFF, reason: "duty_added", version: 5 } as const;
const take = { company_id: COMPANY, reason: "duty_removed", version: 5 } as const;

type Case = [
    name: string,
    call: () => Promise<unknown>,
    operation: string,
    answer: { status: number; body?: unknown },
    body?: unknown,
    search?: string,
];

const OWN: Case[] = [
    ["search", () => own.search({ q: "bud", ...place }), "POST /hr/accounts/search", page, { q: "bud", ...place }],
    ["CSV", () => own.exportCsv({ ...report, company_id: COMPANY }), "POST /hr/accounts/export", printed, report],
    ["print", () => own.print({ ...report, company_id: COMPANY }), "POST /hr/accounts/print", printed, report],
    ["one person", () => own.read(PERSON), `GET /hr/accounts/${PERSON}`, { status: 200, body: ACCOUNT_ANSWER }],
    [
        "add",
        () => own.add({ ...person, roles: [{ company_id: COMPANY, role_id: HR_STAFF }] }),
        "POST /hr/accounts",
        added,
        { ...person, role_id: HR_STAFF },
    ],
    [
        "change",
        () => own.change(PERSON, { name: "Budi", version: 5 }),
        `PATCH /hr/accounts/${PERSON}`,
        { status: 200, body: PROFILE },
        { name: "Budi", version: 5 },
    ],
    [
        "give a Jabatan",
        () => own.giveRole(PERSON, give),
        `PUT /hr/accounts/${PERSON}/role`,
        givenRole,
        { role_id: HR_STAFF, version: 5 },
    ],
    [
        "take a Jabatan",
        () => own.takeRole(PERSON, take),
        `DELETE /hr/accounts/${PERSON}/role`,
        { status: 204 },
        undefined,
        "?version=5",
    ],
    [
        "make a link",
        () => own.issueLink(PERSON),
        `POST /hr/accounts/${PERSON}/access-link`,
        { status: 201, body: LINK_ANSWER },
    ],
    ["end the access", () => own.endAccess(PERSON), `POST /hr/accounts/${PERSON}/sessions/end`, { status: 204 }],
    [
        "find a Jabatan",
        () => own.roleOptions(COMPANY, { q: "st" }),
        "GET /hr/organization/roles/options",
        options,
        undefined,
        "?q=st",
    ],
];

const EVERY: Case[] = [
    [
        "CSV",
        () => every.exportCsv({ ...report, company_id: COMPANY }),
        "POST /hr/group/accounts/export",
        printed,
        { ...report, company_id: COMPANY },
    ],
    ["print", () => every.print(report), "POST /hr/group/accounts/print", printed, report],
    [
        "search",
        () => every.search({ access: "active", company_id: COMPANY, ...place }),
        "POST /hr/group/accounts/search",
        page,
        { access: "active", company_id: COMPANY, ...place },
    ],
    [
        "one person",
        () => every.read(PERSON),
        `GET /hr/group/accounts/${PERSON}`,
        { status: 200, body: GROUP_ACCOUNT_ANSWER },
    ],
    [
        "add",
        () =>
            every.add({
                ...person,
                roles: [{ company_id: COMPANY, role_id: HR_STAFF }],
                group_role_id: GROUP_ROLE,
                reason: "first_setup",
            }),
        "POST /hr/group/accounts",
        added,
        {
            ...person,
            roles: [{ company_id: COMPANY, role_id: HR_STAFF }],
            group_role_id: GROUP_ROLE,
            reason: "first_setup",
        },
    ],
    [
        "change",
        () => every.change(PERSON, { email: "", version: 5 }),
        `PATCH /hr/group/accounts/${PERSON}`,
        { status: 200, body: PROFILE },
        { email: "", version: 5 },
    ],
    [
        "give a Jabatan",
        () => every.giveRole(PERSON, give),
        `PUT /hr/group/accounts/${PERSON}/companies/${COMPANY}/role`,
        givenRole,
        { role_id: HR_STAFF, reason: "duty_added", version: 5 },
    ],
    [
        "take a Jabatan",
        () => every.takeRole(PERSON, take),
        `DELETE /hr/group/accounts/${PERSON}/companies/${COMPANY}/role`,
        { status: 204 },
        undefined,
        "?version=5&reason=duty_removed",
    ],
    [
        "give a Group role",
        () =>
            giveGroupRoleFn({
                data: { ...inGroup, id: PERSON, body: { group_role_id: GROUP_ROLE, reason: "duty_added", version: 5 } },
            }),
        `PUT /hr/group/accounts/${PERSON}/group-role`,
        givenRole,
        { group_role_id: GROUP_ROLE, reason: "duty_added", version: 5 },
    ],
    [
        "take a Group role",
        () => takeGroupRoleFn({ data: { ...inGroup, id: PERSON, reason: "duty_removed", version: 5 } }),
        `DELETE /hr/group/accounts/${PERSON}/group-role`,
        { status: 204 },
        undefined,
        "?version=5&reason=duty_removed",
    ],
    [
        "make a link",
        () => every.issueLink(PERSON),
        `POST /hr/group/accounts/${PERSON}/access-link`,
        { status: 201, body: LINK_ANSWER },
    ],
    [
        "end the access",
        () => every.endAccess(PERSON),
        `POST /hr/group/accounts/${PERSON}/sessions/end`,
        { status: 204 },
    ],
    [
        "reset the second factor",
        () => resetFactorFn({ data: { ...inGroup, id: PERSON } }),
        `POST /hr/group/accounts/${PERSON}/second-factor/reset`,
        { status: 204 },
    ],
    [
        "find a Jabatan",
        () => every.roleOptions(OTHER_COMPANY, {}),
        `GET /hr/group/companies/${OTHER_COMPANY}/organization/roles/options`,
        options,
    ],
    [
        "find a Group role",
        () => groupRoleOptionsFn({ data: { ...inGroup, q: "hr" } }),
        "GET /hr/group/roles/options",
        options,
        undefined,
        "?q=hr",
    ],
];

/** The name in the contract of a call such as "GET /hr/accounts/<id>". */
const contractName = (call: string) =>
    call
        .replace(/(\/companies\/)[0-9a-f-]{36}/, "$1{company_id}")
        .replace(/[0-9a-f]{8}-[0-9a-f-]{27}/, "{id}") as Operation; // reason: the test below checks that it exists

const EVERY_FUNCTION: [mode: "company" | "group", ...Case][] = [
    ...OWN.map((one): [mode: "company", ...Case] => ["company", ...one]),
    ...EVERY.map((one): [mode: "group", ...Case] => ["group", ...one]),
];

describe.each(EVERY_FUNCTION)("%s mode: %s", (mode, _name, call, operation, answer, body, search = "") => {
    test("without a session: 401 and no API call (FQ04)", async () => {
        const api = useMockApi(KEYS);
        const { error } = await inRequest<unknown>(call, { cookie: "" });
        expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
        expect(api.seen).toHaveLength(0);
    });

    test("with the rights of the other mode only: 403 and no API call (FQ04, FS01)", async () => {
        const others =
            mode === "company"
                ? { groupKeys: GROUP_KEYS, groupReferences: REFERENCES }
                : { companyKeys: COMPANY_KEYS, companyReferences: REFERENCES };
        const api = useMockApi(others);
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
            const { calls } = answerWith(useMockApi(KEYS), { [operation]: answer });
            const { error } = await inRequest<unknown>(call);
            expect(error).toMatchObject({ status: 403, code: "permission_denied" });
            expect(calls).toHaveLength(0);
        } finally {
            gates[name] = gate;
        }
    });

    test("one API call with its body; only the Company mode sends the Company header (FQ07)", async () => {
        const { calls, searches } = answerWith(useMockApi(KEYS), { [operation]: answer });
        const { error } = await inRequest<unknown>(call);
        expect(error).toBeUndefined();
        expect(calls).toEqual([{ operation, companyId: mode === "company" ? COMPANY : null, body }]);
        expect(searches).toEqual([search]);
    });
});

test("a row has one shape for both modes, with named fields only (FD02)", async () => {
    const { id, name, username, access_state } = PROFILE;
    const row = { id, name, username, access_state };
    const secret = { email: "x@contoh.test" };
    answerWith(useMockApi(KEYS), {
        "POST /hr/accounts/search": {
            status: 200,
            body: { items: [{ ...row, ...secret, role_name: "HR · Manager" }], total: 45, page: 2, limit: 50 },
        },
        "POST /hr/group/accounts/search": {
            status: 200,
            body: { items: [{ ...row, ...secret, group_role_name: "HR Pusat" }], total: 1, page: 2, limit: 50 },
        },
    });
    expect((await inRequest(() => own.search(place))).value).toEqual({
        items: [{ ...row, role_name: "HR · Manager" }],
        total: 45,
    });
    expect((await inRequest(() => every.search(place))).value).toEqual({
        items: [{ ...row, role_name: "HR Pusat" }],
        total: 1,
    });
});

test("a print has named fields only, and a row without a text stays a row (FD02)", async () => {
    answerWith(useMockApi(KEYS), {
        "POST /hr/accounts/print": {
            status: 200,
            body: {
                ...printed.body,
                columns: [{ key: "name", label: "Nama", secret: 1 }],
                rows: [["Budi"], null],
                x: 1,
            },
        },
    });
    expect((await inRequest(() => own.print(report))).value).toEqual({ ...printed.body, rows: [["Budi"], []] });
});

test("the CSV reaches the browser byte by byte, with no other header of the API (FD02)", async () => {
    const file = new TextEncoder().encode("\uFEFFNama;Jabatan\r\nÉlan;HR\r\n");
    const api = useMockApi(KEYS);
    vi.stubGlobal("fetch", async (input: RequestInfo | URL, init?: RequestInit) => {
        const request = new Request(input, init);
        if (!request.url.endsWith("/export")) return api.handle(request);
        return new Response(file, { headers: { "Content-Type": "text/csv; charset=utf-8", "X-Request-Id": "req-1" } });
    });
    const { value } = await inRequest(() => own.exportCsv(report));
    const answer = value as Response; // reason: the type of a server function hides the class
    expect(new Uint8Array(await answer.arrayBuffer())).toEqual(file);
    expect(Object.fromEntries(answer.headers)).toEqual({
        "content-type": "text/csv; charset=utf-8",
        "content-disposition": "attachment",
    });
});

test("a refused CSV is an error, never a file, and keeps the count over the cap (AC15, FD03)", async () => {
    const text = "Ada 5.001 baris. Batasnya 5.000 baris. Persempit filter.";
    const details = [{ path: "rows", code: "invalid" as const, message: text }];
    answerWith(useMockApi(KEYS), {
        "POST /hr/accounts/export": { status: 422, body: refusal("validation_failed", details) },
    });
    const { value, error } = await inRequest(() => own.exportCsv(report));
    expect(value).toBeUndefined();
    expect(error).toMatchObject({ status: 422, details });
});

test.each<[string, object]>([
    ["a column outside the list", { columns: ["password_hash"] }],
    ["a sort outside the list", { sort: "email" }],
    ["an id that is no id", { ids: ["1 OR 1=1"] }],
])("AB7: a report with %s never reaches the API (FS09)", async (_name, wrong) => {
    const { calls } = answerWith(useMockApi(KEYS), {});
    const { error } = await inRequest(() => own.exportCsv({ ...report, ...wrong }));
    expect(error).toBeDefined();
    expect(calls).toHaveLength(0);
});

test("a person has one shape for both modes, and the Company mode gets nothing of the Group (FD02, BR17)", async () => {
    const more = { secret: "x", group_role: { name: "HR Pusat" }, roles: [{ company_name: "PT Contoh Dua" }] };
    answerWith(useMockApi(KEYS), {
        [`GET /hr/accounts/${PERSON}`]: { status: 200, body: { ...more, ...ACCOUNT_ANSWER } },
        [`GET /hr/group/accounts/${PERSON}`]: { status: 200, body: { ...GROUP_ACCOUNT_ANSWER, secret: "x" } },
    });
    expect((await inRequest(() => own.read(PERSON))).value).toEqual(OWN_PERSON);
    expect((await inRequest(() => every.read(PERSON))).value).toEqual(GROUP_PERSON);
});

test("an Employee without a Jabatan has an empty list", async () => {
    answerWith(useMockApi(KEYS), {
        [`GET /hr/accounts/${PERSON}`]: { status: 200, body: { ...ACCOUNT_ANSWER, role: null } },
    });
    expect((await inRequest(() => own.read(PERSON))).value).toMatchObject({ roles: [] });
});

test("a link is the page of the employee app with the token in the fragment, and nothing else of it leaves (FD02)", async () => {
    answerWith(useMockApi(KEYS), {
        "POST /hr/accounts": added,
        [`POST /hr/group/accounts/${PERSON}/access-link`]: {
            status: 201,
            body: { ...LINK_ANSWER, purpose: "reset" },
        },
    });
    const url = `http://localhost:3202/access#${TOKEN}`;
    const add = () => own.add({ ...person, roles: [{ company_id: COMPANY, role_id: HR_STAFF }] });
    expect((await inRequest(add)).value).toEqual({ url, purpose: "activate" });
    expect((await inRequest(() => every.issueLink(PERSON))).value).toEqual({ url, purpose: "reset" });
});

test("a refused email reaches its field; a text of a defect does not reach the page (FF06, FS06)", async () => {
    const details = [{ path: "email", code: "taken" as const, message: "Email ini tidak dapat dipakai." }];
    const change = () => own.change(PERSON, { email: "a@contoh.test", version: 5 });
    answerWith(useMockApi(KEYS), {
        [`PATCH /hr/accounts/${PERSON}`]: { status: 409, body: refusal("email_taken", details) },
    });
    expect((await inRequest(change)).error).toMatchObject({ status: 409, code: "email_taken", details });
    answerWith(useMockApi(KEYS), { [`PATCH /hr/accounts/${PERSON}`]: { status: 500, body: refusal("internal") } });
    expect(((await inRequest(change)).error as Error).message).not.toContain("internal text");
});

test("a Company of somebody else is 404 from the API (AB1)", async () => {
    useMockApi(KEYS);
    const other = peopleCalls(company(OTHER_COMPANY));
    expect((await inRequest(() => other.search(place))).error).toMatchObject({ status: 404 });
});

test("a value that is no id never reaches the API (FS09, FF05)", async () => {
    const { calls } = answerWith(useMockApi(KEYS), {});
    expect((await inRequest(() => own.issueLink("../../group/accounts"))).error).toBeDefined();
    expect((await inRequest(() => every.roleOptions("../..", {}))).error).toBeDefined();
    expect(calls).toHaveLength(0);
});

test("only the read of an open form is a background read (S31)", async () => {
    const api = useMockApi(KEYS);
    await inRequest(() => own.read(PERSON));
    await inRequest(() => own.read(PERSON, { background: true }));
    await inRequest(() => every.read(PERSON, { background: true }));
    const marks = api.calls().map(({ headers }) => headers.get("x-background-read"));
    expect(marks).toEqual([null, "true", "true"]);
});
