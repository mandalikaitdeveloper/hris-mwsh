/** What the form of a Location works out besides its schema. No React. */
import { AppError, errorText } from "@hris/web-core/app-error";
import { fieldText } from "@hris/web-core/messages";
import type { FieldValues, Path, UseFormReturn } from "react-hook-form";
import { LOCATION_ERRORS } from "./location.labels";
import type { LocationRecord, Region } from "./location.server";

/** The region below the search box: the names of the levels, and the zone of the province (BR7). */
export type ChosenRegion = Pick<Region, "village_name" | "district_name" | "regency_name" | "province_name"> & {
    province_time_zone: Region["time_zone"];
};
export type Point = { latitude: number; longitude: number };
type PointFields = { latitude: string; longitude: string };

export function chosenOf(record?: LocationRecord): ChosenRegion | null {
    if (!record) return null;
    const { village_name, district_name, regency_name, province_name, province_time_zone } = record;
    return { village_name, district_name, regency_name, province_name, province_time_zone };
}

const PLACES_QUERY_MAX = 200;

/** The text of the address search: the address, the district, and the regency. Empty without an address (BR12). */
export function placesQuery(address: string, region: ChosenRegion | null): string {
    const street = address.replace(/\s*[\r\n]+\s*/g, " ").trim();
    if (!street) return "";
    const parts = region ? [street, region.district_name, region.regency_name] : [street];
    return parts.join(", ").slice(0, PLACES_QUERY_MAX).trim();
}

const DECIMAL = /^-?[0-9]+([.][0-9]+)?$/;
const coordinate = (text: string, limit: number) => {
    const value = text.trim();
    return DECIMAL.test(value) && Math.abs(Number(value)) <= limit ? Number(value) : null;
};

/** The point that the map shows. The schema says what is wrong with a text that gives none. */
export function pointOf(fields: PointFields): Point | null {
    const latitude = coordinate(fields.latitude, 90);
    const longitude = coordinate(fields.longitude, 180);
    return latitude === null || longitude === null ? null : { latitude, longitude };
}

export function radiusOf(text: string): number | null {
    const radius = /^[0-9]+$/.test(text.trim()) ? Number(text) : 0;
    return radius >= 50 && radius <= 1000 ? radius : null;
}

/** A path of the API whose field has another name: a point shows at its first field, a village at the region box. */
const FIELD_OF: Record<string, string> = { point: "point.latitude", village_code: "district_code" };

/**
 * `applyFormError` for this form (FF06): it knows top level fields only, and the output of this form differs from its
 * values. A refusal that no field shows becomes the form message `root.server`.
 */
export function applyLocationError<T extends FieldValues, O>(form: UseFormReturn<T, unknown, O>, cause: unknown) {
    const fields = Object.keys(form.getValues());
    const details = cause instanceof AppError ? cause.details : [];
    const known = details.filter(({ path }) => fields.includes((FIELD_OF[path] ?? path).split(".")[0] ?? ""));
    known.forEach((detail, index) =>
        form.setError(
            (FIELD_OF[detail.path] ?? detail.path) as Path<T>, // reason: checked above
            { type: "server", message: fieldText(detail, LOCATION_ERRORS) },
            { shouldFocus: index === 0 },
        ),
    );
    if (known.length === 0 || known.length < details.length)
        form.setError("root.server", {
            type: cause instanceof AppError ? cause.code : "unknown", // the alert chooses its icon by it
            message: errorText(cause, LOCATION_ERRORS),
        });
}
