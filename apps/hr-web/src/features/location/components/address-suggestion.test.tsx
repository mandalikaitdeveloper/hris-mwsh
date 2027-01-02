// The address of the position of the device (BR30). The browser service and the server functions are the fakes.
import { Button } from "@hris/ui/button";
import { AppError, webError } from "@hris/web-core/app-error";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { RECORD, REGION } from "../fake-api";
import * as functions from "../location.functions";
import type { Place } from "../location.mode";
import type { LocationRecord, PlaceAt, Region } from "../location.server";
import { LocationForm, type MapSlot } from "./location-form";

vi.mock("../location.functions");
vi.mock("#/features/organization/organization.functions", () => ({ companyOptionsFn: async () => [] }));
const server = vi.mocked(functions);
const own: Place = { mode: "company", companyId: COMPANY };
const context = { kind: "company", companyId: COMPANY } as const;

type Success = (position: { coords: { latitude: number; longitude: number; accuracy: number } }) => void;
const getCurrentPosition = vi.fn<(success: Success) => void>();
const before = Object.getOwnPropertyDescriptor(navigator, "geolocation");

/** An invented point in Suryatmajan, with a region of another zone, so each filled field changes. */
const HERE = { latitude: -7.79264, longitude: 110.365845 };
const SURYATMAJAN: Region = {
    ...REGION,
    village_name: "Suryatmajan",
    district_name: "Danurejan",
    district_code: "34.71.02",
    village_code: "34.71.02.1001",
    postal_code: "55213",
    time_zone: "Asia/Makassar",
};
const FOUND: PlaceAt = { address: "Jalan Malioboro 52-58", region: SURYATMAJAN };
const district: PlaceAt = {
    address: null,
    region: { ...SURYATMAJAN, village_code: null, village_name: null, postal_code: null },
};
const TEXT = "Alamat di titik ini: Jalan Malioboro 52-58, Suryatmajan, Danurejan, Kota Yogyakarta.";
const NONE = "Alamat di titik ini tidak ditemukan. Isi sendiri.";
const NO_REGION = "Wilayah tidak dikenali. Pilih sendiri di kotak Wilayah.";
const ABROAD = "Lokasi perangkat ini di luar Indonesia. Cari tempatnya di peta.";
const BUSY = "Pencarian sedang ramai. Coba lagi sebentar.";
const POSITION = /^Titik diambil dari perangkat ini/;

beforeEach(() => {
    vi.resetAllMocks();
    Object.defineProperty(navigator, "geolocation", { value: { getCurrentPosition }, configurable: true });
    server.getLocationFn.mockResolvedValue(RECORD);
    server.searchPlacesFn.mockResolvedValue([{ label: "Tugu Contoh", latitude: -7.78, longitude: 110.37 }]);
    server.placeAtFn.mockResolvedValue(FOUND);
    server.groupPlaceAtFn.mockResolvedValue(FOUND);
});
afterEach(() => {
    if (before) Object.defineProperty(navigator, "geolocation", before);
    else Reflect.deleteProperty(navigator, "geolocation");
});

const map = ({ onPoint }: MapSlot) => (
    <Button variant="outline" onClick={() => onPoint({ latitude: -6.5, longitude: 106.5 })}>
        Peta contoh
    </Button>
);

async function open({ record, place = own }: { record?: LocationRecord; place?: Place } = {}) {
    const module = place.mode === "group" ? "location_setup" : "location";
    const keys = [`${module}:read`, `${module}:write`, `${module}:delete`];
    if (record) server.getLocationFn.mockResolvedValue(record);
    const view = await renderScreen(
        place.mode === "group" ? "/group" : `/c/${COMPANY}`,
        () => (
            <LocationForm
                place={place}
                record={record}
                rights={{ permissions: keys, references: [] }}
                map={map}
                onSaved={vi.fn()}
                onRemoved={vi.fn()}
            />
        ),
        keys,
    );
    return { ...view, user: userEvent.setup() };
}
type User = ReturnType<typeof userEvent.setup>;
const field = (name: string | RegExp) => screen.getByRole<HTMLInputElement>("textbox", { name });
const value = (name: string | RegExp) => field(name).value;
const zone = () => screen.getAllByRole("radio", { name: /^WI/ }).find((r) => r.getAttribute("aria-checked") === "true");
const press = async (user: User, name = "Lokasi Saat Ini") => user.click(await screen.findByRole("button", { name }));
/** The device answers the newest request. */
const answer = (point = HERE) =>
    act(async () => getCurrentPosition.mock.lastCall?.[0]({ coords: { ...point, accuracy: 35 } }));
