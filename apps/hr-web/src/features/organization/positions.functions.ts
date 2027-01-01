import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { namedInput } from "./organization.schema";
import { addPosition, listPositions, orderPositions, removePosition, renamePosition } from "./positions.server";

export const listPositionsFn = createServerFn()
    .middleware([operation("GET /hr/group/positions")])
    .validator(namedInput.read)
    .handler(({ context }) => listPositions(context.api));

export const addPositionFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/positions")])
    .validator(namedInput.add)
    .handler(({ data, context }) => addPosition(context.api, data.body));

export const renamePositionFn = createServerFn({ method: "POST" })
    .middleware([operation("PATCH /hr/group/positions/{id}")])
    .validator(namedInput.rename)
    .handler(({ data, context }) => renamePosition(context.api, data.id, data.body));

export const orderPositionsFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/group/positions/order")])
    .validator(namedInput.order)
    .handler(({ data, context }) => orderPositions(context.api, data.body));

export const removePositionFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/positions/{id}")])
    .validator(namedInput.one)
    .handler(({ data, context }) => removePosition(context.api, data.id));
