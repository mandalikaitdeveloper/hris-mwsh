import { Button } from "@hris/ui/button";
import { group } from "@hris/web-core/active-context";
import { webError } from "@hris/web-core/app-error";
import { useQuery } from "@tanstack/react-query";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { companyQueries } from "#/features/company/company.queries";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { PLACE, RECORD, REGION } from "../fake-api";
import * as functions from "../location.functions";
import type { Place } from "../location.mode";
import { locationKeys, locationQueries } from "../location.queries";
import type { LocationRecord, Region } from "../location.server";
import { LocationForm, type MapSlot } from "./location-form";

vi.mock("../location.functions");
vi.mock("#/features/organization/organization.functions", () => ({ companyOptionsFn: async () => [] }));
const server = vi.mocked(functions);
const own: Place = { mode: "company", companyId: COMPANY };
const context = { kind: "company", companyId: COMPANY } as const;
const ALL = ["location:read", "location:write", "location:delete"];
const inactive: LocationRecord = { ...RECORD, status: "inactive" };
const district: Region = { ...REGION, village_code: null, village_name: null, postal_code: null };
const bali: Region = { ...district, district_code: "51.03.01", district_name: "Kuta", time_zone: "Asia/Makassar" };

const onSaved = vi.fn();
const onRemoved = vi.fn();
let slot: MapSlot;

beforeEach(() => {
    vi.clearAllMocks();
    server.getLocationFn.mockResolvedValue(RECORD);
    server.getGroupLocationFn.mockResolvedValue(RECORD);
    server.searchRegionsFn.mockResolvedValue([REGION]);
    server.searchPlacesFn.mockResolvedValue([PLACE]);
});

const map = (next: MapSlot) => {
    slot = next;
    return (
        <Button variant="outline" onClick={() => next.onPoint({ latitude: -6.12345678, longitude: 106.5 })}>
            Peta contoh
        </Button>
    );
};

type Setup = { record?: LocationRecord; keys?: string[]; place?: Place; withMap?: boolean };
async function open({ record, keys = ALL, place = own, withMap = true }: Setup = {}) {
    const path = place.mode === "group" ? "/group" : `/c/${COMPANY}`;
    const rights = { permissions: keys, references: [] };
    if (record) server.getLocationFn.mockResolvedValue(record);
    const view = await renderScreen(
        path,
        () => (
            <LocationForm
                place={place}
                record={record}
                rights={rights}
                map={withMap ? map : undefined}
                onSaved={onSaved}
                onRemoved={onRemoved}
            />
        ),
        keys,
    );
    return { ...view, user: userEvent.setup() };
}
type User = ReturnType<typeof userEvent.setup>;
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const field = (name: string | RegExp) => screen.getByRole<HTMLInputElement>("textbox", { name });
const value = (name: string | RegExp) => field(name).value;
const zone = (name: string) => screen.getByRole<HTMLButtonElement>("radio", { name });
const checked = (name: string) => zone(name).getAttribute("aria-checked") === "true";

const regionBox = () => screen.getByRole("combobox", { name: /^Wilayah:/ });
const regionShown = () => regionBox().getAttribute("aria-label");

async function chooseRegion(user: User, region: Region = REGION, text = "sos") {
    server.searchRegionsFn.mockResolvedValue([region]);
    await user.click(regionBox());
    await user.type(screen.getByRole("combobox", { name: "Cari kelurahan, kecamatan, atau kode pos" }), text);
    await user.click(await screen.findByRole("option", { name: new RegExp(region.district_name) }));
}
async function fillNew(user: User) {
    await user.type(field(/^Kode \*?$|^Kode$/), "JKT-02");
    await user.type(field(/^Nama/), "Outlet Baru");
    await user.click(screen.getByRole("radio", { name: "Outlet" }));
    await user.type(field(/^Alamat/), "Jalan Contoh 2");
    await chooseRegion(user);
}
const body = {
    code: "JKT-02",
    name: "Outlet Baru",
    kind: "store",
    address: "Jalan Contoh 2",
    district_code: REGION.district_code,
    village_code: REGION.village_code,
    postal_code: "55271",
    time_zone: "Asia/Jakarta",
    phone: null,
    point: null,
};

