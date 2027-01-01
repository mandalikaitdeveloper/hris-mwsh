import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import {
    addGroupRole,
    getGroupRole,
    listGroupRoles,
    removeGroupRole,
    renameGroupRole,
    replaceGroupRoleKeys,
} from "./group-roles.server";
import { namedInput } from "./organization.schema";
import { replaceKeysInput } from "./rights.schema";

export const listGroupRolesFn = createServerFn()
    .middleware([operation("GET /hr/group/roles")])
    .validator(namedInput.read)
    .handler(({ context }) => listGroupRoles(context.api));

export const getGroupRoleFn = createServerFn()
    .middleware([operation("GET /hr/group/roles/{id}")])
    .validator(namedInput.one)
    .handler(({ data, context }) => getGroupRole(context.api, data.id));

export const addGroupRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/roles")])
    .validator(namedInput.add)
    .handler(({ data, context }) => addGroupRole(context.api, data.body));

export const renameGroupRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/group/roles/{id}")])
    .validator(namedInput.rename)
    .handler(({ data, context }) => renameGroupRole(context.api, data.id, data.body));

export const replaceGroupRoleKeysFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/group/roles/{id}/keys")])
    .validator(replaceKeysInput.group)
    .handler(({ data, context }) => replaceGroupRoleKeys(context.api, data.id, data.body));

export const removeGroupRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/roles/{id}")])
    .validator(namedInput.one)
    .handler(({ data, context }) => removeGroupRole(context.api, data.id));
