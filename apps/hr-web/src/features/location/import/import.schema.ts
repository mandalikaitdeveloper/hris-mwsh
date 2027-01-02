import type { components } from "@hris/api-client";
import { AppError, webError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { z } from "zod";

type Schemas = components["schemas"];

/** The largest file of an import (BR27). The API decides; this keeps a large file in the browser. */
export const IMPORT_MAX_BYTES = 1024 * 1024;

export const existingChoice = z.enum(["skip", "update"]) satisfies z.ZodType<
    Schemas["LocationImportStartInput"]["existing"]
>;
export type Existing = z.infer<typeof existingChoice>;

/** `context` is the active context (ADR 0008). `background` marks a read that nobody asked for (S31). */
const background = z.boolean().optional();
const companyContext = z.object({ kind: z.literal("company"), companyId: z.uuid() });
const groupContext = z.object({ kind: z.literal("group") });
const inCompany = z.object({ context: companyContext, background });
const inGroup = z.object({ context: groupContext, background });
export type CompanyContext = z.infer<typeof companyContext>;

const id = z.uuid();
const shapes = { one: { id }, start: { id, existing: existingChoice } };

export const importInput = {
    none: inCompany,
    one: inCompany.extend(shapes.one),
    start: inCompany.extend(shapes.start),
};
export const groupImportInput = {
    none: inGroup,
    one: inGroup.extend(shapes.one),
    start: inGroup.extend(shapes.start),
};

/**
 * The form of an upload. Only its kind, its size, and the context are read: the bytes go to the API, which reads the rows
 * (ADR 0030). A file above the limit gets the same 413 as the one of the server entry. Another wrong form is a 422.
 */
export function uploadForm<Context extends z.ZodType>(context: Context) {
    return (form: FormData) => {
        const file = form.get("file");
        if (!(file instanceof File)) throw refusedForm();
        if (file.size > IMPORT_MAX_BYTES) throw webError(413, "payload_too_large");
        // The guard read the field already, so it is JSON. It can still be the context of the other mode.
        const sent = context.safeParse(JSON.parse(String(form.get("context"))));
        if (!sent.success) throw refusedForm();
        return { context: sent.data as z.infer<Context>, file };
    };
}
const refusedForm = () =>
    new AppError({
        status: 422,
        code: "validation_failed",
        message: ERROR_TEXT.validation_failed,
        details: [],
        requestId: "",
    });
export const uploadContext = { company: companyContext, group: groupContext };
