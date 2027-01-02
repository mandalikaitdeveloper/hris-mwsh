import { type Operation, operations } from "@hris/api-client";
import { company, group } from "@hris/web-core/active-context";
import { QueryClient } from "@tanstack/react-query";
import { afterEach, describe, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import { inRequest, useMockApi } from "../../../test/request";
import { answerWith, refusal } from "../organization/fake-api";
import { groupBase, LOCATION, ownBase, PLACE, PLACE_AT, RECORD, REGION } from "./fake-api";
import { groupPlaceAtFn, placeAtFn, searchGroupPlacesFn, searchPlacesFn } from "./location.functions";
import { locationCalls } from "./location.mode";
import { locationKeys, locationQueries } from "./location.queries";

afterEach(() => vi.unstubAllGlobals());

const own = locationCalls({ mode: "company", companyId: COMPANY });
const prepared = locationCalls({ mode: "group", companyId: COMPANY });

const COMPANY_KEYS = ["location:read", "location:write", "location:delete"];
const GROUP_KEYS = ["location_setup:read", "location_setup:write", "location_setup:delete"];
const KEYS = { companyKeys: COMPANY_KEYS, groupKeys: GROUP_KEYS };

const input = {
    code: "JKT-01",
    name: "Outlet Contoh Jakarta",
    kind: "store" as const,
    address: "Jalan Contoh 1",
    district_code: "31.71.01",
    village_code: null,
    postal_code: null,
    time_zone: "Asia/Jakarta" as const,
    phone: null,
    point: null,
};
const changed = { ...input, version: 3 };
const versioned = { version: 3 };
const filters = { sort: "name" as const };
const PAGE = { items: [RECORD], next_cursor: "next-1" };
const AT = { latitude: -7.79264, longitude: 110.365845 };

type Case = [
    name: string,
    call: () => Promise<unknown>,
    operation: string,
    answer: { status: number; body?: unknown },
    body?: unknown,
];
const inMode = (calls: typeof own, base: string): Case[] => [
    ["list", () => calls.list(filters), `GET ${base}`, { status: 200, body: PAGE }],
    ["read", () => calls.read(LOCATION), `GET ${base}/${LOCATION}`, { status: 200, body: RECORD }],
    ["add", () => calls.add(input), `POST ${base}`, { status: 201, body: RECORD }, input],
    [
        "change",
        () => calls.change(LOCATION, changed),
        `PUT ${base}/${LOCATION}`,
        { status: 200, body: RECORD },
        changed,
    ],
    [
        "deactivate",
        () => calls.deactivate(LOCATION, versioned),
        `POST ${base}/${LOCATION}/deactivate`,
        { status: 200, body: RECORD },
        versioned,
    ],
    [
        "activate",
        () => calls.activate(LOCATION, versioned),
        `POST ${base}/${LOCATION}/activate`,
        { status: 200, body: RECORD },
        versioned,
    ],
    ["delete", () => calls.remove(LOCATION, versioned), `DELETE ${base}/${LOCATION}`, { status: 204 }],
    [
        "search a place",
        () => calls.places("Jalan Contoh"),
        `GET ${base}/places`,
        { status: 200, body: { items: [PLACE] } },
    ],
    ["ask the address of a point", () => calls.placeAt(AT), `GET ${base}/places/at`, { status: 200, body: PLACE_AT }],
    [
        "search a region",
        () => calls.regions("sosro"),
        `GET ${base}/regions`,
        { status: 200, body: { items: [REGION] } },
    ],
];

const EVERY_FUNCTION: [mode: "company" | "group", ...Case][] = [
    ...inMode(own, ownBase).map((one): [mode: "company", ...Case] => ["company", ...one]),
    ...inMode(prepared, groupBase(COMPANY)).map((one): [mode: "group", ...Case] => ["group", ...one]),
];

/** The name in the contract of a call such as "GET /hr/locations/<id>". */
const contractName = (call: string) =>
    call.replace(/(\/companies\/)[0-9a-f-]{36}/, "$1{company_id}").replace(LOCATION, "{location_id}") as Operation; // reason: the test below checks that it exists

describe.each(EVERY_FUNCTION)("%s mode: %s", (mode, _name, call, operation, answer, body) => {
    test("without a session: 401 and no API call (FQ04)", async () => {
        const api = useMockApi(KEYS);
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

    test("with every right except the one of its operation: 403 and no API call (FS01, FS12)", async () => {
        const name = contractName(operation);
        expect(Object.keys(operations)).toContain(name);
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
        const { calls } = answerWith(useMockApi(KEYS), { [operation]: answer });
        const { error } = await inRequest<unknown>(call);
        expect(error).toBeUndefined();
        expect(calls).toEqual([{ operation, companyId: mode === "company" ? COMPANY : null, body }]);
    });

    test.each([
        [404, "not_found"],
        [409, "stale_version"],
        [422, "validation_failed"],
        [500, "internal"],
    ] as const)(
        "the API answers %i: the mapped error, without the text of the API (FD03, FS06)",
        async (status, code) => {
            answerWith(useMockApi(KEYS), { [operation]: { status, body: refusal(code) } });
            const { error } = await inRequest<unknown>(call);
            expect(error).toMatchObject({ status, code });
            expect(String((error as Error).message)).not.toContain("internal text of the API");
        },
    );
});

test("a list sends its filters, its cursor, and 50 rows; it returns the named fields only (FD02, ui.md)", async () => {
    const extra = { ...RECORD, secret: "x" };
    const { searches } = answerWith(useMockApi(KEYS), {
        [`GET ${ownBase}`]: { status: 200, body: { items: [extra], next_cursor: "next-2" } },
    });
    const query = { q: "jkt", kind: "store", status: "active", sort: "-name", cursor: "next-1" } as const;
    const { value } = await inRequest(() => own.list(query));
    expect(value).toEqual({
        items: [
            {
                id: LOCATION,
                code: RECORD.code,
                name: RECORD.name,
                kind: "store",
                address: RECORD.address,
                regency_name: RECORD.regency_name,
                time_zone: "Asia/Jakarta",
                status: "active",
            },
        ],
        next_cursor: "next-2",
    });
    expect(Object.fromEntries(new URLSearchParams(searches[0]))).toEqual({ ...query, limit: "50" });
});

test("one Location, a place, and a region return the named fields only (FD02)", async () => {
    answerWith(useMockApi(KEYS), {
        [`GET ${ownBase}/${LOCATION}`]: { status: 200, body: { ...RECORD, secret: "x" } },
        [`GET ${ownBase}/places`]: { status: 200, body: { items: [{ ...PLACE, secret: "x" }] } },
        [`GET ${ownBase}/regions`]: { status: 200, body: { items: [{ ...REGION, secret: "x" }] } },
    });
    expect((await inRequest(() => own.read(LOCATION))).value).toEqual(RECORD);
    expect((await inRequest(() => own.places("Jalan Contoh"))).value).toEqual([PLACE]);
    expect((await inRequest(() => own.regions("sosro"))).value).toEqual([REGION]);
});

test("the address of a point: the point goes to the API, and the named fields come back (FD02)", async () => {
    const extra = { ...PLACE_AT, region: { ...REGION, secret: "x" }, secret: "x" };
    const { searches } = answerWith(useMockApi(KEYS), { [`GET ${ownBase}/places/at`]: { status: 200, body: extra } });
    expect((await inRequest(() => own.placeAt(AT))).value).toEqual(PLACE_AT);
    expect(Object.fromEntries(new URLSearchParams(searches[0]))).toEqual({
        latitude: "-7.79264",
        longitude: "110.365845",
    });
});

test("nothing found at a point is two nulls", async () => {
    const none = { address: null, region: null };
    answerWith(useMockApi(KEYS), { [`GET ${ownBase}/places/at`]: { status: 200, body: none } });
    expect((await inRequest(() => own.placeAt(AT))).value).toEqual(none);
});

test.each([
    ["own", own],
    ["prepared", prepared],
])("the shared fake API answers the address of a point, %s mode", async (_mode, calls) => {
    useMockApi(KEYS);
    const { value, error } = await inRequest(() => calls.placeAt(AT));
    expect(error).toBeUndefined();
    expect(value).toMatchObject({ address: expect.any(String), region: { district_code: expect.any(String) } });
});

test("a delete sends the version as a query parameter", async () => {
    const { searches } = answerWith(useMockApi(KEYS), { [`DELETE ${ownBase}/${LOCATION}`]: { status: 204 } });
    await inRequest(() => own.remove(LOCATION, versioned));
    expect(searches).toEqual(["?version=3"]);
});

test("the search text of an address travels in a POST body, never in a URL of the app (FS11)", () => {
    expect([searchPlacesFn.method, searchGroupPlacesFn.method]).toEqual(["POST", "POST"]);
});

test("a position travels in a POST body, never in a URL of the app (FS11)", () => {
    expect([placeAtFn.method, groupPlaceAtFn.method]).toEqual(["POST", "POST"]);
});

test.each([
    ["a latitude outside the globe", () => own.placeAt({ latitude: 90.1, longitude: 0 })],
    ["a longitude outside the globe", () => prepared.placeAt({ latitude: 0, longitude: -180.1 })],
    ["a coordinate as text", () => own.placeAt({ latitude: "-6.2", longitude: 106.8 } as never)],
    ["a short place search", () => own.places("ab")],
    ["a short region search", () => own.regions("ab")],
    ["a long region search", () => prepared.regions("a".repeat(65))],
    ["a Location without a name", () => own.add({ ...input, name: "" })],
    ["half a point", () => own.add({ ...input, point: { latitude: 1 } as never })],
    ["a change without a version", () => prepared.change(LOCATION, input as never)],
])("%s never reaches the API (FF05)", async (_name, call) => {
    const api = useMockApi(KEYS);
    expect((await inRequest<unknown>(call)).error).toBeDefined();
    expect(api.calls()).toHaveLength(0);
});

describe("query keys and the infinite list (FA06, FD04)", () => {
    const place = { mode: "company", companyId: COMPANY } as const;
    const inGroup = { mode: "group", companyId: OTHER_COMPANY } as const;

    test("each key carries the active context, then the Company", () => {
        expect(locationQueries.list(place, filters).queryKey).toEqual([
            "location",
            company(COMPANY),
            COMPANY,
            "list",
            filters,
        ]);
        expect(locationQueries.detail(inGroup, LOCATION).queryKey.slice(0, 3)).toEqual([
            "location",
            group,
            OTHER_COMPANY,
        ]);
    });

    test("one refresh reaches the list, the record, and the other mode (FD10)", () => {
        const client = new QueryClient();
        client.setQueryData(locationQueries.list(place, filters).queryKey, { pages: [], pageParams: [] });
        client.setQueryData(locationQueries.detail(place, LOCATION).queryKey, RECORD as never);
        const reached = locationKeys(COMPANY).flatMap((queryKey) => client.getQueryCache().findAll({ queryKey }));
        expect(reached).toHaveLength(2);
        expect(locationKeys(COMPANY)).toHaveLength(2);
    });

    test("the next page takes the cursor of the last one, and stops without one", () => {
        const options = locationQueries.list(place, filters);
        const next = options.getNextPageParam;
        expect(next({ items: [], next_cursor: "c2" }, [], undefined, [])).toBe("c2");
        expect(next({ items: [], next_cursor: null }, [], undefined, [])).toBeUndefined();
        expect(options.staleTime).toBe(30_000);
    });

    test("a region search starts at 3 characters", () => {
        expect(locationQueries.regions(place, "so ").enabled).toBe(false);
        expect(locationQueries.regions(place, "sos").enabled).toBe(true);
    });
});
