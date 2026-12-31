import type { components } from "@hris/api-client";
import { activeContext } from "@hris/web-core/active-context";
import { z } from "zod";

type Schemas = components["schemas"];

/** List state in the URL. A bad value falls back; it never breaks the page (FD04). A Company is no person (FS11). */
export const companySearch = z.object({
    q: z.string().trim().min(1).max(64).optional().catch(undefined),
    status: z.enum(["active", "inactive"]).optional().catch(undefined),
    cursor: z.string().max(2048).optional().catch(undefined),
});
export type CompanySearch = z.infer<typeof companySearch>;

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

/** The field of the status dialog. An empty choice is a text, so the inputs below check the list of the action. */
export const reasonForm = z.object({ reason: z.string().min(1, "Pilih alasan.") });
export type ReasonForm = z.infer<typeof reasonForm>;

/** Inputs of the server functions. Each one carries the active context (ADR 0008). */
const context = activeContext;
/** The own profile exists in the Company mode only. */
const inCompany = z.object({ kind: z.literal("company"), companyId: z.uuid() });
export type CompanyContext = z.infer<typeof inCompany>;
const id = z.uuid();
const version = z.int().positive();
const background = z.boolean().optional();
export const companyInput = {
    list: z.object({ context, search: companySearch }),
    detail: z.object({ context, id, background }),
    own: z.object({ context: inCompany, background }),
    add: z.object({ context, body: companyForm }),
    change: z.object({ context, id, body: companyForm.extend({ version }) }),
    changeOwn: z.object({ context: inCompany, body: profileForm.extend({ version }) }),
    deactivate: z.object({ context, id, body: z.object({ reason: deactivationReason, version }) }),
    activate: z.object({ context, id, body: z.object({ reason: activationReason, version }) }),
};