const locate = async (user: User) => {
    await press(user);
    await answer();
};
const apply = () => screen.queryByRole("button", { name: "Pakai Alamat Ini" });
const filled = () => [value("Alamat"), value("Kode Pos"), zone()?.getAttribute("value") ?? zone()?.textContent];
const deferred = () => {
    let resolve!: (answer: PlaceAt) => void;
    let reject!: (cause: unknown) => void;
    const promise = new Promise<PlaceAt>((yes, no) => {
        resolve = yes;
        reject = no;
    });
    return { promise, resolve, reject };
};
const abroad = new AppError({
    status: 422,
    code: "validation_failed",
    message: "",
    details: [{ path: "point", code: "invalid", message: "outside" }],
    requestId: "",
});

test("AC31: the address shows as text with the position and the credit, and nothing changes before the press", async () => {
    const { user } = await open({ record: RECORD });
    const unchanged = filled();
    await locate(user);
    const text = await screen.findByText(TEXT);
    expect(text.closest('[role="status"]')).not.toBeNull();
    screen.getByText(POSITION);
    screen.getByText("© OpenStreetMap");
    expect(apply()).not.toBeNull();
    expect(filled()).toEqual(unchanged);
    expect(screen.getAllByText("Gambir", { selector: "dd" })).toHaveLength(2);
    expect(server.placeAtFn).toHaveBeenCalledExactlyOnceWith({ data: { context, ...HERE } });
});

test("AC31: the press fills Alamat, Wilayah, Kode Pos, and Zona Waktu; the focus goes to Alamat (DS-A07)", async () => {
    const { user } = await open({ record: RECORD });
    await locate(user);
    await press(user, "Pakai Alamat Ini");
    expect(value("Alamat")).toBe("Jalan Malioboro 52-58");
    expect(value("Kode Pos")).toBe("55213");
    expect(screen.getByRole("radio", { name: "WITA" }).getAttribute("aria-checked")).toBe("true");
    screen.getByText("Suryatmajan", { selector: "dd" });
    screen.getByText("Danurejan", { selector: "dd" });
    expect(screen.getByRole("combobox", { name: "Wilayah: Suryatmajan, Danurejan" })).toBeDefined();
    expect(screen.queryByText(TEXT)).toBeNull();
    expect(apply()).toBeNull();
    await waitFor(() => expect(document.activeElement).toBe(field("Alamat")));
});

test("a region without an address fills the region only; a missing village and postal code stay empty", async () => {
    server.placeAtFn.mockResolvedValue(district);
    const { user } = await open({ record: RECORD });
    await locate(user);
    await screen.findByText("Alamat di titik ini: Danurejan, Kota Yogyakarta.");
    await press(user, "Pakai Alamat Ini");
    expect(value("Alamat")).toBe(RECORD.address);
    expect(value("Kode Pos")).toBe("");
    screen.getByText("Danurejan", { selector: "dd" });
    screen.getByRole("combobox", { name: "Wilayah: Kecamatan Danurejan" });
    // Without an address the focus goes to the box Wilayah.
    await waitFor(() => expect(document.activeElement?.getAttribute("role")).toBe("combobox"));
});

test("an address without a region says so, and the press fills Alamat only", async () => {
    server.placeAtFn.mockResolvedValue({ address: FOUND.address, region: null });
    const { user } = await open({ record: RECORD });
    await locate(user);
    await screen.findByText("Alamat di titik ini: Jalan Malioboro 52-58.");
    screen.getByText(NO_REGION);
    screen.getByText("© OpenStreetMap");
    await press(user, "Pakai Alamat Ini");
    expect(value("Alamat")).toBe("Jalan Malioboro 52-58");
    expect(value("Kode Pos")).toBe("10110");
    expect(screen.getAllByText("Gambir", { selector: "dd" })).toHaveLength(2);
});

test.each([
    ["nothing found", () => Promise.resolve({ address: null, region: null }), NONE],
    ["the service failed", () => Promise.reject(failure({ status: 503, code: "unavailable" })), NONE],
    ["a lost network", () => Promise.reject(webError(0, "no_connection")), NONE],
    ["the limit was reached", () => Promise.reject(failure({ status: 429, code: "rate_limited" })), BUSY],
])("%s: one text, no button, and the position stays", async (_case, reply, text) => {
    server.placeAtFn.mockImplementation(reply);
    const { user } = await open();
    await locate(user);
    expect((await screen.findByText(text)).closest('[role="status"]')).not.toBeNull();
    screen.getByText(POSITION);
    expect(apply()).toBeNull();
    expect(value("Latitude")).toBe("-7.792640");
});

