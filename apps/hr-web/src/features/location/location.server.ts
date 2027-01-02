import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { ChangedLocation, CompanyContext, ListQuery, LocationBody, Position, Versioned } from "./location.schema";

type Schemas = components["schemas"];

/** The page of the list (ui.md → List loading mode). */
const PAGE = 50;

/** Only the fields that the screens use reach the browser (FD02). */
const toRow = ({ id, code, name, kind, address, regency_name, time_zone, status }: Schemas["LocationDTO"]) => ({
    id,
    code,
    name,
    kind,
    address,
    regency_name,
    time_zone,
    status,
});
const toPage = ({ items, next_cursor }: Schemas["CursorPageLocationDTO"]) => ({
    items: items.map(toRow),
    next_cursor,
});
const toRecord = (location: Schemas["LocationDTO"]) => {
    const { id, code, name, kind, address, district_code, district_name, regency_name, province_name } = location;
    const { province_time_zone, village_code, village_name, postal_code, phone, point } = location;
    const { time_zone, status, version } = location;
    return {
        id,
        code,
        name,
        kind,
        address,
        district_code,
        district_name,
        regency_name,
        province_name,
        province_time_zone,
        village_code,
        village_name,
        postal_code,
        phone,
        point: point && { latitude: point.latitude, longitude: point.longitude, radius_m: point.radius_m },
        time_zone,
        status,
        version,
    };
};
const toPlace = ({ label, latitude, longitude }: Schemas["PlaceDTO"]) => ({ label, latitude, longitude });
const toRegion = (region: Schemas["RegionDTO"]) => {
    const { province_code, province_name, regency_code, regency_name, district_code, district_name } = region;
    const { village_code, village_name, postal_code, time_zone } = region;
    return {
        province_code,
        province_name,
        regency_code,
        regency_name,
        district_code,
        district_name,
        village_code,
        village_name,
        postal_code,
        time_zone,
    };
};
const toPlaceAt = ({ address, region }: Schemas["PlaceAtDTO"]) => ({ address, region: region && toRegion(region) });
export type LocationRow = ReturnType<typeof toRow>;
export type LocationPage = ReturnType<typeof toPage>;
export type LocationRecord = ReturnType<typeof toRecord>;
export type Place = ReturnType<typeof toPlace>;
export type Region = ReturnType<typeof toRegion>;
export type PlaceAt = ReturnType<typeof toPlaceAt>;

/** The Locations of the active Company. */
export function ownLocations(api: Api, { companyId }: CompanyContext) {
    // The contract asks for the header by name. The API checks the Company on each call (S09).
    const header = { "X-Company-Id": companyId };
    const at = (location_id: string) => ({ header, path: { location_id } });
    return {
        list: async (search: ListQuery) =>
            toPage(unwrap(await api.GET("/hr/locations", { params: { header, query: { ...search, limit: PAGE } } }))),
        read: async (id: string) => toRecord(unwrap(await api.GET("/hr/locations/{location_id}", { params: at(id) }))),
        add: async (body: LocationBody) =>
            toRecord(unwrap(await api.POST("/hr/locations", { params: { header }, body }))),
        change: async (id: string, body: ChangedLocation) =>
            toRecord(unwrap(await api.PUT("/hr/locations/{location_id}", { params: at(id), body }))),
        deactivate: async (id: string, body: Versioned) =>
            toRecord(unwrap(await api.POST("/hr/locations/{location_id}/deactivate", { params: at(id), body }))),
        activate: async (id: string, body: Versioned) =>
            toRecord(unwrap(await api.POST("/hr/locations/{location_id}/activate", { params: at(id), body }))),
        remove: async (id: string, query: Versioned) => {
            unwrap(await api.DELETE("/hr/locations/{location_id}", { params: { ...at(id), query } }));
        },
        places: async (q: string) =>
            unwrap(await api.GET("/hr/locations/places", { params: { header, query: { q } } })).items.map(toPlace),
        placeAt: async (query: Position) =>
            toPlaceAt(unwrap(await api.GET("/hr/locations/places/at", { params: { header, query } }))),
        regions: async (q: string) =>
            unwrap(await api.GET("/hr/locations/regions", { params: { header, query: { q } } })).items.map(toRegion),
    };
}

/** The Locations of one named Company, prepared from the Group mode. */
export function preparedLocations(api: Api, company_id: string): ReturnType<typeof ownLocations> {
    const params = { path: { company_id } };
    const at = (location_id: string) => ({ path: { company_id, location_id } });
    return {
        list: async (search) =>
            toPage(
                unwrap(
                    await api.GET("/hr/group/companies/{company_id}/locations", {
                        params: { ...params, query: { ...search, limit: PAGE } },
                    }),
                ),
            ),
        read: async (id) =>
            toRecord(
                unwrap(await api.GET("/hr/group/companies/{company_id}/locations/{location_id}", { params: at(id) })),
            ),
        add: async (body) =>
            toRecord(unwrap(await api.POST("/hr/group/companies/{company_id}/locations", { params, body }))),
        change: async (id, body) =>
            toRecord(
                unwrap(
                    await api.PUT("/hr/group/companies/{company_id}/locations/{location_id}", {
                        params: at(id),
                        body,
                    }),
                ),
            ),
        deactivate: async (id, body) =>
            toRecord(
                unwrap(
                    await api.POST("/hr/group/companies/{company_id}/locations/{location_id}/deactivate", {
                        params: at(id),
                        body,
                    }),
                ),
            ),
        activate: async (id, body) =>
            toRecord(
                unwrap(
                    await api.POST("/hr/group/companies/{company_id}/locations/{location_id}/activate", {
                        params: at(id),
                        body,
                    }),
                ),
            ),
        remove: async (id, query) => {
            unwrap(
                await api.DELETE("/hr/group/companies/{company_id}/locations/{location_id}", {
                    params: { ...at(id), query },
                }),
            );
        },
        places: async (q) =>
            unwrap(
                await api.GET("/hr/group/companies/{company_id}/locations/places", {
                    params: { ...params, query: { q } },
                }),
            ).items.map(toPlace),
        placeAt: async (query) =>
            toPlaceAt(
                unwrap(
                    await api.GET("/hr/group/companies/{company_id}/locations/places/at", {
                        params: { ...params, query },
                    }),
                ),
            ),
        regions: async (q) =>
            unwrap(
                await api.GET("/hr/group/companies/{company_id}/locations/regions", {
                    params: { ...params, query: { q } },
                }),
            ).items.map(toRegion),
    };
}
