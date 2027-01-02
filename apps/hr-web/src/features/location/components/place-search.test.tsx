import { Input } from "@hris/ui/input";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { PLACE, RECORD } from "../fake-api";
import * as functions from "../location.functions";
import { chosenOf } from "../location.form";
import type { Place } from "../location.mode";
import { PlaceSearch } from "./place-search";

vi.mock("../location.functions");
const server = vi.mocked(functions);
const own: Place = { mode: "company", companyId: COMPANY };
const region = chosenOf(RECORD);
const onPoint = vi.fn();
const onSubmit = vi.fn();

beforeEach(() => {
    vi.resetAllMocks();
    server.searchPlacesFn.mockResolvedValue([PLACE]);
    server.searchGroupPlacesFn.mockResolvedValue([PLACE]);
});

function Harness({ place, start }: { place: Place; start: string }) {
    const [address, setAddress] = useState(start);
    return (
        <form
            onSubmit={(event) => {
                event.preventDefault();
                onSubmit();
            }}
        >
            <Input aria-label="Alamat" value={address} onChange={(event) => setAddress(event.target.value)} />
            <PlaceSearch place={place} address={address} region={region} onPoint={onPoint}>
                <div data-testid="map" />
            </PlaceSearch>
            <button type="submit">Simpan</button>
        </form>
    );
}

async function open(start = "Jalan Contoh 1", place = own) {
    const path = place.mode === "group" ? "/group" : `/c/${COMPANY}`;
    await renderScreen(path, () => <Harness place={place} start={start} />, []);
    return userEvent.setup();
}
const box = () => screen.getByRole<HTMLInputElement>("textbox", { name: "Cari di Peta" });
const searchButton = () => screen.findByRole<HTMLButtonElement>("button", { name: "Cari" });
const query = "Jalan Contoh 1, Gambir, Kota Administrasi Jakarta Pusat";
const company = { context: { kind: "company", companyId: COMPANY } };
const many = Array.from({ length: 7 }, (_, index) => ({ ...PLACE, label: `Tempat ${index + 1}`, latitude: index }));

test("AC13: typing sends nothing, and the button sends the text of the box (BR12)", async () => {
    const user = await open();
    expect(box().placeholder).toBe("Cari tempat atau alamat");
    await user.type(box(), "Stasiun Contoh");
    expect(server.searchPlacesFn).not.toHaveBeenCalled();
    await user.click(await searchButton());
    await screen.findByRole("button", { name: PLACE.label });
    expect(server.searchPlacesFn).toHaveBeenCalledExactlyOnceWith({ data: { ...company, q: "Stasiun Contoh" } });
});

test("an empty box takes the address, the district, and the regency", async () => {
    const user = await open();
    await user.click(await searchButton());
    await screen.findByRole("button", { name: PLACE.label });
    expect(server.searchPlacesFn).toHaveBeenCalledExactlyOnceWith({ data: { ...company, q: query } });
});

test("Enter in the box searches and never submits the form", async () => {
    const user = await open();
    await user.type(box(), "Stasiun Contoh{Enter}");
    await screen.findByRole("button", { name: PLACE.label });
    expect(server.searchPlacesFn).toHaveBeenCalledOnce();
    expect(onSubmit).not.toHaveBeenCalled();
});

test("a text below 3 characters, or no text at all, cannot search", async () => {
    const user = await open("");
    expect((await searchButton()).disabled).toBe(true);
    await user.type(box(), "ab{Enter}");
    expect((await searchButton()).disabled).toBe(true);
    expect(server.searchPlacesFn).not.toHaveBeenCalled();
    expect(onSubmit).not.toHaveBeenCalled();
    await user.type(box(), "c");
    expect((await searchButton()).disabled).toBe(false);
});

test("the button says that it searches and takes no second search", async () => {
    server.searchPlacesFn.mockReturnValue(new Promise(() => {}) as never);
    const user = await open();
    await user.type(box(), "Stasiun{Enter}");
    const busy = await screen.findByRole<HTMLButtonElement>("button", { name: "Mencari..." });
    expect(busy.disabled).toBe(true);
    await user.type(box(), "{Enter}");
    expect(server.searchPlacesFn).toHaveBeenCalledOnce();
});

