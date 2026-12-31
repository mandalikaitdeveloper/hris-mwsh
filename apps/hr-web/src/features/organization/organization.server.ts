import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { ChangedDivision, CompanyContext, CompanyOptions, NewDivision, RoleForm } from "./organization.schema";
import { roleName } from "./organization.tree";
import type { ReplaceKeysBody } from "./rights.schema";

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
const toRight = ({ key, label, help, requires, grantable }: Schemas["RightDTO"]) => ({
    key,
    label,
    help,
    requires,
    grantable,
});
export const toModule = ({ label, levels, actions }: Schemas["RightsModuleDTO"]) => ({
    label,
    levels: levels.map(toRight),
    actions: actions.map(toRight),
});
export const toHolder = ({ account_id, name, username }: Schemas["RoleHolderDTO"]) => ({ account_id, name, username });
export type RightsModule = ReturnType<typeof toModule>;

/** One shape for a Jabatan and for a Group role, so one editor serves both. */
export type RoleRights = {
    id: string;
    name: string;
    /** Nobody changes the system role (AB5). */
    is_system: boolean;
    is_own: boolean;
    modules: RightsModule[];
    keys: string[];
    people_count: number;
    /** At most 20. */
    holders: ReturnType<typeof toHolder>[];
    version: number;
};
const toRoleRights = (role: Schemas["CompanyRoleRightsDTO"]): RoleRights => {
    const { id, is_own, keys, people_count, version } = role;
    const [modules, holders] = [role.modules.map(toModule), role.holders.map(toHolder)];
    const name = roleName(role.division_name, role.position_name);
    return { id, name, is_system: false, is_own, modules, keys, people_count, holders, version };
};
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
        readRole: async (id: string) =>
            toRoleRights(unwrap(await api.GET("/hr/organization/roles/{id}", { params: at(id) }))),
        replaceKeys: async (id: string, body: ReplaceKeysBody) =>
            toRoleRights(unwrap(await api.PUT("/hr/organization/roles/{id}/keys", { params: at(id), body }))),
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
        readRole: async (id) =>
            toRoleRights(
                unwrap(await api.GET("/hr/group/companies/{company_id}/organization/roles/{id}", { params: at(id) })),
            ),
        replaceKeys: async (id, body) =>
            toRoleRights(
                unwrap(
                    await api.PUT("/hr/group/companies/{company_id}/organization/roles/{id}/keys", {
                        params: at(id),
                        body,
                    }),
                ),
            ),
    };
}

/** At most 20 active Companies. `ids` finds the ones of an address, `q` searches. */
export async function listCompanyOptions(api: Api, query: CompanyOptions) {
    const querySerializer = { array: { style: "form", explode: false } } as const; // the contract joins `ids` by commas
    const { items } = unwrap(await api.GET("/hr/group/companies/options", { params: { query }, querySerializer }));
    return items.map(({ id, label, hint }) => ({ id, label, hint }));
}
export type CompanyOption = Awaited<ReturnType<typeof listCompanyOptions>>[number];
