import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { companyInput } from "./company.schema";
import {
    activateCompany,
    addCompany,
    changeCompany,
    changeGroupProfile,
    changeOwnCompany,
    completeLogo,
    completeOwnLogo,
    deactivateCompany,
    exportCompanies,
    getCompany,
    getGroupProfile,
    getGroupSetup,
    getOwnCompany,
    listCompanies,
    printCompanies,
    removeLogo,
    removeOwnLogo,
    startLogo,
    startOwnLogo,
} from "./company.server";

export const getGroupSetupFn = createServerFn()
    .middleware([operation("GET /hr/group/setup")])
    .validator(companyInput.setup)
    .handler(({ context }) => getGroupSetup(context.api));

export const getGroupProfileFn = createServerFn()
    .middleware([operation("GET /hr/group/profile")])
    .validator(companyInput.groupProfile)
    .handler(({ context }) => getGroupProfile(context.api));

export const changeGroupProfileFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/group/profile")])
    .validator(companyInput.changeGroupProfile)
    .handler(({ data, context }) => changeGroupProfile(context.api, data.body));

export const listCompaniesFn = createServerFn()
    .middleware([operation("GET /hr/group/companies")])
    .validator(companyInput.list)
    .handler(({ data, context }) => listCompanies(context.api, data.search));

export const exportCompaniesFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/export")])
    .validator(companyInput.report)
    .handler(({ data, context }) => exportCompanies(context.api, data.report));

export const printCompaniesFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/print")])
    .validator(companyInput.report)
    .handler(({ data, context }) => printCompanies(context.api, data.report));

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

/** The signed address of a start goes to the browser, because only the browser sends the file (ADR 0024). */
export const startLogoFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/logo/uploads")])
    .validator(companyInput.startLogo)
    .handler(({ data, context }) => startLogo(context.api, data.id, data.body));

export const completeLogoFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/logo/uploads/{upload_id}/complete")])
    .validator(companyInput.completeLogo)
    .handler(({ data, context }) => completeLogo(context.api, data.id, data.upload_id));

export const removeLogoFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/companies/{company_id}/logo")])
    .validator(companyInput.removeLogo)
    .handler(({ data, context }) => removeLogo(context.api, data.id));

export const startOwnLogoFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/company/logo/uploads")])
    .validator(companyInput.startOwnLogo)
    .handler(({ data, context }) => startOwnLogo(context.api, data.context, data.body));

export const completeOwnLogoFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/company/logo/uploads/{upload_id}/complete")])
    .validator(companyInput.completeOwnLogo)
    .handler(({ data, context }) => completeOwnLogo(context.api, data.context, data.upload_id));

export const removeOwnLogoFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/company/logo")])
    .validator(companyInput.removeOwnLogo)
    .handler(({ data, context }) => removeOwnLogo(context.api, data.context));
