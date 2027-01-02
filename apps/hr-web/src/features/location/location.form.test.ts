import { AppError } from "@hris/web-core/app-error";
import { describe, expect, test, vi } from "vitest";
import { RECORD } from "./fake-api";
import { applyLocationError, chosenOf, placesQuery, pointOf, radiusOf } from "./location.form";

const region = chosenOf(RECORD);

describe("the query of the address search (BR12)", () => {
    test("joins the address, the district, and the regency", () => {
        expect(placesQuery("Jalan Contoh 1", region)).toBe("Jalan Contoh 1, Gambir, Kota Administrasi Jakarta Pusat");
    });
    test("turns a line break into a space", () => {
        expect(placesQuery(" Jalan Contoh 1\r\nBlok A\nLantai 2 ", null)).toBe("Jalan Contoh 1 Blok A Lantai 2");
    });
    test("cuts at 200 characters", () => {
        expect(placesQuery("a".repeat(300), region)).toHaveLength(200);
    });
    test("is empty without an address", () => {
        expect(placesQuery("  ", region)).toBe("");
    });
});

test("the chosen region of a record has the zone of the province", () => {
    expect(region).toEqual({
        village_name: "Gambir",
        district_name: "Gambir",
        regency_name: "Kota Administrasi Jakarta Pusat",
        province_name: "DKI Jakarta",
        province_time_zone: "Asia/Jakarta",
    });
    expect(chosenOf(undefined)).toBeNull();
});

test("the map gets a point only from two numbers on the globe", () => {
    expect(pointOf({ latitude: " -6.2 ", longitude: "106.8" })).toEqual({ latitude: -6.2, longitude: 106.8 });
    for (const [latitude, longitude] of [
        ["", ""],
        ["-6.2", ""],
        ["6,2", "106.8"],
        ["91", "106.8"],
        ["-6.2", "181"],
    ] as const)
        expect(pointOf({ latitude, longitude })).toBeNull();
});

test("the map gets a radius only from 50 to 1000 (BR6)", () => {
    expect(radiusOf("50")).toBe(50);
    expect(radiusOf("1000")).toBe(1000);
    for (const value of ["49", "1001", "", "12.5", "abc"]) expect(radiusOf(value)).toBeNull();
});

describe("a refusal of the API shows at a field that exists (FF06)", () => {
    const fields = {
        code: "",
        name: "",
        district_code: "",
        village_code: "",
        point: { latitude: "", longitude: "", radius_m: "" },
    };
    const apply = (details: AppError["details"], code = "validation_failed") => {
        const setError = vi.fn();
        const cause = new AppError({ status: 422, code, message: "Pesan", details, requestId: "" });
        applyLocationError({ setError, getValues: () => fields } as never, cause);
        return setError.mock.calls.map(([name, error, options]) => [name, error.message, options?.shouldFocus]);
    };
    const wrong = (path: string, message: string) => ({ path, code: "invalid", message });

    test.each([
        ["point", "point.latitude"],
        ["point.latitude", "point.latitude"],
        ["point.radius_m", "point.radius_m"],
        ["district_code", "district_code"],
        ["village_code", "district_code"],
    ])("%s", (path, field) => {
        expect(apply([wrong(path, "Pilih wilayah.")])).toEqual([[field, "Pilih wilayah.", true]]);
    });
    test("a taken code has its own text", () => {
        expect(apply([{ path: "code", code: "taken", message: "x" }], "code_taken")).toEqual([
            ["code", "Kode ini sudah dipakai.", true],
        ]);
    });
    test("a path without a field becomes the message of the form", () => {
        expect(apply([wrong("company_id", "x")])).toEqual([["root.server", "Pesan", undefined]]);
    });
    test("a refusal without details becomes the message of the form", () => {
        expect(apply([], "limit_reached")).toEqual([
            ["root.server", "Jumlah Lokasi sudah mencapai batas 500.", undefined],
        ]);
    });
});
