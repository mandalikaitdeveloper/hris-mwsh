/**
 * The one place that knows the two modes of the structure. A mode decides the operations and the addresses; every
 * component takes a `Place` and stays the same.
 */
import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import type { can } from "@hris/web-core/rights";
import { linkOptions } from "@tanstack/react-router";
import {
    addDivisionFn,
    addGroupCompanyRoleFn,
    addGroupDivisionFn,
    addRoleFn,
    changeDivisionFn,
    changeGroupDivisionFn,
    getGroupCompanyRoleFn,
    getGroupStructureFn,
    getRoleFn,
    getStructureFn,
    removeDivisionFn,
    removeGroupCompanyRoleFn,
    removeGroupDivisionFn,
    removeRoleFn,
    replaceGroupCompanyRoleKeysFn,
    replaceRoleKeysFn,
} from "./organization.functions";
import type { ChangedDivision, NewDivision, RoleForm } from "./organization.schema";
import type { ReplaceKeysBody } from "./rights.schema";

/** Whose structure a screen shows, and from which mode. */
export type Place = { mode: ActiveContext["kind"]; companyId: string };
type Operation = Parameters<typeof can>[1];
type ReadOptions = { signal?: AbortSignal; background?: boolean };

export const contextOf = ({ mode, companyId }: Place): ActiveContext => (mode === "group" ? group : company(companyId));

const OPERATIONS = {
    company: {
        read: "GET /hr/organization",
        addDivision: "POST /hr/organization/divisions",
        changeDivision: "PATCH /hr/organization/divisions/{id}",
        removeDivision: "DELETE /hr/organization/divisions/{id}",
        addRole: "POST /hr/organization/roles",
        removeRole: "DELETE /hr/organization/roles/{id}",
        readRole: "GET /hr/organization/roles/{id}",
        replaceKeys: "PUT /hr/organization/roles/{id}/keys",
    },
    group: {
        read: "GET /hr/group/companies/{company_id}/organization",
        addDivision: "POST /hr/group/companies/{company_id}/organization/divisions",
        changeDivision: "PATCH /hr/group/companies/{company_id}/organization/divisions/{id}",
        removeDivision: "DELETE /hr/group/companies/{company_id}/organization/divisions/{id}",
        addRole: "POST /hr/group/companies/{company_id}/organization/roles",
        removeRole: "DELETE /hr/group/companies/{company_id}/organization/roles/{id}",
        readRole: "GET /hr/group/companies/{company_id}/organization/roles/{id}",
        replaceKeys: "PUT /hr/group/companies/{company_id}/organization/roles/{id}/keys",
    },
} as const satisfies Record<ActiveContext["kind"], Record<string, Operation>>;

export const operationsOf = ({ mode }: Place) => OPERATIONS[mode];

/** The address of the structure, and of the rights page of one Jabatan. */
export const structureLink = ({ mode, companyId }: Place) =>
    mode === "group"
        ? linkOptions({ to: "/group/organization", search: { company: companyId } })
        : linkOptions({ to: "/c/$companyId/organization", params: { companyId } });
export const roleLink = ({ mode, companyId }: Place, roleId: string) =>
    mode === "group"
        ? linkOptions({
              to: "/group/organization/roles/$roleId",
              params: { roleId },
              search: { company: companyId },
          })
        : linkOptions({ to: "/c/$companyId/organization/roles/$roleId", params: { companyId, roleId } });

function ownCalls(companyId: string) {
    const context = { kind: "company", companyId } as const;
    return {
        read: ({ signal, background }: ReadOptions = {}) => getStructureFn({ data: { context, background }, signal }),
        addDivision: (body: NewDivision) => addDivisionFn({ data: { context, body } }),
        changeDivision: (id: string, body: ChangedDivision) => changeDivisionFn({ data: { context, id, body } }),
        removeDivision: (id: string) => removeDivisionFn({ data: { context, id } }),
        addRole: (body: RoleForm) => addRoleFn({ data: { context, body } }),
        removeRole: (id: string) => removeRoleFn({ data: { context, id } }),
        readRole: (id: string, { signal, background }: ReadOptions = {}) =>
            getRoleFn({ data: { context, id, background }, signal }),
        replaceKeys: (id: string, body: ReplaceKeysBody) => replaceRoleKeysFn({ data: { context, id, body } }),
    };
}

function preparedCalls(companyId: string): ReturnType<typeof ownCalls> {
    const at = { context: { kind: "group" }, companyId } as const;
    return {
        read: ({ signal, background } = {}) => getGroupStructureFn({ data: { ...at, background }, signal }),
        addDivision: (body) => addGroupDivisionFn({ data: { ...at, body } }),
        changeDivision: (id, body) => changeGroupDivisionFn({ data: { ...at, id, body } }),
        removeDivision: (id) => removeGroupDivisionFn({ data: { ...at, id } }),
        addRole: (body) => addGroupCompanyRoleFn({ data: { ...at, body } }),
        removeRole: (id) => removeGroupCompanyRoleFn({ data: { ...at, id } }),
        readRole: (id, { signal, background } = {}) =>
            getGroupCompanyRoleFn({ data: { ...at, id, background }, signal }),
        replaceKeys: (id, body) => replaceGroupCompanyRoleKeysFn({ data: { ...at, id, body } }),
    };
}

export const structureCalls = ({ mode, companyId }: Place) =>
    mode === "group" ? preparedCalls(companyId) : ownCalls(companyId);