describe("a new Location", () => {
    test("starts empty, names the open fields, and has no action (DS-O04)", async () => {
        await open();
        screen.getByRole("heading", { level: 1, name: "Tambah Lokasi" });
        screen.getByText("Lengkapi: Kode, Nama, Jenis, Alamat, Wilayah, Zona Waktu.");
        expect((await button("Tambah")).disabled).toBe(true);
        missing("Nonaktifkan");
        missing("Hapus");
        missing("Hapus Titik");
        expect(screen.queryByRole("textbox", { name: /^Radius/ })).toBeNull();
        expect(screen.getAllByRole("radio", { name: /^WI/ })).toHaveLength(3);
        screen.getByText("Singkatan yang unik di Perusahaan ini, paling banyak 20 karakter. Contoh: JKT-01.");
        screen.getByText("Klik peta, geser pin, atau isi koordinat.");
        screen.getByText("Nomor tempat kerja, bukan nomor pribadi.");
        screen.getByText("Jalan, nomor, dan patokan.");
        screen.getByText("Terisi dari kelurahan. Ubah jika salah.");
    });

    test("sends the DTO, refreshes the Locations and the setup, and reports the record (FD10)", async () => {
        server.addLocationFn.mockResolvedValue({ ...RECORD, id: "new" });
        const { user, refresh } = await open();
        await fillNew(user);
        await user.click(await button("Tambah"));
        await screen.findByText("Lokasi disimpan");
        expect(server.addLocationFn).toHaveBeenCalledExactlyOnceWith({ data: { context, body } });
        expect(onSaved).toHaveBeenCalledExactlyOnceWith({ ...RECORD, id: "new" });
        expect(refresh).toHaveBeenCalledWith(...locationKeys(COMPANY), companyQueries.setup().queryKey);
    });

    test("saves without a map (BR13, AC14)", async () => {
        server.addLocationFn.mockResolvedValue(RECORD);
        const { user } = await open({ withMap: false });
        await fillNew(user);
        await user.type(field("Latitude"), "-6.2");
        await user.type(field("Longitude"), "106.8");
        await user.click(await button("Tambah"));
        await waitFor(() => expect(server.addLocationFn).toHaveBeenCalled());
        expect(server.addLocationFn.mock.calls[0]?.[0].data.body.point).toEqual({
            latitude: -6.2,
            longitude: 106.8,
            radius_m: 100,
        });
    });

    test("a lost answer of Tambah is uncertain, and the form keeps the text (DS-M07)", async () => {
        server.addLocationFn.mockRejectedValue(webError(0, "no_connection"));
        const { user, refresh } = await open();
        await fillNew(user);
        await user.click(await button("Tambah"));
        expect((await screen.findByRole("alert")).textContent).toBe(
            "Status penyimpanan belum pasti. Periksa daftar Lokasi dahulu.",
        );
        expect(value(/^Nama/)).toBe("Outlet Baru");
        expect(onSaved).not.toHaveBeenCalled();
        expect(refresh).toHaveBeenCalled();
    });

    test("the limit of 500 shows as the message of the form", async () => {
        server.addLocationFn.mockRejectedValue(failure({ code: "limit_reached", message: "x" }));
        const { user } = await open();
        await fillNew(user);
        await user.click(await button("Tambah"));
        expect((await screen.findByRole("alert")).textContent).toBe("Jumlah Lokasi sudah mencapai batas 500.");
    });
});

const CARDS = ["Identitas", "Alamat dan Wilayah", "Titik di Peta (opsional)", "Kontak"];
const cards = () => screen.getAllByRole("heading", { level: 2 }).map((heading) => heading.textContent);
/** The box that scrolls between the head and the footer. */
const scrollBox = () => document.querySelector("[data-scroll-restoration-id]");
const backLink = () => screen.queryByRole("link", { name: "Batal" });

