/**
 * The one place that knows the two modes of the Locations. A mode decides the operations and the server functions;
 * every component takes a `Place` and stays the same.
 */
import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import type { can } from "@hris/web-core/rights";
import { linkOptions } from "@tanstack/react-router";
import {
    activateGroupLocationFn,
    activateLocationFn,
    addGroupLocationFn,
    addLocationFn,
    changeGroupLocationFn,
    changeLocationFn,
    deactivateGroupLocationFn,
    deactivateLocationFn,
    getGroupLocationFn,
    getLocationFn,
    groupPlaceAtFn,
    listGroupLocationsFn,
    listLocationsFn,
    placeAtFn,
    removeGroupLocationFn,
    removeLocationFn,
    searchGroupPlacesFn,
    searchGroupRegionsFn,
    searchPlacesFn,
    searchRegionsFn,
} from "./location.functions";
import type { ChangedLocation, ListQuery, LocationBody, Position, Versioned } from "./location.schema";

/** Whose Locations a screen shows, and from which mode. */
export type Place = { mode: ActiveContext["kind"]; companyId: string };
type Operation = Parameters<typeof can>[1];
type ReadOptions = { signal?: AbortSignal; background?: boolean };

export const contextOf = ({ mode, companyId }: Place): ActiveContext => (mode === "group" ? group : company(companyId));

const OPERATIONS = {
    company: {
        read: "GET /hr/locations",
        write: "POST /hr/locations",
        remove: "DELETE /hr/locations/{location_id}",
    },
    group: {
        read: "GET /hr/group/companies/{company_id}/locations",
        write: "POST /hr/group/companies/{company_id}/locations",
        remove: "DELETE /hr/group/companies/{company_id}/locations/{location_id}",
    },
} as const satisfies Record<ActiveContext["kind"], Record<string, Operation>>;

/** The right of a screen: `write` covers add, change, both status actions, and both searches. */
export const operationsOf = ({ mode }: Place) => OPERATIONS[mode];

/** The list with its Company: in the Group mode the address keeps `company`. */
export const locationsLink = ({ mode, companyId }: Place) =>
    mode === "group"
        ? linkOptions({ to: "/group/locations", search: { company: companyId } })
        : linkOptions({ to: "/c/$companyId/locations", params: { companyId } });

export const newLocationLink = ({ mode, companyId }: Place) =>
    mode === "group"
        ? linkOptions({ to: "/group/locations/$companyId/new", params: { companyId } })
        : linkOptions({ to: "/c/$companyId/locations/new", params: { companyId } });

export const locationLink = ({ mode, companyId }: Place, locationId: string) =>
    mode === "group"
        ? linkOptions({ to: "/group/locations/$companyId/$locationId", params: { companyId, locationId } })
        : linkOptions({ to: "/c/$companyId/locations/$locationId", params: { companyId, locationId } });

function ownCalls(companyId: string) {
    const context = { kind: "company", companyId } as const;
    return {
        list: (search: ListQuery, { signal }: ReadOptions = {}) =>
            listLocationsFn({ data: { context, search }, signal }),
        read: (id: string, { signal, background }: ReadOptions = {}) =>
            getLocationFn({ data: { context, id, background }, signal }),
        add: (body: LocationBody) => addLocationFn({ data: { context, body } }),
        change: (id: string, body: ChangedLocation) => changeLocationFn({ data: { context, id, body } }),
        deactivate: (id: string, body: Versioned) => deactivateLocationFn({ data: { context, id, body } }),
        activate: (id: string, body: Versioned) => activateLocationFn({ data: { context, id, body } }),
        remove: (id: string, body: Versioned) => removeLocationFn({ data: { context, id, body } }),
        places: (q: string) => searchPlacesFn({ data: { context, q } }),
        placeAt: (point: Position) => placeAtFn({ data: { context, ...point } }),
        regions: (q: string, { signal }: ReadOptions = {}) => searchRegionsFn({ data: { context, q }, signal }),
    };
}

function preparedCalls(companyId: string): ReturnType<typeof ownCalls> {
    const at = { context: { kind: "group" }, companyId } as const;
    return {
        list: (search, { signal } = {}) => listGroupLocationsFn({ data: { ...at, search }, signal }),
        read: (id, { signal, background } = {}) => getGroupLocationFn({ data: { ...at, id, background }, signal }),
        add: (body) => addGroupLocationFn({ data: { ...at, body } }),
        change: (id, body) => changeGroupLocationFn({ data: { ...at, id, body } }),
        deactivate: (id, body) => deactivateGroupLocationFn({ data: { ...at, id, body } }),
        activate: (id, body) => activateGroupLocationFn({ data: { ...at, id, body } }),
        remove: (id, body) => removeGroupLocationFn({ data: { ...at, id, body } }),
        places: (q) => searchGroupPlacesFn({ data: { ...at, q } }),
        placeAt: (point) => groupPlaceAtFn({ data: { ...at, ...point } }),
        regions: (q, { signal } = {}) => searchGroupRegionsFn({ data: { ...at, q }, signal }),
    };
}

export const locationCalls = ({ mode, companyId }: Place) =>
    mode === "group" ? preparedCalls(companyId) : ownCalls(companyId);
