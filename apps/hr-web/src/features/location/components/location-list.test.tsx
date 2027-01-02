import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { companyOptionsFn } from "#/features/organization/organization.functions";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as functions from "../location.functions";
import type { LocationSearch } from "../location.schema";
import type { LocationRow } from "../location.server";
import { LocationList } from "./location-list";

// In the browser a server function is a network call, so this is the network boundary (FQ03).
vi.mock("../location.functions");
vi.mock("#/features/organization/organization.functions");
const server = vi.mocked(functions);

const rowOf = (number: number, over: Partial<LocationRow> = {}): LocationRow => ({
    id: `00000000-0000-4000-8000-${String(number).padStart(12, "0")}`,
    code: `LOK-${number}`,
    name: `Outlet Contoh ${number}`,
    kind: "store",
    address: `Jalan Contoh ${number}`,
    regency_name: "Kota Yogyakarta",
    time_zone: "Asia/Jakarta",
    status: "active",
    ...over,
});
const page = (items: LocationRow[], next_cursor: string | null = null) => ({ items, next_cursor });

/** happy-dom has no layout, so a test says when the last row comes into view. */
const watched = new Set<() => void>();
class FakeObserver {
    private callback: () => void = () => {};
    constructor(callback: IntersectionObserverCallback) {
        this.callback = () =>
            callback(
                [{ isIntersecting: true } as IntersectionObserverEntry], // reason: the one field that counts
                {} as IntersectionObserver, // reason: not read
            );
    }
    observe() {
        watched.add(this.callback);
    }
    disconnect() {
        watched.delete(this.callback);
    }
}
const arrive = () => act(() => [...watched].forEach((callback) => callback()));

beforeEach(() => {
    vi.resetAllMocks();
    vi.stubGlobal("IntersectionObserver", FakeObserver);
    server.listLocationsFn.mockResolvedValue(page([rowOf(1)]));
    server.listGroupLocationsFn.mockResolvedValue(page([rowOf(1)]));
    vi.mocked(companyOptionsFn).mockResolvedValue([
        { id: COMPANY, label: "PT Contoh Satu", hint: "PTA" },
        { id: OTHER_COMPANY, label: "PT Contoh Dua", hint: "PTB" },
    ]);
});
afterEach(() => {
    watched.clear();
    vi.unstubAllGlobals();
});

const own = company(COMPANY);
async function open(context: ActiveContext = own, search: LocationSearch = {}, actions = ["read", "write"]) {
    const onSearch = vi.fn();
    function Address() {
        const [at, setAt] = useState(search);
        const write = (next: Partial<LocationSearch>, replace?: boolean) => {
            onSearch(next, replace);
            setAt((before) => ({ ...before, ...next }));
        };
        return <LocationList context={context} search={at} onSearch={write} />;
    }
    const inGroup = context.kind === "group";
    const path = inGroup ? "/group/organization" : `/c/${COMPANY}/organization`;
    const prefix = inGroup ? "location_setup" : "location";
    const view = await renderScreen(
        path,
        () => <Address />,
        actions.map((action) => `${prefix}:${action}`),
    );
    return { ...view, onSearch, user: userEvent.setup() };
}
const button = (name: string | RegExp) => screen.findByRole<HTMLButtonElement>("button", { name });
const searchOf = (mock: typeof server.listLocationsFn) => mock.mock.calls.map(([{ data }]) => data.search);
const ownSearches = () => searchOf(server.listLocationsFn);
const columns = () => screen.getAllByRole("columnheader").map((cell) => cell.textContent);

test("a row shows the seven columns, with labels for the enum values (ui.md → List)", async () => {
    server.listLocationsFn.mockResolvedValue(
        page([rowOf(1), rowOf(2, { status: "inactive", kind: "warehouse", time_zone: "Asia/Makassar" })]),
    );
    await open();
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
    screen.getByRole("heading", { level: 1, name: "Lokasi" });
    screen.getByText("Tempat kerja karyawan di Perusahaan ini.");
    expect(columns()).toEqual(["Nama", "Kode", "Jenis", "Alamat", "Kabupaten/Kota", "Zona Waktu", "Status", "Detail"]);
    for (const name of ["LOK-2", "Gudang", "Jalan Contoh 2", "WITA", "Nonaktif"]) screen.getByRole("cell", { name });
    screen.getByRole("cell", { name: "Outlet" });
    screen.getByRole("cell", { name: "Aktif" });
    screen.getByText("2 Lokasi dimuat");
    screen.getByRole("heading", { level: 2, name: "Lokasi" }); // no total (ADR 0004)
    expect(screen.queryByRole("checkbox")).toBeNull();
    expect(screen.queryByRole("button", { name: "CSV" })).toBeNull();
    expect(ownSearches()).toEqual([{ sort: "name" }]);
});

