import type { components, Division } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { DivisionForm, DivisionSearch } from "./division.schema";

type Schemas = components["schemas"];

/** Only the fields that the screens use reach the browser (FD02). */
const toRow = ({ id, name, status, version, employee_count }: Division) => ({
    id,
    name,
    status,
    version,
    employee_count,
});
export type DivisionRow = ReturnType<typeof toRow>;

/** The URL holds `sort` and `dir`; the API takes one value, `-name` for descending (D05). */
export async function listDivisions(api: Api, { sort, dir, ...rest }: DivisionSearch) {
    const query = { ...rest, sort: dir === "desc" ? (`-${sort}` as const) : sort };
    const page = unwrap(await api.GET("/hr/divisions", { params: { query } }));
    return { items: page.items.map(toRow), next_cursor: page.next_cursor };
}

export async function getDivision(api: Api, id: string) {
    return toRow(unwrap(await api.GET("/hr/divisions/{id}", { params: { path: { id } } })));
}

export async function createDivision(api: Api, body: DivisionForm) {
    return toRow(unwrap(await api.POST("/hr/divisions", { body })));
}

export async function updateDivision(api: Api, id: string, body: Schemas["UpdateDivisionRequest"]) {
    return toRow(unwrap(await api.PUT("/hr/divisions/{id}", { params: { path: { id } }, body })));
}

export async function deactivateDivision(
    api: Api,
    id: string,
    body: Schemas["DeactivateDivisionRequest"],
    idempotencyKey: string,
) {
    const params = { path: { id }, header: { "Idempotency-Key": idempotencyKey } };
    return toRow(unwrap(await api.POST("/hr/divisions/{id}/deactivate", { params, body })));
}
