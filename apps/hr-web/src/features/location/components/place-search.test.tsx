import { Input } from "@hris/ui/input";
import { screen, waitFor } from "@testing-library/react";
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

beforeEach(() => {
    vi.resetAllMocks();
    server.searchPlacesFn.mockResolvedValue([PLACE]);
    server.searchGroupPlacesFn.mockResolvedValue([PLACE]);
});

function Harness({ place, start }: { place: Place; start: string }) {
    const [address, setAddress] = useState(start);
    return (
        <>
            <Input aria-label="Alamat" value={address} onChange={(event) => setAddress(event.target.value)} />
            <PlaceSearch place={place} address={address} region={region} onPoint={onPoint} />
        </>
    );
}

async function open(start = "Jalan Contoh 1", place = own) {
    const path = place.mode === "group" ? "/group" : `/c/${COMPANY}`;
    await renderScreen(path, () => <Harness place={place} start={start} />, []);
    return userEvent.setup();
}
const searchButton = () => screen.findByRole<HTMLButtonElement>("button", { name: "Cari di Peta" });
const query = "Jalan Contoh 1, Gambir, Kota Administrasi Jakarta Pusat";

test("AC13: typing an address sends nothing, and the button sends one call (BR12)", async () => {
    const user = await open("");
    expect(screen.queryByRole("button", { name: "Cari di Peta" })).toBeNull();
    await user.type(screen.getByRole("textbox", { name: "Alamat" }), "Jalan Contoh 1");
    expect(server.searchPlacesFn).not.toHaveBeenCalled();
    await user.click(await searchButton());
    await screen.findByRole("button", { name: PLACE.label });
    expect(server.searchPlacesFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: { kind: "company", companyId: COMPANY }, q: query },
    });
});

test("the button says that it searches and takes no second press", async () => {
    server.searchPlacesFn.mockReturnValue(new Promise(() => {}) as never);
    const user = await open();
    await user.click(await searchButton());
    const busy = await screen.findByRole<HTMLButtonElement>("button", { name: "Mencari..." });
    expect(busy.disabled).toBe(true);
    await user.click(busy);
    expect(server.searchPlacesFn).toHaveBeenCalledOnce();
});

test("BR14: at most 5 results with the credit; a choice gives the point only", async () => {
    const many = Array.from({ length: 7 }, (_, index) => ({ ...PLACE, label: `Tempat ${index + 1}`, latitude: index }));
    server.searchPlacesFn.mockResolvedValue(many);
    const user = await open();
    expect(screen.queryByText("© OpenStreetMap")).toBeNull();
    await user.click(await searchButton());
    await screen.findByText("© OpenStreetMap");
    expect(screen.getAllByRole("listitem")).toHaveLength(5);
    await user.click(screen.getByRole("button", { name: "Tempat 3" }));
    expect(onPoint).toHaveBeenCalledExactlyOnceWith({ latitude: 2, longitude: PLACE.longitude });
    expect(screen.getByRole<HTMLInputElement>("textbox", { name: "Alamat" }).value).toBe("Jalan Contoh 1");
});

test("no result has its text", async () => {
    server.searchPlacesFn.mockResolvedValue([]);
    const user = await open();
    await user.click(await searchButton());
    await screen.findByText("Alamat tidak ditemukan. Coba alamat yang lebih singkat, atau klik peta.");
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
