import type { components } from "@hris/api-client";
import { z } from "zod";
import { forCompany, inCompany, inGroup, version } from "./organization.schema";

type Schemas = components["schemas"];

export const changeReason = z.enum(
    ["first_setup", "duty_added", "duty_removed", "wrong_data", "other"],
    "Pilih alasan.",
);
export type ChangeReason = z.infer<typeof changeReason>;

export const replaceKeysBody = z.object({
    keys: z.array(z.string().min(1).max(100)).max(100),
    reason: changeReason,
    version,
}) satisfies z.ZodType<Schemas["RoleKeysInput"]>;
export type ReplaceKeysBody = z.infer<typeof replaceKeysBody>;

/** The fields of the editor. The select holds "" until the person chooses. */
export const rightsForm = z.object({
    rights: z.record(z.string(), z.boolean()),
    reason: z.string().refine((value) => changeReason.safeParse(value).success, "Pilih alasan."),
});
export type RightsForm = z.infer<typeof rightsForm>;

const keysToReplace = { id: z.uuid(), body: replaceKeysBody };
export const replaceKeysInput = {
    company: inCompany.extend(keysToReplace),
    prepared: forCompany.extend(keysToReplace),
    group: inGroup.extend(keysToReplace),
};