describe("a point outside Indonesia (422 at point)", () => {
    test("says so, and the point of a new Location stays empty", async () => {
        server.placeAtFn.mockRejectedValue(abroad);
        const { user } = await open();
        await locate(user);
        await screen.findByText(ABROAD);
        expect([value("Latitude"), value("Longitude")]).toEqual(["", ""]);
        expect(screen.queryByText(POSITION)).toBeNull();
        expect(apply()).toBeNull();
    });

    test("puts the point of a saved Location back, and the form has no change", async () => {
        server.placeAtFn.mockRejectedValue(abroad);
        const { user } = await open({ record: RECORD });
        await locate(user);
        await screen.findByText(ABROAD);
        expect([value("Latitude"), value("Longitude")]).toEqual(["-6.200000", "106.800000"]);
        expect(screen.getByRole<HTMLButtonElement>("button", { name: "Simpan" }).disabled).toBe(true);
    });
});

describe("a late answer changes nothing", () => {
    const pending = () => {
        const reply = deferred();
        server.placeAtFn.mockReturnValue(reply.promise);
        return reply;
    };
    const nothing = () => {
        expect(screen.queryByText(TEXT)).toBeNull();
        expect(screen.queryByText(ABROAD)).toBeNull();
        expect(apply()).toBeNull();
    };

    test.each([
        ["a typed coordinate", async (user: User) => user.type(field("Latitude"), "1")],
        ["the map", (user: User) => press(user, "Peta contoh")],
        ["Hapus Titik", (user: User) => press(user, "Hapus Titik")],
    ])("after %s", async (_change, change) => {
        const reply = pending();
        const { user } = await open();
        await locate(user);
        await change(user);
        const point = [value("Latitude"), value("Longitude")];
        await act(async () => reply.reject(abroad));
        nothing();
        expect([value("Latitude"), value("Longitude")]).toEqual(point);
    });

    test("a shown suggestion goes away with another change of the point", async () => {
        const { user } = await open();
        await locate(user);
        await screen.findByText(TEXT);
        await press(user, "Peta contoh");
        nothing();
    });

    test("during a save", async () => {
        const reply = pending();
        server.changeLocationFn.mockReturnValue(new Promise(() => {}));
        const { user } = await open({ record: RECORD });
        await locate(user);
        await press(user, "Simpan");
        await act(async () => reply.resolve(FOUND));
        nothing();
    });

    test("after the page closed", async () => {
        const reply = pending();
        const { user, unmount } = await open();
        await locate(user);
        unmount();
        await act(async () => reply.resolve(FOUND));
        expect(screen.queryByText(TEXT)).toBeNull();
    });

    test("a second press of Lokasi Saat Ini drops the old suggestion and its late answer", async () => {
        const first = pending();
        const { user } = await open();
        await locate(user);
        await press(user);
        server.placeAtFn.mockResolvedValue({ address: "Jalan Contoh 9", region: null });
        await act(async () => first.resolve(FOUND));
        nothing();
        await answer();
        await screen.findByText("Alamat di titik ini: Jalan Contoh 9.");
        await press(user);
        expect(screen.queryByText("Alamat di titik ini: Jalan Contoh 9.")).toBeNull();
    });
});

test("only a position asks for an address: not the map, not a search result, not a typed coordinate", async () => {
    const { user } = await open();
    await press(user, "Peta contoh");
    await user.type(screen.getByRole("textbox", { name: "Cari di Peta" }), "Tugu");
    await press(user, "Cari");
    await press(user, "Tugu Contoh");
    await user.clear(field("Latitude"));
    await user.type(field("Latitude"), "-6.1");
    expect(server.placeAtFn).not.toHaveBeenCalled();
});

test("the Group mode asks for its Company", async () => {
    const { user } = await open({ place: { mode: "group", companyId: COMPANY } });
    await locate(user);
    await screen.findByText(TEXT);
    expect(server.groupPlaceAtFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: { kind: "group" }, companyId: COMPANY, ...HERE },
    });
    expect(server.placeAtFn).not.toHaveBeenCalled();
});
