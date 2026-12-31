import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { copyInput } from "./copy.schema";
import { copyStructure, previewCopy } from "./copy.server";

export const previewCopyFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/organization/copy/preview")])
    .validator(copyInput.preview)
    .handler(({ data, context }) => previewCopy(context.api, data.body));

export const copyStructureFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/organization/copy")])
    .validator(copyInput.copy)
    .handler(({ data, context }) => copyStructure(context.api, data.body));