describe("the layout of the form", () => {
    test("four cards in one order, each a section that its title names", async () => {
        await open();
        expect(cards()).toEqual(CARDS);
        for (const title of CARDS) screen.getByRole("region", { name: title });
    });

    test("the footer holds the line of DS-O04, Batal, and the button, outside the box that scrolls (DS-B02)", async () => {
        await open();
        const submit = await button("Tambah");
        expect(scrollBox()?.contains(submit)).toBe(false);
        expect(scrollBox()?.contains(screen.getByText(/^Lengkapi:/))).toBe(false);
        expect(submit.closest("form")?.contains(scrollBox())).toBe(true);
        expect(backLink()?.getAttribute("href")).toBe(`/c/${COMPANY}/locations`);
    });

    test("Batal leaves at once without a change, and asks first with one (DS-O05)", async () => {
        const { user, router } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " A");
        await user.click(screen.getByRole("link", { name: "Batal" }));
        await user.click(await button("Batal")); // the dialog
        expect(router.state.location.pathname).toBe(`/c/${COMPANY}`);
        await user.click(screen.getByRole("link", { name: "Batal" }));
        await user.click(await button("Buang"));
        await waitFor(() => expect(router.state.location.pathname).toBe(`/c/${COMPANY}/locations`));
    });

    test("Enter in a field still submits", async () => {
        server.changeLocationFn.mockResolvedValue({ ...RECORD, version: 4 });
        const { user } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " A{Enter}");
        await waitFor(() => expect(server.changeLocationFn).toHaveBeenCalledOnce());
    });
});

describe("the region and the zone (BR7, BR8)", () => {
    test("a choice fills the postal code and the zone again, also after a correction", async () => {
        const { user } = await open();
        await chooseRegion(user);
        expect(value("Kode Pos")).toBe("55271");
        expect(checked("WIB")).toBe(true);
        await user.clear(field("Kode Pos"));
        await user.type(field("Kode Pos"), "11111");
        await user.click(zone("WIT"));
        await chooseRegion(user);
        expect(value("Kode Pos")).toBe("55271");
        expect(checked("WIB")).toBe(true);
    });

    test("a district clears the village and the postal code", async () => {
        server.addLocationFn.mockResolvedValue(RECORD);
        const { user } = await open();
        await fillNew(user);
        await chooseRegion(user, district, "ged");
        expect(value("Kode Pos")).toBe("");
        expect(screen.queryByText("Kelurahan/Desa")).toBeNull();
        await user.click(await button("Tambah"));
        await waitFor(() => expect(server.addLocationFn).toHaveBeenCalled());
        expect(server.addLocationFn.mock.calls[0]?.[0].data.body).toMatchObject({
            village_code: null,
            postal_code: null,
        });
    });

    test("a zone that differs from the province has a note, for a new Location", async () => {
        const { user } = await open();
        await chooseRegion(user, bali, "kut");
        expect(checked("WITA")).toBe(true);
        expect(screen.queryByText(/^Zona waktu provinsi/)).toBeNull();
        await user.click(zone("WIB"));
        screen.getByText("Zona waktu provinsi ini adalah WITA.");
    });

    test("and for a saved one", async () => {
        await open({ record: { ...RECORD, time_zone: "Asia/Makassar" } });
        screen.getByText("Zona waktu provinsi ini adalah WIB.");
        screen.getByText("Terisi dari provinsi. Ubah hanya jika salah.");
    });
});