describe("the results over the map", () => {
    test("BR14: at most 5 results with the credit; the first takes the keyboard, arrows move", async () => {
        server.searchPlacesFn.mockResolvedValue(many);
        const user = await open();
        expect(screen.queryByText("© OpenStreetMap")).toBeNull();
        await user.click(await searchButton());
        await screen.findByText("© OpenStreetMap");
        expect(screen.getAllByRole("listitem")).toHaveLength(5);
        const result = (name: string) => screen.getByRole("button", { name });
        await waitFor(() => expect(document.activeElement).toBe(result("Tempat 1")));
        await user.keyboard("{ArrowDown}{ArrowDown}");
        expect(document.activeElement).toBe(result("Tempat 3"));
        await user.keyboard("{ArrowUp}");
        expect(document.activeElement).toBe(result("Tempat 2"));
    });

    test("a choice gives the point only, closes the list, and gives the focus back", async () => {
        server.searchPlacesFn.mockResolvedValue(many);
        const user = await open();
        await user.click(await searchButton());
        await user.click(await screen.findByRole("button", { name: "Tempat 3" }));
        expect(onPoint).toHaveBeenCalledExactlyOnceWith({ latitude: 2, longitude: PLACE.longitude });
        expect(screen.queryByRole("list")).toBeNull();
        expect(document.activeElement).toBe(box());
        expect(screen.getByRole<HTMLInputElement>("textbox", { name: "Alamat" }).value).toBe("Jalan Contoh 1");
    });

    test("Escape closes the list and gives the focus back", async () => {
        const user = await open();
        await user.click(await searchButton());
        const first = await screen.findByRole("button", { name: PLACE.label });
        await waitFor(() => expect(document.activeElement).toBe(first));
        await user.keyboard("{Escape}");
        expect(screen.queryByRole("list")).toBeNull();
        expect(document.activeElement).toBe(box());
        expect(onPoint).not.toHaveBeenCalled();
    });

    test("a press on the map, and a Tab to another field, close the list", async () => {
        const user = await open();
        await user.click(await searchButton());
        await screen.findByRole("list");
        await user.click(screen.getByTestId("map"));
        expect(screen.queryByRole("list")).toBeNull();
        await user.click(await searchButton());
        const list = await screen.findByRole("list");
        await waitFor(() => expect(list.contains(document.activeElement)).toBe(true));
        await user.tab();
        expect(screen.queryByRole("list")).toBeNull();
    });

    test("a result does not take the keyboard from a field that the person writes in", async () => {
        let answer: (value: (typeof PLACE)[]) => void = () => {};
        server.searchPlacesFn.mockReturnValue(new Promise((done) => (answer = done)) as never);
        const user = await open();
        await user.type(box(), "Stasiun{Enter}");
        const address = screen.getByRole("textbox", { name: "Alamat" });
        await user.click(address);
        answer([PLACE]);
        const result = await screen.findByRole("button", { name: PLACE.label });
        expect(document.activeElement).toBe(address);
        expect(within(screen.getByRole("list")).getByRole("button")).toBe(result);
    });
});

test("no result has its text", async () => {
    server.searchPlacesFn.mockResolvedValue([]);
    const user = await open();
    await user.click(await searchButton());
    const note = await screen.findByText("Alamat tidak ditemukan. Coba alamat yang lebih singkat, atau klik peta.");
    expect(note.closest('[role="status"]')).not.toBeNull();
});

describe("a refused search has its text, and the button works again (BR13)", () => {
    test.each([
        [429, "rate_limited", "Pencarian sedang ramai. Coba lagi sebentar."],
        [503, "unavailable", "Pencarian alamat sedang tidak tersedia. Klik peta atau isi koordinat."],
        [504, "timeout", "Pencarian alamat sedang tidak tersedia. Klik peta atau isi koordinat."],
    ])("%i", async (status, code, text) => {
        server.searchPlacesFn.mockRejectedValue(failure({ status, code }));
        const user = await open();
        await user.click(await searchButton());
        await screen.findByText(text);
        await waitFor(async () => expect((await searchButton()).disabled).toBe(false));
    });
});

test("the Group mode searches for the named Company", async () => {
    const user = await open("Jalan Contoh 1", { mode: "group", companyId: COMPANY });
    await user.click(await searchButton());
    await screen.findByRole("button", { name: PLACE.label });
    expect(server.searchGroupPlacesFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: { kind: "group" }, companyId: COMPANY, q: query },
    });
    expect(server.searchPlacesFn).not.toHaveBeenCalled();
});
