import type { components } from "@hris/api-client";
import { z } from "zod";
import { inCompany, inGroup, version } from "#/features/organization/organization.schema";
import { changeReason } from "#/features/organization/rights.schema";
import { addressPlace, queryPlace, toPlace } from "#/lib/list-place";
import { PEOPLE_TEXT } from "./account.labels";

type Schemas = components["schemas"];

const accessState = z.enum(["no_password", "active", "closed"]) satisfies z.ZodType<
    Schemas["AccountRowDTO"]["access_state"]
>;

/** The columns that the API sorts. Each one is the id of its column in the table. */
const sort = z.enum(["username", "-username", "name", "-name"]) satisfies z.ZodType<Schemas["AccountSearch"]["sort"]>;

/** List state in the URL (FD04). The search text holds names, so it is not a part of it (FS11). */
export const peopleSearch = z.object({
    /** Group mode only: people with a Jabatan in this Company. */
    company: z.uuid().optional().catch(undefined),
    access: accessState.optional().catch(undefined),
    sort: sort.optional().catch(undefined),
    ...addressPlace,
});
export type PeopleSearch = z.infer<typeof peopleSearch>;

const isEmail = (value: string) => z.email().safeParse(value).success;
const profile = {
    name: z.string().trim().min(1, "Nama wajib diisi.").max(200, "Nama maksimal 200 karakter."),
    email: z
        .string()
        .trim()
        .max(254, "Email maksimal 254 karakter.")
        .refine((value) => value === "" || isEmail(value), "Isi email seperti nama@perusahaan.co.id."),
};
const roleId = z.uuid("Pilih jabatan.");

export const personForm = z.object(profile);
export type PersonForm = z.infer<typeof personForm>;

export const newPersonForm = z.object({ ...profile, role_id: roleId }) satisfies z.ZodType<Schemas["NewAccount"]>;
export type NewPersonForm = z.infer<typeof newPersonForm>;

/** The name of the Company is for the page. The request leaves it out. */
export const groupPersonFields = z.object({
    ...profile,
    roles: z.array(z.object({ company_id: z.uuid(), company_name: z.string(), role_id: roleId })).max(100),
    group_role_id: z.union([z.literal(""), z.uuid()]),
    reason: z.string().refine((value) => changeReason.safeParse(value).success, "Pilih alasan."),
});
/**
 * For the button. The rule spans two fields, and a form checks one at a time, so in the resolver an old message would stay
 * at the first field after a change of the second.
 */
export const newGroupPersonForm = groupPersonFields.refine(
    ({ roles, group_role_id }) => roles.length > 0 || group_role_id !== "",
    {
        path: ["roles"],
        message: PEOPLE_TEXT.needsRole,
        when: () => true, // also while another field is open, so the line above the button names every one (DS-O04)
    },
);
export type NewGroupPersonForm = z.infer<typeof newGroupPersonForm>;

/** A Jabatan in one Company. The Group mode also needs a reason (BR18). */
const roleFields = { company_id: z.uuid("Pilih perusahaan."), role_id: roleId };
const reason = newGroupPersonForm.shape.reason;
export const companyRoleForm = z.object({ ...roleFields, reason: z.string() });
export const preparedRoleForm = z.object({ ...roleFields, reason });
export type CompanyRoleForm = z.infer<typeof companyRoleForm>;
export const groupRoleForm = z.object({ group_role_id: z.uuid("Pilih role."), reason });
export type GroupRoleForm = z.infer<typeof groupRoleForm>;
export const reasonForm = z.object({ reason });
export type ReasonForm = z.infer<typeof reasonForm>;

type Base = { name: string; email: string | null; name_from_employee: boolean; version: number };

/** A missing field stays as it is. A sent email counts in the limit of the API, so an unchanged one is not sent. */
export function changedFields(base: Base, { name, email }: PersonForm): ChangePersonBody {
    return {
        ...(!base.name_from_employee && name !== base.name && { name }),
        ...(email !== (base.email ?? "") && { email }),
        version: base.version,
    };
}

