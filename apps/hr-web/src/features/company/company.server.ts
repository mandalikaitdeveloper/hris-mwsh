import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { z } from "zod";
import { csvFile, toPrint } from "#/server/report";
import type { CompanyContext, CompanyForm, companyInput, CompanyQuery, CompanyReport } from "./company.schema";

type Schemas = components["schemas"];
type Body<K extends "changeGroupProfile" | "change" | "changeOwn" | "deactivate" | "activate" | "startLogo"> = z.infer<
    (typeof companyInput)[K]
>["body"];

const toRow = ({ id, code, name, logo_url, status }: Schemas["CompanySummaryDTO"]) => ({
    id,
    code,
    name,
    logo_url,
    status,
});
const toRecord = ({ id, code, name, address, phone, email, logo_url, status, version }: Schemas["CompanyDTO"]) => ({
    id,
    code,
    name,
    address,
    phone,
    email,
    logo_url,
    status,
    version,
});
const toNamed = ({ id, name }: Schemas["SetupCompanyDTO"]) => ({ id, name });
const toSetup = (setup: Schemas["GroupSetupDTO"]) => ({
    group_name: setup.group_name,
    active_companies: setup.active_companies,
    without_structure: setup.without_structure.map(toNamed),
    without_people: setup.without_people.map(toNamed),
    without_locations: setup.without_locations.map(toNamed),
});
const toGroupProfile = ({ name, version }: Schemas["GroupProfileDTO"]) => ({ name, version });
export type GroupSetup = ReturnType<typeof toSetup>;
export type GroupProfile = ReturnType<typeof toGroupProfile>;
/** The one PUT of the browser to the storage. */
const toTransfer = ({ id, url, headers }: Schemas["CompanyLogoUploadDTO"]) => ({ id, url, headers });
export type CompanyRow = ReturnType<typeof toRow>;
export type CompanyRecord = ReturnType<typeof toRecord>;

/** The contract asks for the header by name. The API checks the Company on each call (S09). */
const inside = ({ companyId }: CompanyContext) => ({ params: { header: { "X-Company-Id": companyId } } });
const at = (company_id: string) => ({ params: { path: { company_id } } });

export const getGroupSetup = async (api: Api) => toSetup(unwrap(await api.GET("/hr/group/setup")));

export const getGroupProfile = async (api: Api) => toGroupProfile(unwrap(await api.GET("/hr/group/profile")));

export const changeGroupProfile = async (api: Api, body: Body<"changeGroupProfile">) =>
    toGroupProfile(unwrap(await api.PUT("/hr/group/profile", { body })));

export async function listCompanies(api: Api, query: CompanyQuery) {
    const page = unwrap(await api.GET("/hr/group/companies", { params: { query } }));
    return { items: page.items.map(toRow), total: page.total };
}

export const exportCompanies = async (api: Api, body: CompanyReport) =>
    csvFile(unwrap(await api.POST("/hr/group/companies/export", { body, parseAs: "arrayBuffer" })));

export const printCompanies = async (api: Api, body: CompanyReport) =>
    toPrint(unwrap(await api.POST("/hr/group/companies/print", { body })));

export const getCompany = async (api: Api, id: string) =>
    toRecord(unwrap(await api.GET("/hr/group/companies/{company_id}", at(id))));

export const addCompany = async (api: Api, body: CompanyForm) =>
    toRecord(unwrap(await api.POST("/hr/group/companies", { body })));

export const changeCompany = async (api: Api, id: string, body: Body<"change">) =>
    toRecord(unwrap(await api.PATCH("/hr/group/companies/{company_id}", { ...at(id), body })));

export const deactivateCompany = async (api: Api, id: string, body: Body<"deactivate">) =>
    toRecord(unwrap(await api.POST("/hr/group/companies/{company_id}/deactivate", { ...at(id), body })));

export const activateCompany = async (api: Api, id: string, body: Body<"activate">) =>
    toRecord(unwrap(await api.POST("/hr/group/companies/{company_id}/activate", { ...at(id), body })));

export const getOwnCompany = async (api: Api, context: CompanyContext) =>
    toRecord(unwrap(await api.GET("/hr/company", inside(context))));

export const changeOwnCompany = async (api: Api, context: CompanyContext, body: Body<"changeOwn">) =>
    toRecord(unwrap(await api.PATCH("/hr/company", { ...inside(context), body })));

export const startLogo = async (api: Api, id: string, body: Body<"startLogo">) =>
    toTransfer(unwrap(await api.POST("/hr/group/companies/{company_id}/logo/uploads", { ...at(id), body })));

export const completeLogo = async (api: Api, company_id: string, upload_id: string) => {
    const params = { path: { company_id, upload_id } };
    return toRecord(
        unwrap(await api.POST("/hr/group/companies/{company_id}/logo/uploads/{upload_id}/complete", { params })),
    );
};

export async function removeLogo(api: Api, id: string) {
    unwrap(await api.DELETE("/hr/group/companies/{company_id}/logo", at(id)));
}

export const startOwnLogo = async (api: Api, context: CompanyContext, body: Body<"startLogo">) =>
    toTransfer(unwrap(await api.POST("/hr/company/logo/uploads", { ...inside(context), body })));

export const completeOwnLogo = async (api: Api, context: CompanyContext, upload_id: string) => {
    const params = { ...inside(context).params, path: { upload_id } };
    return toRecord(unwrap(await api.POST("/hr/company/logo/uploads/{upload_id}/complete", { params })));
};

export async function removeOwnLogo(api: Api, context: CompanyContext) {
    unwrap(await api.DELETE("/hr/company/logo", inside(context)));
}
