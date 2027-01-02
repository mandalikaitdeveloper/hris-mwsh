/** One pair of server functions per action: the guard of each names its operation (FS01). `location.mode.ts` picks. */
import { createServerFn } from "@tanstack/react-start";
import { operation } from "#/server/operation";
import { groupLocationInput, locationInput } from "./location.schema";
import { ownLocations, preparedLocations } from "./location.server";

export const listLocationsFn = createServerFn()
    .middleware([operation("GET /hr/locations")])
    .validator(locationInput.list)
    .handler(({ data, context }) => ownLocations(context.api, data.context).list(data.search));

export const listGroupLocationsFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/{company_id}/locations")])
    .validator(groupLocationInput.list)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).list(data.search));

export const getLocationFn = createServerFn()
    .middleware([operation("GET /hr/locations/{location_id}")])
    .validator(locationInput.one)
    .handler(({ data, context }) => ownLocations(context.api, data.context).read(data.id));

export const getGroupLocationFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/{company_id}/locations/{location_id}")])
    .validator(groupLocationInput.one)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).read(data.id));

export const addLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/locations")])
    .validator(locationInput.add)
    .handler(({ data, context }) => ownLocations(context.api, data.context).add(data.body));

export const addGroupLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/locations")])
    .validator(groupLocationInput.add)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).add(data.body));

export const changeLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/locations/{location_id}")])
    .validator(locationInput.change)
    .handler(({ data, context }) => ownLocations(context.api, data.context).change(data.id, data.body));

export const changeGroupLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("PUT /hr/group/companies/{company_id}/locations/{location_id}")])
    .validator(groupLocationInput.change)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).change(data.id, data.body));

export const deactivateLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/locations/{location_id}/deactivate")])
    .validator(locationInput.status)
    .handler(({ data, context }) => ownLocations(context.api, data.context).deactivate(data.id, data.body));

export const deactivateGroupLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/locations/{location_id}/deactivate")])
    .validator(groupLocationInput.status)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).deactivate(data.id, data.body));

export const activateLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/locations/{location_id}/activate")])
    .validator(locationInput.status)
    .handler(({ data, context }) => ownLocations(context.api, data.context).activate(data.id, data.body));

export const activateGroupLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("POST /hr/group/companies/{company_id}/locations/{location_id}/activate")])
    .validator(groupLocationInput.status)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).activate(data.id, data.body));

export const removeLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/locations/{location_id}")])
    .validator(locationInput.status)
    .handler(({ data, context }) => ownLocations(context.api, data.context).remove(data.id, data.body));

export const removeGroupLocationFn = createServerFn({ method: "POST" })
    .middleware([operation("DELETE /hr/group/companies/{company_id}/locations/{location_id}")])
    .validator(groupLocationInput.status)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).remove(data.id, data.body));

/** A POST, so the search text of an address is never a part of a URL of the app (FS11). */
export const searchPlacesFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/locations/places")])
    .validator(locationInput.places)
    .handler(({ data, context }) => ownLocations(context.api, data.context).places(data.q));

/** A POST, so the search text of an address is never a part of a URL of the app (FS11). */
export const searchGroupPlacesFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/group/companies/{company_id}/locations/places")])
    .validator(groupLocationInput.places)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).places(data.q));

/** A POST, so the position of a device is never a part of a URL of the app (FS11). */
export const placeAtFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/locations/places/at")])
    .validator(locationInput.placeAt)
    .handler(({ data: { context: company, latitude, longitude }, context }) =>
        ownLocations(context.api, company).placeAt({ latitude, longitude }),
    );

/** A POST, so the position of a device is never a part of a URL of the app (FS11). */
export const groupPlaceAtFn = createServerFn({ method: "POST" })
    .middleware([operation("GET /hr/group/companies/{company_id}/locations/places/at")])
    .validator(groupLocationInput.placeAt)
    .handler(({ data: { companyId, latitude, longitude }, context }) =>
        preparedLocations(context.api, companyId).placeAt({ latitude, longitude }),
    );

export const searchRegionsFn = createServerFn()
    .middleware([operation("GET /hr/locations/regions")])
    .validator(locationInput.regions)
    .handler(({ data, context }) => ownLocations(context.api, data.context).regions(data.q));

export const searchGroupRegionsFn = createServerFn()
    .middleware([operation("GET /hr/group/companies/{company_id}/locations/regions")])
    .validator(groupLocationInput.regions)
    .handler(({ data, context }) => preparedLocations(context.api, data.companyId).regions(data.q));
