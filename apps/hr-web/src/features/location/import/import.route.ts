/** The addresses of the wizard and the operation that opens it. No server function here, so the list can use it. */
import type { ActiveContext } from "@hris/web-core/active-context";
import type { can } from "@hris/web-core/rights";
import { linkOptions, notFound } from "@tanstack/react-router";
import { z } from "zod";

/** Every call of a mode has the same key, so one operation opens the wizard (ui.md → Permission matrix). */
export const IMPORT_OPERATION = {
    company: "POST /hr/locations/imports",
    group: "POST /hr/group/locations/imports",
} as const satisfies Record<ActiveContext["kind"], Parameters<typeof can>[1]>;

export const importLink = (context: ActiveContext) =>
    context.kind === "group"
        ? linkOptions({ to: "/group/locations/import" })
        : linkOptions({ to: "/c/$companyId/locations/import", params: { companyId: context.companyId } });

export const runLink = (context: ActiveContext, importId: string) =>
    context.kind === "group"
        ? linkOptions({ to: "/group/locations/import/$importId", params: { importId } })
        : linkOptions({
              to: "/c/$companyId/locations/import/$importId",
              params: { companyId: context.companyId, importId },
          });

export const listLink = (context: ActiveContext) =>
    context.kind === "group"
        ? linkOptions({ to: "/group/locations" })
        : linkOptions({ to: "/c/$companyId/locations", params: { companyId: context.companyId } });

/** The id of the address. Another one is the not-found page, before any call. */
export function checkImportId(importId: string) {
    if (!z.uuid().safeParse(importId).success) throw notFound();
}
