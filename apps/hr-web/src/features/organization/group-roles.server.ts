import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { ChangedName, NameForm } from "./organization.schema";
import { type RoleRights, toHolder, toModule } from "./organization.server";
import type { ReplaceKeysBody } from "./rights.schema";

type Schemas = components["schemas"];

const toGroupRole = (role: Schemas["GroupRoleDTO"]) => {
    const { id, name, is_system, people_count, module_count, version } = role;
    return { id, name, is_system, people_count, module_count, version };
};
export type GroupRole = ReturnType<typeof toGroupRole>;

const toRights = (role: Schemas["GroupRoleRightsDTO"]): RoleRights => {
    const { id, name, is_system, is_own, keys, people_count, version } = role;
    const [modules, holders] = [role.modules.map(toModule), role.holders.map(toHolder)];
    return { id, name, is_system, is_own, modules, keys, people_count, holders, version };
};
const at = (id: string) => ({ params: { path: { id } } });

export const listGroupRoles = async (api: Api) => unwrap(await api.GET("/hr/group/roles")).items.map(toGroupRole);

export const getGroupRole = async (api: Api, id: string) =>
    toRights(unwrap(await api.GET("/hr/group/roles/{id}", at(id))));

export const addGroupRole = async (api: Api, body: NameForm) =>
    toGroupRole(unwrap(await api.POST("/hr/group/roles", { body })));

export const renameGroupRole = async (api: Api, id: string, body: ChangedName) =>
    toGroupRole(unwrap(await api.PATCH("/hr/group/roles/{id}", { ...at(id), body })));

export const replaceGroupRoleKeys = async (api: Api, id: string, body: ReplaceKeysBody) =>
    toRights(unwrap(await api.PUT("/hr/group/roles/{id}/keys", { ...at(id), body })));

export async function removeGroupRole(api: Api, id: string) {
    unwrap(await api.DELETE("/hr/group/roles/{id}", at(id)));
}