test("the Group mode asks nothing before a Company is chosen, and hides the filters that need one", async () => {
    const { user, onSearch } = await open(group);
    await screen.findByText("Pilih Perusahaan", { selector: "p" });
    screen.getByText("Lokasi dikelola untuk satu Perusahaan setiap kali.");
    screen.getByText("Tempat kerja karyawan di setiap Perusahaan.");
    expect(screen.queryByRole("textbox", { name: "Cari" })).toBeNull();
    expect(screen.queryByRole("combobox", { name: "Jenis" })).toBeNull();
    expect(screen.queryByRole("combobox", { name: "Status" })).toBeNull();
    expect(screen.queryByRole("table")).toBeNull();
    expect(server.listGroupLocationsFn).not.toHaveBeenCalled();

    await user.click(await button(/^Perusahaan:/));
    await user.click(await screen.findByRole("option", { name: /PT Contoh Dua/ }));
    expect(onSearch).toHaveBeenLastCalledWith({ company: OTHER_COMPANY }, undefined);
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
    screen.getByRole("textbox", { name: "Cari" });
    expect(server.listGroupLocationsFn.mock.lastCall?.[0].data).toMatchObject({ companyId: OTHER_COMPANY });
});

test("another Company never shows the rows of the one before", async () => {
    const { user } = await open(group, { company: COMPANY });
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
    server.listGroupLocationsFn.mockImplementation(() => new Promise(() => {}));
    await user.click(await button(/^Perusahaan:/));
    await user.click(await screen.findByRole("option", { name: /PT Contoh Dua/ }));
    await screen.findByRole("status", { name: "Memuat data" });
    expect(screen.queryByRole("cell", { name: "Outlet Contoh 1" })).toBeNull();
});

test("the next page loads at the end, with the cursor, and the count says how many are loaded (FD04)", async () => {
    server.listLocationsFn.mockImplementation(async ({ data }) =>
        data.search.cursor ? page([rowOf(2)]) : page([rowOf(1)], "c1"),
    );
    await open();
    await screen.findByText("1 Lokasi dimuat");
    await arrive();
    await screen.findByText("2 Lokasi dimuat");
    expect(ownSearches()).toEqual([{ sort: "name" }, { sort: "name", cursor: "c1" }]);
    expect(screen.queryByRole("button", { name: "Muat Lagi" })).toBeNull();
});

test("a failed next page keeps the rows, and Coba Lagi loads it (ui.md → Next page failed)", async () => {
    server.listLocationsFn.mockImplementation(async ({ data }) => {
        if (data.search.cursor) throw failure({ status: 503, code: "unavailable", message: "Belum dapat." });
        return page([rowOf(1)], "c1");
    });
    const { user } = await open();
    await screen.findByText("1 Lokasi dimuat");
    await arrive();
    expect((await screen.findByRole("alert")).textContent).toContain("Lokasi berikutnya tidak dapat dimuat.");
    expect(screen.getByRole("alert").textContent).not.toContain("Belum dapat.");
    screen.getByRole("cell", { name: "Outlet Contoh 1" });
    server.listLocationsFn.mockResolvedValue(page([rowOf(2)]));
    await user.click(await button("Coba Lagi"));
    await screen.findByText("2 Lokasi dimuat");
    expect(screen.queryByRole("alert")).toBeNull();
});

test("a failed first read says so above the table, and the filter row stays usable (DS-M08)", async () => {
    server.listLocationsFn.mockRejectedValue(failure({ status: 504, code: "timeout", message: "Terlalu lama." }));
    const { user } = await open();
    expect((await screen.findByRole("alert")).textContent).toContain("Terlalu lama.");
    screen.getByRole("textbox", { name: "Cari" });
    server.listLocationsFn.mockResolvedValue(page([rowOf(1)]));
    await user.click(await button("Coba Lagi"));
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
});

