import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { divisionInput } from "./division.schema";
import { createDivision, deactivateDivision, getDivision, listDivisions, updateDivision } from "./division.server";

export const listDivisionsFn = createServerFn()
    .middleware([operation("GET /hr/divisions")])
    .validator(divisionInput.list)
    .handler(({ data, context }) => listDivisions(context.api, data.search));

export const getDivisionFn = createServerFn()
    .middleware([operation("GET /hr/divisions/{id}")])
    .validator(divisionInput.detail)
    .handler(({ data, context }) => getDivision(context.api, data.id));

export const createDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/divisions")])
    .validator(divisionInput.create)
    .handler(({ data, context }) => createDivision(context.api, data.body));

export const updateDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/divisions/{id}")])
    .validator(divisionInput.update)
    .handler(({ data, context }) => updateDivision(context.api, data.id, data.body));

export const deactivateDivisionFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/divisions/{id}/deactivate")])
    .validator(divisionInput.deactivate)
    .handler(({ data, context }) => deactivateDivision(context.api, data.id, data.body, data.idempotencyKey));
