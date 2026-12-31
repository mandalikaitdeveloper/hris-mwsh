/** One pair of server functions per action: the guard of each names its operation (FS01). `organization.mode.ts` picks. */
import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { companyOptionsInput, groupStructureInput, structureInput } from "./organization.schema";
import { listCompanyOptions, ownStructure, preparedStructure } from "./organization.server";
import { replaceKeysInput } from "./rights.schema";

export const getStructureFn = createServerFn()
    .middleware([operation("GET /hr/organization")])
    .validator(structureInput.read)
    .handler(({ data, context }) => ownStructure(context.api, data.context).read());

export const getGroupStructureFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/{company_id}/organization")])
    .validator(groupStructureInput.read)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).read());

export const addDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/organization/divisions")])
    .validator(structureInput.addDivision)
    .handler(({ data, context }) => ownStructure(context.api, data.context).addDivision(data.body));

export const addGroupDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/organization/divisions")])
    .validator(groupStructureInput.addDivision)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).addDivision(data.body));

export const changeDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/organization/divisions/{id}")])
    .validator(structureInput.changeDivision)
    .handler(({ data, context }) => ownStructure(context.api, data.context).changeDivision(data.id, data.body));

export const changeGroupDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/group/companies/{company_id}/organization/divisions/{id}")])
    .validator(groupStructureInput.changeDivision)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).changeDivision(data.id, data.body));

export const removeDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/organization/divisions/{id}")])
    .validator(structureInput.one)
    .handler(({ data, context }) => ownStructure(context.api, data.context).removeDivision(data.id));

export const removeGroupDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/companies/{company_id}/organization/divisions/{id}")])
    .validator(groupStructureInput.one)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).removeDivision(data.id));

export const addRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/organization/roles")])
    .validator(structureInput.addRole)
    .handler(({ data, context }) => ownStructure(context.api, data.context).addRole(data.body));

export const addGroupCompanyRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/organization/roles")])
    .validator(groupStructureInput.addRole)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).addRole(data.body));

export const removeRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/organization/roles/{id}")])
    .validator(structureInput.one)
    .handler(({ data, context }) => ownStructure(context.api, data.context).removeRole(data.id));

export const removeGroupCompanyRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/companies/{company_id}/organization/roles/{id}")])
    .validator(groupStructureInput.one)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).removeRole(data.id));

export const getRoleFn = createServerFn()
    .middleware([operation("GET /hr/organization/roles/{id}")])
    .validator(structureInput.one)
    .handler(({ data, context }) => ownStructure(context.api, data.context).readRole(data.id));

export const getGroupCompanyRoleFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/{company_id}/organization/roles/{id}")])
    .validator(groupStructureInput.one)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).readRole(data.id));

export const replaceRoleKeysFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/organization/roles/{id}/keys")])
    .validator(replaceKeysInput.company)
    .handler(({ data, context }) => ownStructure(context.api, data.context).replaceKeys(data.id, data.body));

export const replaceGroupCompanyRoleKeysFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/group/companies/{company_id}/organization/roles/{id}/keys")])
    .validator(replaceKeysInput.prepared)
    .handler(({ data, context }) => preparedStructure(context.api, data.companyId).replaceKeys(data.id, data.body));

export const companyOptionsFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/options")])
    .validator(companyOptionsInput)
    .handler(({ data: { q, ids }, context }) => listCompanyOptions(context.api, { q, ids }));
