// What a page does after an action. Only server functions and the map engine (WebGL) are fakes.
import { toast } from "@hris/ui/toaster";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { StrictMode } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { LOCATION, RECORD, REGION } from "../fake-api";
import * as functions from "../location.functions";
import type { Place } from "../location.mode";
import { LocationPage, NewLocationPage } from "./location-page";

vi.mock("../location.functions");
vi.mock("#/features/organization/organization.functions", () => ({ companyOptionsFn: async () => [] }));
vi.mock("../map/map.functions", () => ({ mapStyleFn: async () => ({ styleUrl: null }) }));

const server = vi.mocked(functions);
const own: Place = { mode: "company", companyId: COMPANY };
const prepared: Place = { mode: "group", companyId: COMPANY };
const OWN_LIST = `/c/${COMPANY}/locations`;
const GROUP_LIST = `/group/locations?company=${COMPANY}`;

beforeEach(() => {
    vi.clearAllMocks();
    server.getLocationFn.mockResolvedValue(RECORD);
    server.getGroupLocationFn.mockResolvedValue(RECORD);
    server.addLocationFn.mockResolvedValue(RECORD);
    server.addGroupLocationFn.mockResolvedValue(RECORD);
    server.searchRegionsFn.mockResolvedValue([REGION]);
    server.searchGroupRegionsFn.mockResolvedValue([REGION]);
});

async function open(place: Place, page: () => React.ReactNode) {
    const prefix = place.mode === "group" ? "location_setup" : "location";
    const keys = ["read", "write", "delete"].map((action) => `${prefix}:${action}`);
    const path = place.mode === "group" ? "/group" : `/c/${COMPANY}`;
    // StrictMode as in the app: it runs each effect twice.
    const view = await renderScreen(path, () => <StrictMode>{page()}</StrictMode>, keys);
    return { ...view, user: userEvent.setup() };
}
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const field = (name: RegExp) => screen.getByRole<HTMLInputElement>("textbox", { name });

async function fillNew(user: ReturnType<typeof userEvent.setup>) {
    await screen.findByRole("heading", { level: 1, name: "Tambah Lokasi" });
    await user.type(field(/^Kode(?! Pos)/), "JKT-02");
    await user.type(field(/^Nama/), "Outlet Baru");
    await user.click(screen.getByRole("radio", { name: "Outlet" }));
    await user.type(field(/^Alamat/), "Jalan Contoh 2");
    await user.click(screen.getByRole("combobox", { name: /^Wilayah:/ }));
    await user.type(screen.getByRole("combobox", { name: "Cari kelurahan, kecamatan, atau kode pos" }), "sos");
    await user.click(await screen.findByRole("option", { name: /Gedongtengen/ }));
}

test.each([
    ["company", own, `${OWN_LIST}/${LOCATION}`],
    ["group", prepared, `/group/locations/${COMPANY}/${LOCATION}`],
])("Tambah replaces the empty form with the record in the %s mode", async (_, place, detail) => {
    const { router, user } = await open(place, () => <NewLocationPage place={place} />);
    await screen.findByRole("heading", { level: 1, name: "Tambah Lokasi" });
    const entries = router.history.length;
    await fillNew(user);
    await user.click(await button("Tambah"));
    await waitFor(() => expect(router.state.location.pathname).toBe(detail));
    expect(router.history.length).toBe(entries); // Back does not return to the empty form
    // The record of the answer is there before the next read.
    expect(server.getLocationFn).not.toHaveBeenCalled();
    expect(server.getGroupLocationFn).not.toHaveBeenCalled();
});

test.each([
    ["company", own, OWN_LIST],
    ["group", prepared, GROUP_LIST],
])("Hapus in the %s mode opens the list, asks it for the focus, and shows no error", async (_, place, list) => {
    const gone = async () => {
        const missing = failure({ status: 404, code: "not_found" });
        server.getLocationFn.mockRejectedValue(missing);
        server.getGroupLocationFn.mockRejectedValue(missing);
    };
    server.removeLocationFn.mockImplementation(gone);
    server.removeGroupLocationFn.mockImplementation(gone);
    const { router, user, queryClient, refresh } = await open(place, () => (
        <LocationPage place={place} id={LOCATION} />
    ));
    // The app reads the Locations again after an action.
    refresh.mockImplementation((...keys) =>
        keys.forEach((queryKey) => void queryClient.invalidateQueries({ queryKey })),
    );
    await screen.findByRole("heading", { level: 1, name: RECORD.name });
    const entries = router.history.length;
    await user.click(await button("Hapus"));
    const dialog = await screen.findByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Hapus" }));
    await waitFor(() => expect(router.state.location.href).toBe(list));
    expect(router.state.location.state.focusTitle).toBe(true);
    expect(router.history.length).toBe(entries);
    await act(() => new Promise((done) => setTimeout(done, 20)));
    expect(screen.queryByRole("heading", { name: "Halaman tidak dapat dimuat" })).toBeNull();
});

/** A server answer that the test sends when it wants to. */
function held<T>() {
    let answer: (value: T) => void = () => {};
    const promise = new Promise<T>((done) => {
        answer = done;
    });
    return { promise, answer };
}
/** No route of the test renders it, so the page of the request is gone. */
const ELSEWHERE = `/c/${OTHER_COMPANY}/elsewhere`;
// The toaster of the test leaves with the page, so the test watches the call.
const toasted = vi.spyOn(toast, "success");
const settle = () => act(() => new Promise((done) => setTimeout(done, 50)));

test.each([
    ["company", own],
    ["group", prepared],
])("a late answer of Tambah does not move a person who left, in the %s mode", async (_, place) => {
    const late = held<typeof RECORD>();
    server.addLocationFn.mockReturnValue(late.promise);
    server.addGroupLocationFn.mockReturnValue(late.promise);
    const { router, user, refresh } = await open(place, () => <NewLocationPage place={place} />);
    await fillNew(user);
    await user.click(await button("Tambah"));
    await act(async () => void router.navigate({ href: ELSEWHERE }));
    await user.click(await button("Buang"));
    await waitFor(() => expect(screen.queryByRole("heading", { name: "Tambah Lokasi" })).toBeNull());
    await act(async () => late.answer(RECORD));
    await settle();
    expect(toasted).toHaveBeenCalledExactlyOnceWith("Lokasi disimpan");
    expect(router.state.location.pathname).toBe(ELSEWHERE);
    expect(refresh).toHaveBeenCalled();
});

test.each([
    ["company", own],
    ["group", prepared],
])("a late answer of Hapus does not move a person who left, in the %s mode", async (_, place) => {
    const late = held<undefined>();
    server.removeLocationFn.mockReturnValue(late.promise);
    server.removeGroupLocationFn.mockReturnValue(late.promise);
    const { router, user, refresh } = await open(place, () => <LocationPage place={place} id={LOCATION} />);
    await screen.findByRole("heading", { level: 1, name: RECORD.name });
    await user.click(await button("Hapus"));
    const dialog = await screen.findByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Hapus" }));
    await act(async () => void router.navigate({ href: ELSEWHERE }));
    await waitFor(() => expect(screen.queryByRole("heading", { name: RECORD.name })).toBeNull());
    await act(async () => late.answer(undefined));
    await settle();
    expect(toasted).toHaveBeenCalledExactlyOnceWith("Lokasi dihapus");
    expect(router.state.location.pathname).toBe(ELSEWHERE);
    expect(refresh).toHaveBeenCalled();
});
