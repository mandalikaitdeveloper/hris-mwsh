/**
 * The import of Locations on the API (ADR 0030). The upload passes the bytes and reads no row: only the API knows what
 * a file holds.
 */
import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import { csvFile } from "#/server/report";
import type { CompanyContext, Existing } from "./import.schema";

type Schemas = components["schemas"];

/** The name of the file of the person stays here: it can hold a name (FS11). */
const FILE_NAME = "impor.csv";

/** Named fields only (FD02). */
const toColumn = ({ name, required, example, help }: Schemas["LocationImportColumnDTO"]) => ({
    name,
    required,
    example,
    help,
});
const toCompany = (company: Schemas["LocationImportCompanyDTO"]) => {
    const { id, code, name, status, failure, existing, wrong, wrong_on_update } = company;
    const { added, updated, unchanged, skipped } = company;
    return {
        id,
        code,
        name,
        status,
        failure,
        new: company.new,
        existing,
        wrong,
        wrong_on_update,
        added,
        updated,
        unchanged,
        skipped,
    };
};
const toWrongRow = ({ line, company_code, column, message, update_only }: Schemas["LocationImportRowDTO"]) => ({
    line,
    company_code,
    column,
    message,
    update_only,
});
const toImport = (answer: Schemas["LocationImportDTO"]) => {
    const { id, status, companies, rejected_rows, wrong, wrong_on_update, ignored_columns } = answer;
    return {
        id,
        status,
        companies: companies.map(toCompany),
        rejected_rows: rejected_rows.map(toWrongRow),
        wrong,
        wrong_on_update,
        ignored_columns,
    };
};
export type ImportColumn = ReturnType<typeof toColumn>;
export type Import = ReturnType<typeof toImport>;
export type ImportCompany = ReturnType<typeof toCompany>;
export type WrongRow = ReturnType<typeof toWrongRow>;

/** `openapi-fetch` types a multipart field as text, and sends the form that the serializer gives. */
function formOf(file: File) {
    const form = new FormData();
    form.set("file", file, FILE_NAME);
    return { body: { file: "" }, bodySerializer: () => form };
}

/** The import of the active Company. */
export function ownImports(api: Api, { companyId }: CompanyContext) {
    const header = { "X-Company-Id": companyId };
    const at = (import_id: string) => ({ header, path: { import_id } });
    return {
        columns: async () =>
            unwrap(await api.GET("/hr/locations/imports/columns", { params: { header } })).items.map(toColumn),
        template: async () =>
            csvFile(
                unwrap(await api.GET("/hr/locations/imports/template", { params: { header }, parseAs: "arrayBuffer" })),
            ),
        upload: async (file: File) =>
            toImport(unwrap(await api.POST("/hr/locations/imports", { params: { header }, ...formOf(file) }))),
        read: async (id: string) =>
            toImport(unwrap(await api.GET("/hr/locations/imports/{import_id}", { params: at(id) }))),
        start: async (id: string, existing: Existing) =>
            toImport(
                unwrap(
                    await api.POST("/hr/locations/imports/{import_id}/start", { params: at(id), body: { existing } }),
                ),
            ),
        rows: async (id: string) =>
            csvFile(
                unwrap(
                    await api.GET("/hr/locations/imports/{import_id}/rows", { params: at(id), parseAs: "arrayBuffer" }),
                ),
            ),
    };
}

/** One file for several Companies, from the Group mode (`location_setup:import`). */
export function groupImports(api: Api): ReturnType<typeof ownImports> {
    const at = (import_id: string) => ({ path: { import_id } });
    return {
        columns: async () => unwrap(await api.GET("/hr/group/locations/imports/columns")).items.map(toColumn),
        template: async () =>
            csvFile(unwrap(await api.GET("/hr/group/locations/imports/template", { parseAs: "arrayBuffer" }))),
        upload: async (file) => toImport(unwrap(await api.POST("/hr/group/locations/imports", formOf(file)))),
        read: async (id) =>
            toImport(unwrap(await api.GET("/hr/group/locations/imports/{import_id}", { params: at(id) }))),
        start: async (id, existing) =>
            toImport(
                unwrap(
                    await api.POST("/hr/group/locations/imports/{import_id}/start", {
                        params: at(id),
                        body: { existing },
                    }),
                ),
            ),
        rows: async (id) =>
            csvFile(
                unwrap(
                    await api.GET("/hr/group/locations/imports/{import_id}/rows", {
                        params: at(id),
                        parseAs: "arrayBuffer",
                    }),
                ),
            ),
    };
}
