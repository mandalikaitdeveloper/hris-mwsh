import { type Api, unwrap } from "@hris/web-core/server";
import type { ChangedName, NameForm, PositionOrder } from "./organization.schema";
import { toPosition } from "./organization.server";

export const listPositions = async (api: Api) => unwrap(await api.GET("/hr/group/positions")).items.map(toPosition);

export const addPosition = async (api: Api, body: NameForm) =>
    toPosition(unwrap(await api.POST("/hr/group/positions", { body })));

export const renamePosition = async (api: Api, id: string, body: ChangedName) =>
    toPosition(unwrap(await api.PATCH("/hr/group/positions/{id}", { params: { path: { id } }, body })));

export const orderPositions = async (api: Api, body: PositionOrder) =>
    unwrap(await api.PUT("/hr/group/positions/order", { body })).items.map(toPosition);

export async function removePosition(api: Api, id: string) {
    unwrap(await api.DELETE("/hr/group/positions/{id}", { params: { path: { id } } }));
}
