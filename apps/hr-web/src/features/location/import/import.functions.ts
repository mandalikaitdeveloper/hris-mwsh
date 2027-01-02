/** One pair of server functions per call: the guard of each names its operation (FS01). `import.mode.ts` picks. */
import { createServerFn } from "@tanstack/react-start";
import { operation, uploadOperation } from "#/server/operation";
import { groupImportInput, importInput, uploadContext, uploadForm } from "./import.schema";
import { groupImports, ownImports } from "./import.server";

export const listImportColumnsFn = createServerFn()
    .middleware([operation("GET /hr/locations/imports/columns")])
    .validator(importInput.none)
    .handler(({ data, context }) => ownImports(context.api, data.context).columns());

export const listGroupImportColumnsFn = createServerFn()
    .middleware([operation("GET /hr/group/locations/imports/columns")])
    .validator(groupImportInput.none)
    .handler(({ context }) => groupImports(context.api).columns());

export const downloadImportTemplateFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/locations/imports/template")])
    .validator(importInput.none)
    .handler(({ data, context }) => ownImports(context.api, data.context).template());

export const downloadGroupImportTemplateFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/group/locations/imports/template")])
    .validator(groupImportInput.none)
    .handler(({ context }) => groupImports(context.api).template());

export const uploadImportFn = createServerFn({ method: "POST" })
    .middleware([uploadOperation("POST /hr/locations/imports")])
    .validator(uploadForm(uploadContext.company))
    .handler(({ data, context }) => ownImports(context.api, data.context).upload(data.file));

export const uploadGroupImportFn = createServerFn({ method: "POST" })
    .middleware([uploadOperation("POST /hr/group/locations/imports")])
    .validator(uploadForm(uploadContext.group))
    .handler(({ data, context }) => groupImports(context.api).upload(data.file));

export const getImportFn = createServerFn()
    .middleware([operation("GET /hr/locations/imports/{import_id}")])
    .validator(importInput.one)
    .handler(({ data, context }) => ownImports(context.api, data.context).read(data.id));

export const getGroupImportFn = createServerFn()
    .middleware([operation("GET /hr/group/locations/imports/{import_id}")])
    .validator(groupImportInput.one)
    .handler(({ data, context }) => groupImports(context.api).read(data.id));

export const startImportFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/locations/imports/{import_id}/start")])
    .validator(importInput.start)
    .handler(({ data, context }) => ownImports(context.api, data.context).start(data.id, data.existing));

export const startGroupImportFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/locations/imports/{import_id}/start")])
    .validator(groupImportInput.start)
    .handler(({ data, context }) => groupImports(context.api).start(data.id, data.existing));

export const downloadImportRowsFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/locations/imports/{import_id}/rows")])
    .validator(importInput.one)
    .handler(({ data, context }) => ownImports(context.api, data.context).rows(data.id));

export const downloadGroupImportRowsFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/group/locations/imports/{import_id}/rows")])
    .validator(groupImportInput.one)
    .handler(({ data, context }) => groupImports(context.api).rows(data.id));
