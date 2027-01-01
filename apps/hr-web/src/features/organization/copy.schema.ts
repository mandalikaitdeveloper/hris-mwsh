import type { components } from "@hris/api-client";
import { z } from "zod";
import { inGroup } from "./organization.schema";
import { changeReason } from "./rights.schema";

type Schemas = components["schemas"];

const companies = z.object({
    source_company_id: z.uuid("Pilih perusahaan."),
    target_company_id: z.uuid("Pilih perusahaan."),
}) satisfies z.ZodType<Schemas["CopyCompanies"]>;
export type CopyCompanies = z.infer<typeof companies>;

/** Step 1. The API refuses one Company on both sides too. */
export const companiesForm = companies.refine((value) => value.source_company_id !== value.target_company_id, {
    path: ["source_company_id"],
    message: "Pilih Perusahaan yang berbeda.",
});

/** Step 2. The reason counts only when the rights go along (BR18). */
export const choiceForm = z
    .object({ include_keys: z.boolean(), reason: z.string() })
    .refine(({ include_keys, reason }) => !include_keys || changeReason.safeParse(reason).success, {
        path: ["reason"],
        message: "Pilih alasan.",
    });
export type CopyChoice = z.infer<typeof choiceForm>;

const request = companies.extend({
    fingerprint: z.string().length(64),
    include_keys: z.boolean(),
    reason: changeReason.optional(),
}) satisfies z.ZodType<Schemas["CopyInput"]>;
export type CopyRequest = z.infer<typeof request>;

export const copyInput = {
    preview: inGroup.extend({ body: companies }),
    copy: inGroup.extend({ body: request }),
};
