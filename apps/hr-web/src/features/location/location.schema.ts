import type { components } from "@hris/api-client";
import { z } from "zod";
import type { LocationRecord } from "./location.server";

type Schemas = components["schemas"];

const kinds = ["office", "store", "warehouse", "factory", "other"] as const;
const zones = ["Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura"] as const;
const kind = z.enum(kinds) satisfies z.ZodType<Schemas["LocationDTO"]["kind"]>;
const zone = z.enum(zones) satisfies z.ZodType<Schemas["LocationDTO"]["time_zone"]>;
const status = z.enum(["active", "inactive"]) satisfies z.ZodType<Schemas["LocationDTO"]["status"]>;
const sort = z.enum(["name", "-name"]);

/** List state in the URL. A bad value falls back (FD04). A Location is no person, so `q` may be there (FS11). */
export const locationSearch = z.object({
    /** The Group mode only. */
    company: z.uuid().optional().catch(undefined),
    q: z.string().trim().min(1).max(64).optional().catch(undefined),
    kind: kind.optional().catch(undefined),
    status: status.optional().catch(undefined),
    sort: sort.optional().catch(undefined),
});
export type LocationSearch = z.infer<typeof locationSearch>;

const filters = z.object({
    q: z.string().trim().max(64).optional(),
    kind: kind.optional(),
    status: status.optional(),
    sort,
});
export type LocationFilters = z.infer<typeof filters>;
export const toFilters = ({ q, kind, status, sort = "name" }: LocationSearch): LocationFilters => ({
    q,
    kind,
    status,
    sort,
});
const listQuery = filters.extend({ cursor: z.string().max(2048).optional() });
export type ListQuery = z.infer<typeof listQuery>;

const text = (max: number, missing: string, long: string) => z.string().trim().min(1, missing).max(max, long);
const code = text(20, "Kode wajib diisi.", "Kode maksimal 20 karakter.");
const name = text(200, "Nama wajib diisi.", "Nama maksimal 200 karakter.");
const address = text(500, "Alamat wajib diisi.", "Alamat maksimal 500 karakter.");

/** The request that the server function takes: the DTO, with the values that the form made. */
const locationBody = z.object({
    code,
    name,
    kind,
    address,
    district_code: z.string().min(1).max(8),
    village_code: z.string().max(13).nullable(),
    postal_code: z
        .string()
        .regex(/^[0-9]{5}$/)
        .nullable(),
    time_zone: zone.nullable(),
    phone: z.string().trim().max(30).nullable(),
    point: z
        .object({
            latitude: z.number().min(-90).max(90),
            longitude: z.number().min(-180).max(180),
            radius_m: z.int().min(50).max(1000),
        })
        .nullable(),
}) satisfies z.ZodType<Schemas["LocationInput"]>;
export type LocationBody = z.infer<typeof locationBody>;

/** A choice whose field starts empty. */
const chosen = <T extends string>(values: readonly T[], missing: string) =>
    z.string().transform((value, context): T => {
        const found = values.find((one) => one === value);
        if (found) return found;
        context.addIssue({ code: "custom", message: missing });
        return z.NEVER;
    });

const DECIMAL = /^-?[0-9]+([.][0-9]+)?$/;
const round = (value: number) => Math.round(value * 1e6) / 1e6;

/** Both coordinates, or none. The radius belongs to a point, so it counts only with one (BR5, BR6). */
const point = z
    .object({ latitude: z.string().trim(), longitude: z.string().trim(), radius_m: z.string().trim() })
    .transform(({ latitude, longitude, radius_m }, context): LocationBody["point"] => {
        if (!latitude && !longitude) return null;
        let wrong = false;
        const fail = (path: string, message: string) => {
            wrong = true;
            context.addIssue({ code: "custom", path: [path], message });
        };
        const coordinate = (path: string, value: string, limit: number) => {
            if (!DECIMAL.test(value)) fail(path, "Isi latitude dan longitude.");
            // A number outside the globe is outside Indonesia. The API decides for each other point (BR9).
            else if (Math.abs(Number(value)) > limit) fail(path, "Koordinat ini di luar Indonesia.");
            return round(Number(value));
        };
        const body = {
            latitude: coordinate("latitude", latitude, 90),
            longitude: coordinate("longitude", longitude, 180),
            radius_m: Number(radius_m),
        };
        if (!/^[0-9]+$/.test(radius_m) || body.radius_m < 50 || body.radius_m > 1000)
            fail("radius_m", "Radius harus 50 sampai 1.000 meter.");
        return wrong ? z.NEVER : body;
    });

