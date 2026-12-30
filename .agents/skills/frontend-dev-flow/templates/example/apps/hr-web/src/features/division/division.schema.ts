import type { components } from "@hris/api-client";
import { activeContext } from "@hris/web-core/active-context";
import { z } from "zod";

type Schemas = components["schemas"];

/** List state in the URL. A bad value falls back; it never breaks the page (FD04). */
export const divisionSearch = z.object({
    status: z.enum(["active", "inactive"]).optional().catch(undefined),
    sort: z.enum(["name", "created_at"]).default("name").catch("name"),
    dir: z.enum(["asc", "desc"]).default("asc").catch("asc"),
    cursor: z.string().max(500).optional().catch(undefined),
});
export type DivisionSearch = z.infer<typeof divisionSearch>;

export const divisionForm = z.object({
    name: z.string().trim().min(1, "Nama divisi wajib diisi.").max(100, "Nama divisi maksimal 100 karakter."),
}) satisfies z.ZodType<Schemas["CreateDivisionRequest"]>;
export type DivisionForm = z.infer<typeof divisionForm>;

export const deactivateForm = z.object({
    reason: z.string().trim().min(1, "Alasan wajib diisi.").max(500, "Alasan maksimal 500 karakter."),
}) satisfies z.ZodType<Omit<Schemas["DeactivateDivisionRequest"], "version">>;

/** Inputs of the server functions. Each one carries the active context (ADR 0008). */
const version = z.int().positive();
export const divisionInput = {
    list: z.object({ context: activeContext, search: divisionSearch }),
    detail: z.object({ context: activeContext, id: z.uuid(), background: z.boolean().optional() }),
    create: z.object({ context: activeContext, body: divisionForm }),
    update: z.object({ context: activeContext, id: z.uuid(), body: divisionForm.extend({ version }) }),
    deactivate: z.object({
        context: activeContext,
        id: z.uuid(),
        body: deactivateForm.extend({ version }),
        idempotencyKey: z.uuid(),
    }),
};