describe("the point (BR5, BR6)", () => {
    test("the map slot gets the point and writes 6 decimals into the fields", async () => {
        const { user } = await open();
        expect(slot).toMatchObject({ point: null, radius: null, readOnly: false });
        await user.click(await button("Peta contoh"));
        expect(value("Latitude")).toBe("-6.123457");
        expect(value("Longitude")).toBe("106.500000");
        expect(value(/^Radius/)).toBe("100");
        screen.getByText("50 sampai 1.000 meter.");
        expect(slot.point).toEqual({ latitude: -6.123457, longitude: 106.5 });
        await user.clear(field(/^Radius/));
        await user.type(field(/^Radius/), "250");
        expect(slot.radius).toBe(250);
    });

    test("Lokasi Saat Ini writes 6 decimals into the point", async () => {
        const getCurrentPosition = vi.fn((done: (position: object) => void) =>
            done({ coords: { latitude: -6.1753924, longitude: 106.8271528, accuracy: 35 } }),
        );
        Object.defineProperty(navigator, "geolocation", { value: { getCurrentPosition }, configurable: true });
        const { user } = await open();
        await user.click(await button("Lokasi Saat Ini"));
        expect(value("Latitude")).toBe("-6.175392");
        expect(value("Longitude")).toBe("106.827153");
        screen.getByText(/akurasi sekitar 35 meter/);
        Reflect.deleteProperty(navigator, "geolocation");
    });

    test("Hapus Titik clears both and the radius, and the focus returns to Latitude", async () => {
        const { user } = await open({ record: { ...RECORD, point: { ...PLACE, radius_m: 300 } } });
        await user.click(await button("Hapus Titik"));
        expect(value("Latitude")).toBe("");
        expect(value("Longitude")).toBe("");
        expect(screen.queryByRole("textbox", { name: /^Radius/ })).toBeNull();
        expect(slot.point).toBeNull();
        expect(document.activeElement).toBe(field("Latitude"));
        await user.click(await button("Peta contoh"));
        expect(value(/^Radius/)).toBe("100");
    });

    test("a result of the search sets the point, not the address (AC13)", async () => {
        const { user } = await open();
        await user.type(field(/^Alamat/), "Jalan Contoh 9");
        await user.click(await button("Cari"));
        await user.click(await button(PLACE.label));
        expect(value("Latitude")).toBe("-6.200000");
        expect(value(/^Alamat/)).toBe("Jalan Contoh 9");
    });

    test("a refused search does not stop the save (AC14)", async () => {
        server.searchPlacesFn.mockRejectedValue(failure({ status: 503, code: "unavailable" }));
        server.addLocationFn.mockResolvedValue(RECORD);
        const { user } = await open();
        await fillNew(user);
        await user.click(await button("Cari"));
        await screen.findByText("Pencarian alamat sedang tidak tersedia. Klik peta atau isi koordinat.");
        await user.click(await button("Tambah"));
        await waitFor(() => expect(server.addLocationFn).toHaveBeenCalled());
    });
});

describe("a refusal of the API shows at a field that exists (FF06)", () => {
    const refuse = (path: string, message: string) =>
        failure({
            status: 422,
            code: "validation_failed",
            message: "Periksa.",
            details: [{ path, code: "invalid", message }],
        });
    const OUTSIDE = "Koordinat ini di luar Indonesia.";

    test.each([
        ["point", "Latitude", OUTSIDE],
        ["point.latitude", "Latitude", OUTSIDE],
        ["point.radius_m", "Radius (meter)", "Radius harus 50 sampai 1.000 meter."],
    ])("%s", async (path, label, message) => {
        server.changeLocationFn.mockRejectedValue(refuse(path, message));
        const { user } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " Baru");
        await user.click(await button("Simpan"));
        const shown = await screen.findByText(message);
        const target = screen.getByRole<HTMLInputElement>("textbox", { name: new RegExp(`^${label.slice(0, 6)}`) });
        expect(target.getAttribute("aria-describedby")).toContain(shown.id);
        expect(screen.queryByText("Periksa.")).toBeNull();
        // The change of the field takes the refusal away and opens the button again (DS-O04).
        // A value that the schema takes.
        await user.clear(target);
        await user.type(target, path === "point.radius_m" ? "200" : "-6.5");
        await waitFor(() => expect(screen.queryByText(message)).toBeNull());
    });

    test.each(["district_code", "village_code"])("%s shows at the region box", async (path) => {
        server.changeLocationFn.mockRejectedValue(refuse(path, "Pilih wilayah."));
        const { user } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " Baru");
        await user.click(await button("Simpan"));
        const shown = await screen.findByText("Pilih wilayah.");
        const box = regionBox();
        expect(box.getAttribute("aria-describedby")).toContain(shown.id);
        await chooseRegion(user);
        await waitFor(() => expect(screen.queryByText("Pilih wilayah.")).toBeNull());
        expect((await button("Simpan")).disabled).toBe(false);
    });

    test("a taken code shows at Kode", async () => {
        const details = [{ path: "code", code: "taken", message: "x" }];
        server.addLocationFn.mockRejectedValue(failure({ code: "code_taken", details }));
        const { user } = await open();
        await fillNew(user);
        await user.click(await button("Tambah"));
        const shown = await screen.findByText("Kode ini sudah dipakai.");
        expect(field(/^Kode \*?$|^Kode$/).getAttribute("aria-describedby")).toContain(shown.id);
    });

    test("invalid_state shows as a message", async () => {
        server.changeLocationFn.mockRejectedValue(
            failure({ code: "invalid_state", message: "Lokasi ini tidak aktif." }),
        );
        const { user } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " A");
        await user.click(await button("Simpan"));
        expect((await screen.findByRole("alert")).textContent).toBe("Lokasi ini tidak aktif.");
        expect(value(/^Nama/)).toBe("Outlet Contoh Jakarta A");
    });
});

