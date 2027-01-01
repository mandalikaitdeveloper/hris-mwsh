import type { components } from "@hris/api-client";
import { z } from "zod";

type Schemas = components["schemas"];

const name = z.string().trim().min(1, "Nama wajib diisi.").max(100, "Nama maksimal 100 karakter.");
export const version = z.int().positive();

/** The chosen Company of the Group mode. A bad value falls back to the first one (FD04). */
export const companySearch = z.object({ company: z.uuid().optional().catch(undefined) });
export type CompanySearch = z.infer<typeof companySearch>;

const openId = z.uuid().optional().catch(undefined);
/** The open panel of the chart: a Division or a Jabatan (L5). */
export const panelSearch = z.object({ division: openId, role: openId });
export type PanelSearch = z.infer<typeof panelSearch>;

/**
 * The structure in the Group mode. `company` filters the chart, `of` names the Company of an open panel when the chart
 * shows every Company, and `tab` opens the Positions. `of=group` is the panel of the Group, and `group_role` the open
 * rights of a Group role (L14).
 */
export const structureSearch = companySearch.extend({
    ...panelSearch.shape,
    of: z
        .union([z.uuid(), z.literal("group")])
        .optional()
        .catch(undefined),
    group_role: openId,
    tab: z.enum(["positions"]).optional().catch(undefined),
});
export type StructureSearch = z.infer<typeof structureSearch>;

/** In a field, "" is the top of the tree. The request holds `null` there. */
export const divisionForm = z.object({ name, parent_id: z.union([z.literal(""), z.uuid()]) });
export type DivisionForm = z.infer<typeof divisionForm>;

export const roleForm = z.object({
    division_id: z.uuid("Pilih divisi."),
    position_id: z.uuid("Pilih posisi."),
}) satisfies z.ZodType<Schemas["NewCompanyRole"]>;
export type RoleForm = z.infer<typeof roleForm>;

/** A Position and a Group role have a name only. */
export const nameForm = z.object({ name }) satisfies z.ZodType<Schemas["NewPosition"] & Schemas["NewGroupRole"]>;
export type NameForm = z.infer<typeof nameForm>;

const newDivision = z.object({ name, parent_id: z.uuid().nullable() }) satisfies z.ZodType<Schemas["NewDivision"]>;
const changedDivision = newDivision.extend({ version }) satisfies z.ZodType<Schemas["DivisionChange"]>;
const changedName = nameForm.extend({ version }) satisfies z.ZodType<
    Schemas["PositionChange"] & Schemas["GroupRoleChange"]
>;
export type NewDivision = z.infer<typeof newDivision>;
export type ChangedDivision = z.infer<typeof changedDivision>;
export type ChangedName = z.infer<typeof changedName>;

const order = z.object({
    positions: z
        .array(z.object({ id: z.uuid(), version }))
        .min(1)
        .max(50),
}) satisfies z.ZodType<Schemas["PositionOrder"]>;
export type PositionOrder = z.infer<typeof order>;

/**
 * The input of a server function. `context` is the active context (ADR 0008). In the Group mode `companyId` names the
 * Company whose structure the call prepares; in the Company mode the context names it. `background` marks a read that
 * nobody asked for (S31).
 */
const background = z.boolean().optional();
export const inCompany = z.object({
    context: z.object({ kind: z.literal("company"), companyId: z.uuid() }),
    background,
});
export const inGroup = z.object({ context: z.object({ kind: z.literal("group") }), background });
export const forCompany = inGroup.extend({ companyId: z.uuid() });
export type CompanyContext = z.infer<typeof inCompany>["context"];

const id = z.uuid();
const row = { id };
const divisionToAdd = { body: newDivision };
const divisionToChange = { id, body: changedDivision };
const roleToAdd = { body: roleForm };

export const structureInput = {
    read: inCompany,
    one: inCompany.extend(row),
    addDivision: inCompany.extend(divisionToAdd),
    changeDivision: inCompany.extend(divisionToChange),
    addRole: inCompany.extend(roleToAdd),
};
export const groupStructureInput = {
    read: forCompany,
    one: forCompany.extend(row),
    addDivision: forCompany.extend(divisionToAdd),
    changeDivision: forCompany.extend(divisionToChange),
    addRole: forCompany.extend(roleToAdd),
};
/** Positions and Group roles: rows of the Group with a name. */
export const namedInput = {
    read: inGroup,
    one: inGroup.extend(row),
    add: inGroup.extend({ body: nameForm }),
    rename: inGroup.extend({ id, body: changedName }),
    order: inGroup.extend({ body: order }),
};

/** The search text and the ids of the choice of a Company. A Company name is no personal value. */
export const companyOptionsInput = inGroup.extend({
    q: z.string().trim().max(64).optional(),
    ids: z.array(z.uuid()).max(20).optional(),
});
export type CompanyOptions = Pick<z.infer<typeof companyOptionsInput>, "q" | "ids">;
