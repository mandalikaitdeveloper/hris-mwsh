/**
 * The one place that knows the two modes of the import. The active context decides the operations and the server functions;
 * every component takes it and stays the same.
 */
import type { ActiveContext } from "@hris/web-core/active-context";
import type { can } from "@hris/web-core/rights";
import {
    downloadGroupImportRowsFn,
    downloadGroupImportTemplateFn,
    downloadImportRowsFn,
    downloadImportTemplateFn,
    getGroupImportFn,
    getImportFn,
    listGroupImportColumnsFn,
    listImportColumnsFn,
    startGroupImportFn,
    startImportFn,
    uploadGroupImportFn,
    uploadImportFn,
} from "./import.functions";
import type { Existing } from "./import.schema";

type Operation = Parameters<typeof can>[1];
type ReadOptions = { signal?: AbortSignal };

/** The one operation that opens the wizard: every call of a mode has the same key (ui.md → Permission matrix). */
export const IMPORT_OPERATION = {
    company: "POST /hr/locations/imports",
    group: "POST /hr/group/locations/imports",
} as const satisfies Record<ActiveContext["kind"], Operation>;

const formOf = (context: ActiveContext, file: File) => {
    const form = new FormData();
    form.set("context", JSON.stringify(context));
    form.set("file", file);
    return form;
};

export function importCalls(active: ActiveContext) {
    if (active.kind === "group") {
        const data = { context: { kind: "group" } as const };
        return {
            columns: ({ signal }: ReadOptions = {}) => listGroupImportColumnsFn({ data, signal }),
            template: () => downloadGroupImportTemplateFn({ data }),
            upload: (file: File) => uploadGroupImportFn({ data: formOf(active, file) }),
            read: (id: string, { signal }: ReadOptions = {}) =>
                getGroupImportFn({ data: { ...data, id, background: true }, signal }),
            start: (id: string, existing: Existing) => startGroupImportFn({ data: { ...data, id, existing } }),
            rows: (id: string) => downloadGroupImportRowsFn({ data: { ...data, id } }),
        };
    }
    const data = { context: active };
    return {
        columns: ({ signal }: ReadOptions = {}) => listImportColumnsFn({ data, signal }),
        template: () => downloadImportTemplateFn({ data }),
        upload: (file: File) => uploadImportFn({ data: formOf(active, file) }),
        // A poll is a read that no person asked for, so it does not extend the session (S31).
        read: (id: string, { signal }: ReadOptions = {}) =>
            getImportFn({ data: { ...data, id, background: true }, signal }),
        start: (id: string, existing: Existing) => startImportFn({ data: { ...data, id, existing } }),
        rows: (id: string) => downloadImportRowsFn({ data: { ...data, id } }),
    };
}