describe("a saved Location", () => {
    test("shows its values, and Simpan waits for a change", async () => {
        await open({ record: RECORD });
        screen.getByRole("heading", { level: 1, name: "Outlet Contoh Jakarta" });
        screen.getByText("Aktif");
        expect(value(/^Kode \*?$|^Kode$/)).toBe("JKT-01");
        expect(value("Kode Pos")).toBe("10110");
        expect(regionShown()).toBe("Wilayah: Gambir, Gambir");
        expect(value("Latitude")).toBe("-6.200000");
        expect(screen.getAllByText("Gambir", { selector: "dd" })).toHaveLength(2); // village and district
        expect((await button("Simpan")).disabled).toBe(true);
    });

    test("each save sends its version, and the next one the new version (FD11)", async () => {
        server.changeLocationFn.mockImplementation(async ({ data }) => ({
            ...RECORD,
            name: data.body.name,
            version: data.body.version + 1,
        }));
        const { user, refresh } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " Baru");
        await user.click(await button("Simpan"));
        await screen.findByText("Lokasi disimpan");
        await waitFor(async () => expect((await button("Simpan")).disabled).toBe(true));
        expect(refresh).toHaveBeenCalledWith(...locationKeys(COMPANY));
        expect(screen.queryByRole("status", { name: /berubah/ })).toBeNull();
        await user.type(field(/^Nama/), " Lagi");
        await user.click(await button("Simpan"));
        const versions = () => server.changeLocationFn.mock.calls.map(([options]) => options.data.body.version);
        await waitFor(() => expect(versions()).toEqual([3, 4]));
        expect(server.changeLocationFn.mock.calls[0]?.[0].data.id).toBe(RECORD.id);
    });

    test("an old version shows the banner, keeps the draft, and Muat Ulang asks first (DS-M09)", async () => {
        server.changeLocationFn.mockRejectedValue(failure({ code: "stale_version", message: "Sudah diubah." }));
        const { user, queryClient, refresh } = await open({ record: RECORD });
        refresh.mockImplementation((...keys) =>
            keys.forEach((queryKey) => void queryClient.invalidateQueries({ queryKey })),
        );
        await user.type(field(/^Nama/), " A");
        await chooseRegion(user);
        expect(regionShown()).toBe("Wilayah: Sosromenduran, Gedongtengen");
        server.getLocationFn.mockResolvedValue({
            ...RECORD,
            name: "Outlet Diubah",
            village_name: "Petojo Utara",
            version: 9,
        });
        await user.click(await button("Simpan"));
        await screen.findByText(/Data ini sudah berubah\./);
        expect(value(/^Nama/)).toBe("Outlet Contoh Jakarta A");
        await user.click(await button("Muat Ulang"));
        await user.click(await button("Batal"));
        expect(value(/^Nama/)).toBe("Outlet Contoh Jakarta A");
        await user.click(await button("Muat Ulang"));
        await user.click(await button("Buang"));
        expect(value(/^Nama/)).toBe("Outlet Diubah");
        expect(regionShown()).toBe("Wilayah: Petojo Utara, Gambir");
        expect(screen.queryByText(/Data ini sudah berubah\./)).toBeNull();
    });

    test("a draft warns before a navigation (DS-O05)", async () => {
        const { user, router } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " A");
        await act(async () => void router.navigate({ to: "/group" }));
        await user.click(await button("Batal"));
        expect(router.state.location.pathname).toBe(`/c/${COMPANY}`);
        await act(async () => void router.navigate({ to: "/group" }));
        await user.click(await button("Buang"));
        await waitFor(() => expect(router.state.location.pathname).toBe("/group"));
    });

    test("Nonaktifkan asks for the draft first, then the page turns to text", async () => {
        server.deactivateLocationFn.mockResolvedValue({ ...inactive, version: 4 });
        const { user } = await open({ record: RECORD });
        await user.type(field(/^Nama/), " A");
        await user.click(await button("Nonaktifkan"));
        await user.click(await button("Buang"));
        await screen.findByRole("alertdialog", { name: "Nonaktifkan Outlet Contoh Jakarta?" });
        await user.click(await button("Nonaktifkan"));
        await screen.findByText("Nonaktif");
        expect(screen.queryByRole("textbox")).toBeNull();
        expect(slot.readOnly).toBe(true);
        await button("Aktifkan");
        // The button of the dialog is gone with the form (DS-A07).
        await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("heading", { level: 1 })));
    });

    test("Aktifkan opens the form with the values of the answer", async () => {
        server.activateLocationFn.mockResolvedValue({ ...RECORD, name: "Outlet Aktif", version: 4 });
        const { user } = await open({ record: inactive });
        await user.click(await button("Aktifkan"));
        const title = await screen.findByRole("heading", { level: 1, name: "Outlet Aktif" });
        await waitFor(() => expect(document.activeElement).toBe(title));
        expect(value(/^Nama/)).toBe("Outlet Aktif");
    });

    test("Hapus tells the caller, and no question about a draft follows", async () => {
        server.removeLocationFn.mockResolvedValue(undefined);
        const { user } = await open({ record: RECORD });
        await user.click(await button("Hapus"));
        await user.click(await button("Hapus"));
        await waitFor(() => expect(onRemoved).toHaveBeenCalledOnce());
    });
});

