import { expect, test } from "vitest";
import { circleRing, isOnEarth, sixDecimals } from "./geometry";

/** Great-circle distance in meters, written apart from the code under test. */
function meters([lng1, lat1]: [number, number], [lng2, lat2]: [number, number]) {
    const rad = Math.PI / 180;
    const a =
        Math.sin(((lat2 - lat1) * rad) / 2) ** 2 +
        Math.cos(lat1 * rad) * Math.cos(lat2 * rad) * Math.sin(((lng2 - lng1) * rad) / 2) ** 2;
    return 2 * 6_371_008.8 * Math.asin(Math.sqrt(a));
}

test("a coordinate keeps 6 decimals", () => {
    expect(sixDecimals(-6.17539249)).toBe(-6.175392);
    expect(sixDecimals(106.8271525)).toBe(106.827153);
    expect(sixDecimals(110)).toBe(110);
});

test.each([
    [-6.175392, 106.827153, 100],
    [5.55, 95.32, 50],
    [-8.65, 115.216667, 1000],
])("the circle around %s, %s holds every point %s meters from the center", (latitude, longitude, radius) => {
    const ring = circleRing({ latitude, longitude }, radius);
    expect(ring.length).toBeGreaterThan(32);
    expect(ring.at(-1)).toEqual(ring[0]); // a polygon of GeoJSON is closed
    for (const vertex of ring) expect(meters([longitude, latitude], vertex)).toBeCloseTo(radius, 3);
});

test.each([
    [{ latitude: -6.2, longitude: 106.8 }, true],
    [{ latitude: 91, longitude: 106.8 }, false],
    [{ latitude: -6.2, longitude: 181 }, false],
    [{ latitude: Number.NaN, longitude: 106.8 }, false],
])("%o can stand on a map: %s", (point, expected) => {
    expect(isOnEarth(point)).toBe(expected);
});