test("each filter writes the address, reads the list again, and keeps the old rows until then (DS-M04)", async () => {
    const { user, onSearch } = await open();
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
    server.listLocationsFn.mockImplementation(() => new Promise(() => {}));
    await user.click(screen.getByRole("combobox", { name: "Jenis" }));
    await user.click(await screen.findByRole("option", { name: "Gudang" }));
    expect(onSearch).toHaveBeenLastCalledWith({ kind: "warehouse" }, undefined);
    screen.getByRole("cell", { name: "Outlet Contoh 1" }); // dimmed, not gone
    await user.click(screen.getByRole("combobox", { name: "Status" }));
    await user.click(await screen.findByRole("option", { name: "Nonaktif" }));
    expect(onSearch).toHaveBeenLastCalledWith({ status: "inactive" }, undefined);
    await user.type(screen.getByRole("textbox", { name: "Cari" }), "lok");
    await waitFor(() => expect(onSearch).toHaveBeenLastCalledWith({ q: "lok" }, true));
    await waitFor(() =>
        expect(ownSearches().at(-1)).toEqual({ q: "lok", kind: "warehouse", status: "inactive", sort: "name" }),
    );
    await user.click(await button("Hapus Filter"));
    expect(onSearch).toHaveBeenLastCalledWith({ q: undefined, kind: undefined, status: undefined }, undefined);
    expect(screen.getByRole<HTMLInputElement>("textbox", { name: "Cari" }).value).toBe("");
});

test("a change of a filter scrolls the table to the top", async () => {
    const { user } = await open();
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
    const box = screen.getByRole("region", { name: "Lokasi" });
    const scrollTo = vi.fn();
    box.scrollTo = scrollTo;
    await user.click(screen.getByRole("combobox", { name: "Status" }));
    await user.click(await screen.findByRole("option", { name: "Aktif" }));
    await waitFor(() => expect(scrollTo).toHaveBeenCalledWith({ top: 0 }));
});

test("the header Nama turns the sort, and the default stays out of the address (FD04)", async () => {
    const { user, onSearch } = await open();
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
    await user.click(await button("Nama"));
    expect(onSearch).toHaveBeenLastCalledWith({ sort: "-name" }, undefined);
    await waitFor(() => expect(ownSearches().at(-1)).toEqual({ sort: "-name" }));
    await user.click(await button("Nama"));
    expect(onSearch).toHaveBeenLastCalledWith({ sort: undefined }, undefined);
});

test("no record and no match have their own text (DS-G06)", async () => {
    server.listLocationsFn.mockResolvedValue(page([]));
    const first = await open();
    await screen.findByText("Belum ada Lokasi");
    screen.getByText("Tambahkan tempat kerja pertama Perusahaan ini.");
    first.unmount();
    const reader = await open(own, {}, ["read"]);
    await screen.findByText("Belum ada Lokasi");
    expect(screen.queryByText("Tambahkan tempat kerja pertama Perusahaan ini.")).toBeNull();
    reader.unmount();
    await open(own, { status: "inactive" }, ["read"]);
    await screen.findByText("Lokasi tidak ditemukan");
    screen.getByText("Ubah pencarian atau filter.");
});

test("Companies that do not load say so and can be asked again (DS-M08)", async () => {
    vi.mocked(companyOptionsFn).mockRejectedValue(
        failure({ status: 503, code: "unavailable", message: "Belum dapat." }),
    );
    const { user } = await open(group);
    expect((await screen.findByRole("alert")).textContent).toContain("Belum dapat.");
    vi.mocked(companyOptionsFn).mockResolvedValue([{ id: COMPANY, label: "PT Contoh Satu", hint: "PTA" }]);
    await user.click(await button("Coba Lagi"));
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
});

