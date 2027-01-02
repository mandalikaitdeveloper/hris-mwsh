import { describe, expect, test } from "vitest";
import { RECORD, REGION } from "./fake-api";
import { LOCATION_KIND, regionLabel, TIME_ZONE } from "./location.labels";
import { fieldsOf, locationForm, locationSearch, toFilters } from "./location.schema";

const filled = {
    ...fieldsOf(),
    code: "JKT-01",
    name: "Outlet Contoh",
    kind: "store",
    address: "Jalan Contoh 1",
    district_code: "31.71.01",
    time_zone: "Asia/Jakarta",
};
const point = (latitude: string, longitude: string, radius_m = "100") => ({ latitude, longitude, radius_m });
/** "path: message" of each issue. */
const issues = (values: object) =>
    locationForm.safeParse(values).error?.issues.map(({ path, message }) => `${path.join(".")}: ${message}`) ?? [];

describe("the form (FF02, BR2 to BR8, BR16, BR18)", () => {
    test("a new form starts empty, with the radius of 100", () => {
        expect(fieldsOf()).toMatchObject({ code: "", kind: "", time_zone: "", point: point("", "", "100") });
    });

    test("optional empty fields are null, and an empty point is no point", () => {
        expect(locationForm.parse(filled)).toEqual({
            code: "JKT-01",
            name: "Outlet Contoh",
            kind: "store",
            address: "Jalan Contoh 1",
            district_code: "31.71.01",
            village_code: null,
            postal_code: null,
            time_zone: "Asia/Jakarta",
            phone: null,
            point: null,
        });
    });

    test("each empty required field has its message", () => {
        expect(issues(fieldsOf())).toEqual([
            "code: Kode wajib diisi.",
            "name: Nama wajib diisi.",
            "kind: Pilih jenis.",
            "address: Alamat wajib diisi.",
            "district_code: Pilih wilayah.",
            "time_zone: Pilih zona waktu.",
        ]);
    });

    test.each([
        ["code", "a".repeat(21), "Kode maksimal 20 karakter."],
        ["name", "a".repeat(201), "Nama maksimal 200 karakter."],
        ["address", "a".repeat(501), "Alamat maksimal 500 karakter."],
        ["phone", "1".repeat(31), "Telepon maksimal 30 karakter."],
        ["postal_code", "5527", "Kode pos harus 5 angka."],
        ["postal_code", "552710", "Kode pos harus 5 angka."],
        ["postal_code", "55a71", "Kode pos harus 5 angka."],
    ])("%s: %s", (field, value, message) => {
        expect(issues({ ...filled, [field]: value })).toEqual([`${field}: ${message}`]);
    });

    test("the limits themselves pass", () => {
        const values = { ...filled, code: "a".repeat(20), phone: "1".repeat(30), postal_code: "55271" };
        expect(locationForm.parse(values)).toMatchObject({ phone: "1".repeat(30), postal_code: "55271" });
    });

    test.each([
        [point("-6.2", ""), "point.longitude: Isi latitude dan longitude."],
        [point("", "106.8"), "point.latitude: Isi latitude dan longitude."],
        [point("-6,2", "106.8"), "point.latitude: Isi latitude dan longitude."],
        [point("-6.2", "utara"), "point.longitude: Isi latitude dan longitude."],
        [point("91", "106.8"), "point.latitude: Koordinat ini di luar Indonesia."],
        [point("-6.2", "181"), "point.longitude: Koordinat ini di luar Indonesia."],
        [point("-6.2", "106.8", "49"), "point.radius_m: Radius harus 50 sampai 1.000 meter."],
        [point("-6.2", "106.8", "1001"), "point.radius_m: Radius harus 50 sampai 1.000 meter."],
        [point("-6.2", "106.8", "75.5"), "point.radius_m: Radius harus 50 sampai 1.000 meter."],
        [point("-6.2", "106.8", ""), "point.radius_m: Radius harus 50 sampai 1.000 meter."],
    ])("a wrong point %o", (value, message) => {
        expect(issues({ ...filled, point: value })).toEqual([message]);
    });

    test("a point has 6 decimals, and the radius limits pass", () => {
        const read = (radius: string) =>
            locationForm.parse({ ...filled, point: point("-6.12345678", " 106.80000049 ", radius) }).point;
        expect(read("50")).toEqual({ latitude: -6.123457, longitude: 106.8, radius_m: 50 });
        expect(read("1000")?.radius_m).toBe(1000);
    });

    test("the radius belongs to a point: without one it is not checked", () => {
        expect(locationForm.parse({ ...filled, point: point("", "", "7") }).point).toBeNull();
    });

    test("a record fills the fields and comes back unchanged", () => {
        const record = { ...RECORD };
        const fields = fieldsOf(record);
        expect(fields).toMatchObject({ phone: "", point: point("-6.200000", "106.800000", "100") });
        expect(locationForm.parse(fields)).toMatchObject({
            village_code: record.village_code,
            postal_code: "10110",
            point: record.point,
        });
        expect(fieldsOf({ ...record, point: null, village_code: null, postal_code: null })).toMatchObject({
            village_code: "",
            postal_code: "",
            point: point("", "", "100"),
        });
    });
});

describe("list state in the URL (FD04)", () => {
    test("a bad value falls back and never breaks the page", () => {
        expect(locationSearch.parse({ company: "x", q: "", kind: "toko", status: "ada", sort: "code" })).toEqual({});
    });

    test("the filters of the list drop the Company and sort by name by default", () => {
        const company = "11111111-1111-4111-8111-111111111111";
        const search = locationSearch.parse({ company, q: " JKT ", kind: "store", status: "inactive" });
        expect(search).toMatchObject({ company, q: "JKT" });
        expect(toFilters(search)).toEqual({ q: "JKT", kind: "store", status: "inactive", sort: "name" });
        expect(toFilters({ sort: "-name" }).sort).toBe("-name");
    });
});

describe("labels", () => {
    test("the kinds and the zones", () => {
        expect(Object.values(LOCATION_KIND)).toEqual(["Kantor", "Outlet", "Gudang", "Pabrik", "Lainnya"]);
        expect(LOCATION_KIND.store).toBe("Outlet");
        expect(Object.values(TIME_ZONE)).toEqual(["WIB", "WITA", "WIT"]);
    });

    test("a region result with and without a village", () => {
        expect(regionLabel(REGION)).toBe("Sosromenduran, Gedongtengen, Kota Yogyakarta, DI Yogyakarta 55271");
        expect(regionLabel({ ...REGION, village_name: null, postal_code: null })).toBe(
            "Kecamatan Gedongtengen, Kota Yogyakarta, DI Yogyakarta",
        );
        expect(regionLabel({ ...REGION, postal_code: null })).toBe(
            "Sosromenduran, Gedongtengen, Kota Yogyakarta, DI Yogyakarta",
        );
    });
});
