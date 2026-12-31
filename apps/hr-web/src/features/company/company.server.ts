import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { z } from "zod";
import type { CompanyContext, CompanyForm, companyInput, CompanySearch } from "./company.schema";

type Schemas = components["schemas"];
type Body<K extends "change" | "changeOwn" | "deactivate" | "activate"> = z.infer<(typeof companyInput)[K]>["body"];

const PAGE_SIZE = 20;

const toRow = ({ id, code, name, status }: Schemas["CompanySummaryDTO"]) => ({ id, code, name, status });
const toRecord = ({ id, code, name, address, phone, email, status, version }: Schemas["CompanyDTO"]) => ({
    id,
    code,
    name,
    address,
    phone,
    email,
    status,
    version,
});
export type CompanyRow = ReturnType<typeof toRow>;
export type CompanyRecord = ReturnType<typeof toRecord>;

/** The contract asks for the header by name. The API checks the Company on each call (S09). */
const inside = ({ companyId }: CompanyContext) => ({ params: { header: { "X-Company-Id": companyId } } });
const at = (company_id: string) => ({ params: { path: { company_id } } });

export async function listCompanies(api: Api, search: CompanySearch) {
    const query = { ...search, limit: PAGE_SIZE };
    const page = unwrap(await api.GET("/hr/group/companies", { params: { query } }));
    return { items: page.items.map(toRow), next_cursor: page.next_cursor };
}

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
