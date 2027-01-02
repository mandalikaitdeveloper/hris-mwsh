import type { components } from "@hris/api-client";

type Schemas = components["schemas"];

export const LOCATION = "55555555-5555-4555-8555-555555555555";

export const RECORD: Schemas["LocationDTO"] = {
    id: LOCATION,
    code: "JKT-01",
    name: "Outlet Contoh Jakarta",
    kind: "store",
    address: "Jalan Contoh 1",
    district_code: "31.71.01",
    district_name: "Gambir",
    regency_name: "Kota Administrasi Jakarta Pusat",
    province_name: "DKI Jakarta",
    province_time_zone: "Asia/Jakarta",
    village_code: "31.71.01.1001",
    village_name: "Gambir",
    postal_code: "10110",
    phone: null,
    point: { latitude: -6.2, longitude: 106.8, radius_m: 100 },
    time_zone: "Asia/Jakarta",
    status: "active",
    version: 3,
};

export const REGION: Schemas["RegionDTO"] = {
    province_code: "34",
    province_name: "DI Yogyakarta",
    regency_code: "34.71",
    regency_name: "Kota Yogyakarta",
    district_code: "34.71.01",
    district_name: "Gedongtengen",
    village_code: "34.71.01.1001",
    village_name: "Sosromenduran",
    postal_code: "55271",
    time_zone: "Asia/Jakarta",
};

export const PLACE: Schemas["PlaceDTO"] = { label: "Jalan Contoh 1, Gambir", latitude: -6.2, longitude: 106.8 };

export const PLACE_AT: Schemas["PlaceAtDTO"] = { address: "Jalan Contoh 1", region: REGION };

export const ownBase = "/hr/locations";
export const groupBase = (companyId: string) => `/hr/group/companies/${companyId}/locations`;