const FAR = "00000000-0000-4000-8000-0000000000f1";
const FIRST = { id: COMPANY, label: "PT Contoh Satu", hint: "PTA" };
const notYet = (message = "Nama belum dapat.") => failure({ status: 503, code: "unavailable", message });
/** The lookup of a name sends `ids`. The first options send none. */
function companyReads(read: { named: () => Promise<(typeof FIRST)[]>; first: () => Promise<(typeof FIRST)[]> }) {
    vi.mocked(companyOptionsFn).mockImplementation(async ({ data }) => (data.ids ? read.named() : read.first()));
}

test("a failed name of a Company beyond the first options says so, and Coba Lagi asks for it again (FU04)", async () => {
    let fails = true;
    const first = vi.fn(async () => [FIRST]);
    companyReads({
        first,
        named: async () => {
            if (fails) throw notYet();
            return [{ id: FAR, label: "PT Contoh Jauh", hint: "PTJ" }];
        },
    });
    const { user } = await open(group, { company: FAR });
    expect((await screen.findByRole("alert")).textContent).toContain("Nama belum dapat.");
    fails = false;
    first.mockClear();
    await user.click(await button("Coba Lagi"));
    await button("Perusahaan: PT Contoh Jauh");
    expect(screen.queryByRole("alert")).toBeNull();
    expect(first).not.toHaveBeenCalled();
});

test("when both reads of the Companies fail there is one alert, and Coba Lagi asks for both", async () => {
    let fails = true;
    companyReads({
        first: async () => {
            if (fails) throw notYet("Daftar belum dapat.");
            return [FIRST];
        },
        named: async () => {
            if (fails) throw notYet();
            return [{ id: FAR, label: "PT Contoh Jauh", hint: "PTJ" }];
        },
    });
    const { user } = await open(group, { company: FAR });
    await screen.findByRole("alert");
    await waitFor(() => expect(companyOptionsFn).toHaveBeenCalledTimes(2));
    expect(screen.getAllByRole("alert")).toHaveLength(1);
    fails = false;
    await user.click(await button("Coba Lagi"));
    await button("Perusahaan: PT Contoh Jauh");
    expect(screen.queryByRole("alert")).toBeNull();
});

test("a failed name of a Company that the first options hold shows no error", async () => {
    const named = vi.fn(async (): Promise<(typeof FIRST)[]> => {
        throw notYet();
    });
    companyReads({ first: async () => [FIRST], named });
    await open(group, { company: COMPANY });
    await button("Perusahaan: PT Contoh Satu");
    await waitFor(() => expect(named).toHaveBeenCalled());
    await act(async () => {}); // the rejection reaches the query
    expect(screen.queryByRole("alert")).toBeNull();
});

test.each([
    ["company", own, `/c/${COMPANY}/locations`],
    ["group", group, `/group/locations/${OTHER_COMPANY}`],
])(
    "in the %s mode the name and Detail open the Location, and Tambah Lokasi opens the new page",
    async (_, at, base) => {
        await open(at, at.kind === "group" ? { company: OTHER_COMPANY } : {});
        const name = await screen.findByRole("link", { name: "Outlet Contoh 1" });
        const href = `${base}/00000000-0000-4000-8000-000000000001`;
        expect(name.getAttribute("href")).toBe(href);
        expect(screen.getByRole("link", { name: "Buka detail Outlet Contoh 1" }).getAttribute("href")).toBe(href);
        const add = await screen.findByRole("link", { name: "Tambah Lokasi" });
        expect(add.getAttribute("href")).toBe(`${base}/new`);
    },
);

test("a reader and the Group mode without a Company have no Tambah Lokasi", async () => {
    const reader = await open(own, {}, ["read"]);
    await screen.findByRole("cell", { name: "Outlet Contoh 1" });
    expect(screen.queryByRole("link", { name: "Tambah Lokasi" })).toBeNull();
    reader.unmount();
    await open(group);
    await screen.findByText("Pilih Perusahaan", { selector: "p" });
    expect(screen.queryByRole("link", { name: "Tambah Lokasi" })).toBeNull();
});

test("after a delete the title of the list takes the focus (DS-A07)", async () => {
    const { router } = await open();
    const title = await screen.findByRole("heading", { level: 1, name: "Lokasi" });
    expect(document.activeElement).not.toBe(title);
    await act(() => router.navigate({ to: ".", state: { focusTitle: true } }));
    await waitFor(() => expect(document.activeElement).toBe(title));
});