describe("a Location that the person only reads (DS-O03)", () => {
    test.each([
        ["without the write right", RECORD, ["location:read"]],
        ["inactive", inactive, ALL],
    ])("%s: text, no field, and a map that does not move", async (_, record, keys) => {
        await open({ record, keys });
        screen.getByText("Jalan Contoh 1");
        screen.getByText("Outlet", { selector: "dd" });
        screen.getByText("WIB", { selector: "dd" });
        screen.getByText("10110");
        screen.getByText("-6.200000");
        screen.getByText("Belum diisi");
        expect(screen.getAllByText("Gambir", { selector: "dd" })).toHaveLength(2); // village and district
        expect(screen.queryByRole("textbox")).toBeNull();
        expect(screen.queryByRole("combobox")).toBeNull();
        expect(screen.queryByRole("radio")).toBeNull();
        missing("Simpan");
        missing("Cari");
        missing("Lokasi Saat Ini");
        expect(screen.queryByRole("textbox", { name: "Cari di Peta" })).toBeNull();
        missing("Hapus Titik");
        expect(cards()).toEqual(CARDS);
        expect(backLink()).toBeNull();
        expect(slot).toMatchObject({ readOnly: true, radius: 100, point: { latitude: -6.2, longitude: 106.8 } });
    });

    test("a newer record reaches the text by itself (FD11)", async () => {
        // The page reads the record and hands the newest one to the form.
        const rights = { permissions: ["location:read"], references: [] };
        function Page() {
            const read = useQuery(locationQueries.detail(own, RECORD.id));
            return (
                read.data && (
                    <LocationForm
                        place={own}
                        record={read.data}
                        rights={rights}
                        onSaved={onSaved}
                        onRemoved={onRemoved}
                    />
                )
            );
        }
        const { queryClient } = await renderScreen(`/c/${COMPANY}`, () => <Page />, ["location:read"]);
        await screen.findByRole("heading", { level: 1, name: "Outlet Contoh Jakarta" });
        server.getLocationFn.mockResolvedValue({ ...RECORD, name: "Outlet Diubah", version: 9 });
        await act(() => queryClient.refetchQueries());
        await screen.findByRole("heading", { level: 1, name: "Outlet Diubah" });
    });
});

test("the Group mode uses its own functions and says its context (DS-HR05)", async () => {
    server.changeGroupLocationFn.mockResolvedValue({ ...RECORD, version: 4 });
    const place: Place = { mode: "group", companyId: COMPANY };
    const { user } = await open({ record: RECORD, place, keys: ["location_setup:read", "location_setup:write"] });
    screen.getByText("Grup");
    await user.type(field(/^Nama/), " A");
    await user.click(await button("Simpan"));
    await waitFor(() => expect(server.changeGroupLocationFn).toHaveBeenCalled());
    expect(server.changeGroupLocationFn.mock.calls[0]?.[0].data).toMatchObject({ context: group, companyId: COMPANY });
    expect(server.changeLocationFn).not.toHaveBeenCalled();
});
