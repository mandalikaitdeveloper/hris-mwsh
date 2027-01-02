/** A point of a Location, with the field names of the DTO (FF03). */
export type MapPoint = { latitude: number; longitude: number };

const EARTH_RADIUS_METERS = 6_371_008.8;
const RAD = Math.PI / 180;

/** The 6 decimals of ui.md: about 0.1 meter. */
export const sixDecimals = (value: number) => Math.round(value * 1e6) / 1e6;

/** MapLibre throws outside these bounds, and a person types a coordinate character by character. */
export const isOnEarth = ({ latitude, longitude }: MapPoint) => Math.abs(latitude) <= 90 && Math.abs(longitude) <= 180;

/** A closed ring of GeoJSON (longitude first) whose points stand `meters` from the center, on a sphere. */
export function circleRing({ latitude, longitude }: MapPoint, meters: number, steps = 64) {
    const distance = meters / EARTH_RADIUS_METERS;
    const from = latitude * RAD;
    const ring = Array.from({ length: steps }, (_, step): [number, number] => {
        const bearing = (step / steps) * 2 * Math.PI;
        const to = Math.asin(
            Math.sin(from) * Math.cos(distance) + Math.cos(from) * Math.sin(distance) * Math.cos(bearing),
        );
        const turn = Math.atan2(
            Math.sin(bearing) * Math.sin(distance) * Math.cos(from),
            Math.cos(distance) - Math.sin(from) * Math.sin(to),
        );
        return [longitude + turn / RAD, to / RAD];
    });
    return [...ring, ...ring.slice(0, 1)];
}