/** An empty field is null. */
const optional = (field: z.ZodString) => field.transform((value) => value || null);

/**
 * The fields of the form. Its output is the request (FF04). The API answers a wrong postal code in English, so the
 * pattern here catches each one.
 */
export const locationForm = z.object({
    code,
    name,
    kind: chosen(kinds, "Pilih jenis."),
    address,
    district_code: z.string().min(1, "Pilih wilayah."),
    village_code: optional(z.string()),
    postal_code: optional(
        z
            .string()
            .trim()
            .regex(/^([0-9]{5})?$/, "Kode pos harus 5 angka."),
    ),
    time_zone: chosen(zones, "Pilih zona waktu."),
    phone: optional(z.string().trim().max(30, "Telepon maksimal 30 karakter.")),
    point,
}) satisfies z.ZodType<Schemas["LocationInput"]>;
export type LocationFields = z.input<typeof locationForm>;

const DEFAULT_RADIUS = "100";

/** The values that a form starts with: empty for a new Location, else the record. */
export function fieldsOf(record?: LocationRecord): LocationFields {
    const at = record?.point;
    return {
        code: record?.code ?? "",
        name: record?.name ?? "",
        kind: record?.kind ?? "",
        address: record?.address ?? "",
        district_code: record?.district_code ?? "",
        village_code: record?.village_code ?? "",
        postal_code: record?.postal_code ?? "",
        time_zone: record?.time_zone ?? "",
        phone: record?.phone ?? "",
        point: {
            latitude: at ? at.latitude.toFixed(6) : "",
            longitude: at ? at.longitude.toFixed(6) : "",
            radius_m: at ? String(at.radius_m) : DEFAULT_RADIUS,
        },
    };
}

/**
 * The inputs of the server functions. `context` is the active context (ADR 0008). In the Group mode `companyId` names
 * the Company; in the Company mode the context names it. `background` marks a read that nobody asked for (S31).
 */
const background = z.boolean().optional();
const inCompany = z.object({ context: z.object({ kind: z.literal("company"), companyId: z.uuid() }), background });
const forCompany = z.object({ context: z.object({ kind: z.literal("group") }), companyId: z.uuid(), background });
export type CompanyContext = z.infer<typeof inCompany>["context"];

/** A point of a device, in the ranges of the API. The API decides whether it lies in Indonesia (BR9). */
const position = { latitude: z.number().min(-90).max(90), longitude: z.number().min(-180).max(180) };
export type Position = z.infer<z.ZodObject<typeof position>>;

const id = z.uuid();
const version = z.int().positive();
const changedLocation = locationBody.extend({ version }) satisfies z.ZodType<Schemas["LocationChange"]>;
export type ChangedLocation = z.infer<typeof changedLocation>;
const versioned = z.object({ version }) satisfies z.ZodType<Schemas["LocationVersionInput"]>;
export type Versioned = z.infer<typeof versioned>;

const shapes = {
    list: { search: listQuery },
    one: { id },
    add: { body: locationBody },
    change: { id, body: changedLocation },
    status: { id, body: versioned },
    places: { q: z.string().trim().min(3).max(200) },
    placeAt: position,
    regions: { q: z.string().trim().min(3).max(64) },
};
export const locationInput = {
    list: inCompany.extend(shapes.list),
    one: inCompany.extend(shapes.one),
    add: inCompany.extend(shapes.add),
    change: inCompany.extend(shapes.change),
    status: inCompany.extend(shapes.status),
    places: inCompany.extend(shapes.places),
    placeAt: inCompany.extend(shapes.placeAt),
    regions: inCompany.extend(shapes.regions),
};
export const groupLocationInput = {
    list: forCompany.extend(shapes.list),
    one: forCompany.extend(shapes.one),
    add: forCompany.extend(shapes.add),
    change: forCompany.extend(shapes.change),
    status: forCompany.extend(shapes.status),
    places: forCompany.extend(shapes.places),
    placeAt: forCompany.extend(shapes.placeAt),
    regions: forCompany.extend(shapes.regions),
};
