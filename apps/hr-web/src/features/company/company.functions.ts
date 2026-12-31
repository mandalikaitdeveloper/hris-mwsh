import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { companyInput } from "./company.schema";
import {
    activateCompany,
    addCompany,
    changeCompany,
    changeOwnCompany,
    deactivateCompany,
    getCompany,
    getOwnCompany,
    listCompanies,
} from "./company.server";

export const listCompaniesFn = createServerFn()
    .middleware([operation("GET /hr/group/companies")])
    .validator(companyInput.list)
    .handler(({ data, context }) => listCompanies(context.api, data.search));

export const getCompanyFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/{company_id}")])
    .validator(companyInput.detail)
    .handler(({ data, context }) => getCompany(context.api, data.id));

export const addCompanyFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies")])
    .validator(companyInput.add)
    .handler(({ data, context }) => addCompany(context.api, data.body));

export const changeCompanyFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/group/companies/{company_id}")])
    .validator(companyInput.change)
    .handler(({ data, context }) => changeCompany(context.api, data.id, data.body));

export const deactivateCompanyFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/deactivate")])
    .validator(companyInput.deactivate)
    .handler(({ data, context }) => deactivateCompany(context.api, data.id, data.body));

export const activateCompanyFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/activate")])
    .validator(companyInput.activate)
    .handler(({ data, context }) => activateCompany(context.api, data.id, data.body));

export const getOwnCompanyFn = createServerFn()
    .middleware([operation("GET /hr/company")])
    .validator(companyInput.own)
    .handler(({ data, context }) => getOwnCompany(context.api, data.context));

export const changeOwnCompanyFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/company")])
    .validator(companyInput.changeOwn)
    .handler(({ data, context }) => changeOwnCompany(context.api, data.context, data.body));
