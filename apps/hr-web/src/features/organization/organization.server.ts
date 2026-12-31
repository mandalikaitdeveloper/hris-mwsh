import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { ChangedDivision, CompanyContext, CompanyOptions, NewDivision, RoleForm } from "./organization.schema";

type Schemas = components["schemas"];

/** Only the fields that the screens use reach the browser (FD02). */
const toDivision = ({ id, parent_id, name, version }: Schemas["DivisionDTO"]) => ({ id, parent_id, name, version });
export const toPosition = ({ id, name, rank, version }: Schemas["PositionDTO"]) => ({ id, name, rank, version });
const toRole = (role: Schemas["CompanyRoleDTO"]) => {
    const { id, division_id, position_id, position_name, people_count, module_count, version } = role;
    return { id, division_id, position_id, position_name, people_count, module_count, version };
};
const toStructure = ({ divisions, roles, positions }: Schemas["OrganizationDTO"]) => ({
    divisions: divisions.map(toDivision),
    roles: roles.map(toRole),
    positions: positions.map(toPosition),
});
export type Division = ReturnType<typeof toDivision>;
export type CompanyRole = ReturnType<typeof toRole>;
export type Position = ReturnType<typeof toPosition>;
export type Structure = ReturnType<typeof toStructure>;

/** The structure of the active Company. */
export function ownStructure(api: Api, { companyId }: CompanyContext) {
    // The contract asks for the header by name. The API checks the Company on each call (S09).
    const header = { "X-Company-Id": companyId };
    const at = (id: string) => ({ header, path: { id } });
    return {
        read: async () => toStructure(unwrap(await api.GET("/hr/organization", { params: { header } }))),
        addDivision: async (body: NewDivision) =>
            toDivision(unwrap(await api.POST("/hr/organization/divisions", { params: { header }, body }))),
        changeDivision: async (id: string, body: ChangedDivision) =>
            toDivision(unwrap(await api.PATCH("/hr/organization/divisions/{id}", { params: at(id), body }))),
        removeDivision: async (id: string) => {
            unwrap(await api.DELETE("/hr/organization/divisions/{id}", { params: at(id) }));
        },
        addRole: async (body: RoleForm) =>
            toRole(unwrap(await api.POST("/hr/organization/roles", { params: { header }, body }))),
        removeRole: async (id: string) => {
            unwrap(await api.DELETE("/hr/organization/roles/{id}", { params: at(id) }));
        },
    };
}

/** The structure of one named Company, prepared from the Group mode. */
export function preparedStructure(api: Api, company_id: string): ReturnType<typeof ownStructure> {
    const params = { path: { company_id } };
    const at = (id: string) => ({ path: { company_id, id } });
    return {
        read: async () =>
            toStructure(unwrap(await api.GET("/hr/group/companies/{company_id}/organization", { params }))),
        addDivision: async (body) =>
            toDivision(
                unwrap(await api.POST("/hr/group/companies/{company_id}/organization/divisions", { params, body })),
            ),
        changeDivision: async (id, body) =>
            toDivision(
                unwrap(
                    await api.PATCH("/hr/group/companies/{company_id}/organization/divisions/{id}", {
                        params: at(id),
                        body,
                    }),
                ),
            ),
        removeDivision: async (id) => {
            unwrap(
                await api.DELETE("/hr/group/companies/{company_id}/organization/divisions/{id}", { params: at(id) }),
            );
        },
        addRole: async (body) =>
            toRole(unwrap(await api.POST("/hr/group/companies/{company_id}/organization/roles", { params, body }))),
        removeRole: async (id) => {
            unwrap(await api.DELETE("/hr/group/companies/{company_id}/organization/roles/{id}", { params: at(id) }));
        },
    };
}

/** At most 20 active Companies. `ids` finds the ones of an address, `q` searches. */
export async function listCompanyOptions(api: Api, query: CompanyOptions) {
    const querySerializer = { array: { style: "form", explode: false } } as const; // the contract joins `ids` by commas
    const { items } = unwrap(await api.GET("/hr/group/companies/options", { params: { query }, querySerializer }));
    return items.map(({ id, label, hint }) => ({ id, label, hint }));
}
export type CompanyOption = Awaited<ReturnType<typeof listCompanyOptions>>[number];
