/** One pair of server functions per action: the guard of each names its operation (FS01). `account.mode.ts` picks. */
import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { groupPersonInput, personInput } from "./account.schema";
import { everyPerson, ownPeople } from "./account.server";

/** A POST, because the text holds names: a GET would write them into an address (FS11). */
export const searchPeopleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/accounts/search")])
    .validator(personInput.search)
    .handler(({ data, context }) => ownPeople(context.api, data.context).search(data.search));

export const searchGroupPeopleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/accounts/search")])
    .validator(groupPersonInput.search)
    .handler(({ data, context }) => everyPerson(context.api).search(data.search));

export const exportPeopleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/accounts/export")])
    .validator(personInput.report)
    .handler(({ data, context }) => ownPeople(context.api, data.context).exportCsv(data.report));

export const exportGroupPeopleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/accounts/export")])
    .validator(groupPersonInput.report)
    .handler(({ data, context }) => everyPerson(context.api).exportCsv(data.report));

export const printPeopleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/accounts/print")])
    .validator(personInput.report)
    .handler(({ data, context }) => ownPeople(context.api, data.context).print(data.report));

export const printGroupPeopleFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/accounts/print")])
    .validator(groupPersonInput.report)
    .handler(({ data, context }) => everyPerson(context.api).print(data.report));

export const getPersonFn = createServerFn()
    .middleware([operation("GET /hr/accounts/{id}")])
    .validator(personInput.one)
    .handler(({ data, context }) => ownPeople(context.api, data.context).read(data.id));

export const getGroupPersonFn = createServerFn()
    .middleware([operation("GET /hr/group/accounts/{id}")])
    .validator(groupPersonInput.one)
    .handler(({ data, context }) => everyPerson(context.api).read(data.id));

/** The answer holds the link once. The caller keeps it in the state of its component only. */
export const addPersonFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/accounts")])
    .validator(personInput.add)
    .handler(({ data, context }) => ownPeople(context.api, data.context).add(data.body));

export const addGroupPersonFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/accounts")])
    .validator(groupPersonInput.add)
    .handler(({ data, context }) => everyPerson(context.api).add(data.body));

export const changePersonFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/accounts/{id}")])
    .validator(personInput.change)
    .handler(({ data, context }) => ownPeople(context.api, data.context).change(data.id, data.body));

export const changeGroupPersonFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/group/accounts/{id}")])
    .validator(groupPersonInput.change)
    .handler(({ data, context }) => everyPerson(context.api).change(data.id, data.body));

export const giveRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/accounts/{id}/role")])
    .validator(personInput.giveRole)
    .handler(({ data, context }) => ownPeople(context.api, data.context).giveRole(data.id, data.body));

export const giveCompanyRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/group/accounts/{id}/companies/{company_id}/role")])
    .validator(groupPersonInput.giveRole)
    .handler(({ data, context }) => everyPerson(context.api).giveRole(data.id, data.company_id, data.body));

export const takeRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/accounts/{id}/role")])
    .validator(personInput.takeRole)
    .handler(({ data, context }) => ownPeople(context.api, data.context).takeRole(data.id, data.version));

export const takeCompanyRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/accounts/{id}/companies/{company_id}/role")])
    .validator(groupPersonInput.takeRole)
    .handler(({ data: { id, company_id, version, reason }, context }) =>
        everyPerson(context.api).takeRole(id, company_id, { version, reason }),
    );

export const giveGroupRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/group/accounts/{id}/group-role")])
    .validator(groupPersonInput.giveGroupRole)
    .handler(({ data, context }) => everyPerson(context.api).giveGroupRole(data.id, data.body));

export const takeGroupRoleFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/accounts/{id}/group-role")])
    .validator(groupPersonInput.takeGroupRole)
    .handler(({ data: { id, version, reason }, context }) =>
        everyPerson(context.api).takeGroupRole(id, { version, reason }),
    );

export const issueLinkFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/accounts/{id}/access-link")])
    .validator(personInput.one)
    .handler(({ data, context }) => ownPeople(context.api, data.context).issueLink(data.id));

export const issueGroupLinkFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/accounts/{id}/access-link")])
    .validator(groupPersonInput.one)
    .handler(({ data, context }) => everyPerson(context.api).issueLink(data.id));

export const endAccessFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/accounts/{id}/sessions/end")])
    .validator(personInput.one)
    .handler(({ data, context }) => ownPeople(context.api, data.context).endAccess(data.id));

export const endGroupAccessFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/accounts/{id}/sessions/end")])
    .validator(groupPersonInput.one)
    .handler(({ data, context }) => everyPerson(context.api).endAccess(data.id));

export const resetFactorFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/accounts/{id}/second-factor/reset")])
    .validator(groupPersonInput.one)
    .handler(({ data, context }) => everyPerson(context.api).resetFactor(data.id));

export const roleOptionsFn = createServerFn()
    .middleware([operation("GET /hr/organization/roles/options")])
    .validator(personInput.options)
    .handler(({ data, context }) => ownPeople(context.api, data.context).roleOptions(data.q));

export const companyRoleOptionsFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/{company_id}/organization/roles/options")])
    .validator(groupPersonInput.roleOptions)
    .handler(({ data, context }) => everyPerson(context.api).roleOptions(data.company_id, data.q));

export const groupRoleOptionsFn = createServerFn()
    .middleware([operation("GET /hr/group/roles/options")])
    .validator(groupPersonInput.options)
    .handler(({ data, context }) => everyPerson(context.api).groupRoleOptions(data.q));