/** Inputs of the server functions. Each one carries the active context (ADR 0008). */
const id = z.uuid();
const filters = { q: z.string().trim().max(64).optional(), access: accessState.optional(), sort };
const list = { ...filters, ...queryPlace };
const change = z.object({
    name: profile.name.optional(),
    email: profile.email.optional(),
    version,
}) satisfies z.ZodType<Schemas["AccountChange"]>;
export type ChangePersonBody = z.infer<typeof change>;

const companySearch = z.object(list);
const groupSearch = z.object({ ...list, company_id: id.optional() });
export type PeopleQuery = z.infer<typeof groupSearch>;

/** A CSV or a print: every row of the filter, or the selected rows (`ids`). */
const companyReport = z.object({
    ...filters,
    ids: z.array(id).max(5000).optional(),
    columns: z.array(z.enum(["username", "name", "role", "access"])),
}) satisfies z.ZodType<Schemas["AccountReport"]>;
export const peopleReport = companyReport.extend({ company_id: id.optional() }) satisfies z.ZodType<
    Schemas["GroupAccountReport"]
>;
export type PeopleReport = z.infer<typeof peopleReport>;
/** The report of the list on the screen. `parse` drops its page. */
export const toReport = (query: PeopleQuery, ids: string[], columns: string[]) =>
    peopleReport.parse({ ...query, ids: ids.length > 0 ? ids : undefined, columns });

/** Only the API knows whether a role holds a right, so it decides whether the reason is missing (BR18). */
const givenReason = changeReason.optional();
const newGroupPerson = z.object({
    ...profile,
    roles: z.array(z.object({ company_id: id, role_id: id })).max(100),
    group_role_id: id.optional(),
    reason: givenReason,
}) satisfies z.ZodType<Schemas["NewGroupAccount"]>;
export type NewPerson = z.infer<typeof newGroupPerson>;

const role = { role_id: id, version };
const q = z.string().trim().max(64).optional();

export const personInput = {
    search: inCompany.extend({ search: companySearch }),
    report: inCompany.extend({ report: companyReport }),
    one: inCompany.extend({ id }),
    add: inCompany.extend({ body: newPersonForm }),
    change: inCompany.extend({ id, body: change }),
    giveRole: inCompany.extend({ id, body: z.object(role) }),
    takeRole: inCompany.extend({ id, version }),
    options: inCompany.extend({ q }),
};
export const groupPersonInput = {
    search: inGroup.extend({ search: groupSearch }),
    report: inGroup.extend({ report: peopleReport }),
    one: inGroup.extend({ id }),
    add: inGroup.extend({ body: newGroupPerson }),
    change: inGroup.extend({ id, body: change }),
    giveRole: inGroup.extend({ id, company_id: id, body: z.object({ ...role, reason: givenReason }) }),
    takeRole: inGroup.extend({ id, company_id: id, version, reason: givenReason }),
    giveGroupRole: inGroup.extend({ id, body: z.object({ group_role_id: id, reason: givenReason, version }) }),
    takeGroupRole: inGroup.extend({ id, version, reason: givenReason }),
    roleOptions: inGroup.extend({ company_id: id, q }),
    options: inGroup.extend({ q }),
};
export type GiveRoleBody = z.infer<typeof groupPersonInput.giveRole>["body"];
export type GiveGroupRoleBody = z.infer<typeof groupPersonInput.giveGroupRole>["body"];
/** The query of the list: the address with its defaults, and the text that stays out of it. */
export const toQuery = ({ access, company, sort = "name", ...place }: PeopleSearch, q?: string): PeopleQuery => ({
    q: q || undefined,
    access,
    company_id: company,
    sort,
    ...toPlace(place),
});
export type Removal = Pick<z.infer<typeof groupPersonInput.takeRole>, "version" | "reason">;
