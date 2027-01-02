import type { components } from "@hris/api-client";
import { activeContext } from "@hris/web-core/active-context";
import { z } from "zod";
import { addressPlace, queryPlace, toPlace } from "#/lib/list-place";

type Schemas = components["schemas"];

/** The columns that the API sorts. Each one is the id of its column in the table. */
const sort = z.enum(["code", "-code", "name", "-name", "status", "-status"]) satisfies z.ZodType<
    Schemas["CompanyReport"]["sort"]
>;
const status = z.enum(["active", "inactive"]);

/** List state in the URL. A bad value falls back; it never breaks the page (FD04). A Company is no person (FS11). */
export const companySearch = z.object({
    q: z.string().trim().min(1).max(64).optional().catch(undefined),
    status: status.optional().catch(undefined),
    sort: sort.optional().catch(undefined),
    ...addressPlace,
});
export type CompanySearch = z.infer<typeof companySearch>;

const filters = { q: z.string().trim().max(64).optional(), status: status.optional(), sort };
const companyQuery = z.object({ ...filters, ...queryPlace });
export type CompanyQuery = z.infer<typeof companyQuery>;
/** The query of the list: the address with its defaults. */
export const toQuery = ({ q, status, sort = "name", ...place }: CompanySearch): CompanyQuery => ({
    q,
    status,
    sort,
    ...toPlace(place),
});

/** A CSV or a print: every row of the filter, or the selected rows (`ids`). */
export const companyReport = z.object({
    ...filters,
    ids: z.array(z.uuid()).max(5000).optional(),
    columns: z.array(z.enum(["code", "name", "status"])),
}) satisfies z.ZodType<Schemas["CompanyReport"]>;
export type CompanyReport = z.infer<typeof companyReport>;
/** The report of the list on the screen. `parse` drops its page. */
export const toReport = (query: CompanyQuery, ids: string[], columns: string[]) =>
    companyReport.parse({ ...query, ids: ids.length > 0 ? ids : undefined, columns });

const isEmail = (value: string) => z.email().safeParse(value).success;

const profile = {
    name: z.string().trim().min(1, "Nama wajib diisi.").max(200, "Nama maksimal 200 karakter."),
    address: z.string().trim().max(500, "Alamat maksimal 500 karakter."),
    phone: z.string().trim().max(30, "Telepon maksimal 30 karakter."),
    email: z
        .string()
        .trim()
        .max(254, "Email maksimal 254 karakter.")
        .refine((value) => value === "" || isEmail(value), "Isi email seperti nama@perusahaan.co.id."),
};

/** The Company mode sends no code: only a Group right changes it (BR3). An empty contact removes it. */
export const profileForm = z.object(profile) satisfies z.ZodType<Omit<Schemas["CompanyProfileInput"], "version">>;
export type ProfileForm = z.infer<typeof profileForm>;

export const companyForm = z.object({
    code: z.string().trim().min(1, "Kode wajib diisi.").max(20, "Kode maksimal 20 karakter."),
    ...profile,
}) satisfies z.ZodType<Schemas["CompanyInput"]>;
export type CompanyForm = z.infer<typeof companyForm>;

export const deactivationReason = z.enum([
    "operations_ended",
    "operations_paused",
    "wrong_data",
    "other",
]) satisfies z.ZodType<Schemas["CompanyDeactivationInput"]["reason"]>;

export const activationReason = z.enum(["operations_resumed", "wrong_deactivation", "other"]) satisfies z.ZodType<
    Schemas["CompanyActivationInput"]["reason"]
>;

/** The API checks the bytes. This is the kind that the browser reads from the name of the file. */
export const logoKind = z.enum(["image/jpeg", "image/png"]) satisfies z.ZodType<
    Schemas["CompanyLogoUploadInput"]["content_type"]
>;
/** No maximum: the API answers 413, and its limit is the only one (FA12). */
const logoFile = z.object({ content_type: logoKind, size: z.int().positive() }) satisfies z.ZodType<
    Schemas["CompanyLogoUploadInput"]
>;

/** The field of the status dialog. An empty choice is a text, so the inputs below check the list of the action. */
export const reasonForm = z.object({ reason: z.string().min(1, "Pilih alasan.") });
export type ReasonForm = z.infer<typeof reasonForm>;

/** One name for the whole Group (BR1). */
export const groupNameForm = z.object({ name: profile.name }) satisfies z.ZodType<
    Omit<Schemas["GroupProfileInput"], "version">
>;
export type GroupNameForm = z.infer<typeof groupNameForm>;

/** Inputs of the server functions. Each one carries the active context (ADR 0008). */
const context = activeContext;
/** The own profile exists in the Company mode only. */
const inCompany = z.object({ kind: z.literal("company"), companyId: z.uuid() });
export type CompanyContext = z.infer<typeof inCompany>;
const id = z.uuid();
const version = z.int().positive();
const inGroup = z.object({ kind: z.literal("group") });
const background = z.boolean().optional();
export const companyInput = {
    setup: z.object({ context: inGroup }),
    groupProfile: z.object({ context: inGroup, background }),
    // The first save sends version 0.
    changeGroupProfile: z.object({ context: inGroup, body: groupNameForm.extend({ version: z.int().nonnegative() }) }),
    list: z.object({ context, search: companyQuery }),
    report: z.object({ context: inGroup, report: companyReport }),
    detail: z.object({ context, id, background }),
    own: z.object({ context: inCompany, background }),
    add: z.object({ context, body: companyForm }),
    change: z.object({ context, id, body: companyForm.extend({ version }) }),
    changeOwn: z.object({ context: inCompany, body: profileForm.extend({ version }) }),
    deactivate: z.object({ context, id, body: z.object({ reason: deactivationReason, version }) }),
    activate: z.object({ context, id, body: z.object({ reason: activationReason, version }) }),
    startLogo: z.object({ context, id, body: logoFile }),
    completeLogo: z.object({ context, id, upload_id: id }),
    removeLogo: z.object({ context, id }),
    startOwnLogo: z.object({ context: inCompany, body: logoFile }),
    completeOwnLogo: z.object({ context: inCompany, upload_id: id }),
    removeOwnLogo: z.object({ context: inCompany }),
};
