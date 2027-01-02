import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { RECORD, REGION } from "../fake-api";
import * as functions from "../location.functions";
import { chosenOf } from "../location.form";
import type { Place } from "../location.mode";
import type { Region } from "../location.server";
import { RegionBox } from "./region-box";

vi.mock("../location.functions");
const server = vi.mocked(functions);
const own: Place = { mode: "company", companyId: COMPANY };
const onChoose = vi.fn();
const district: Region = {
    ...REGION,
    village_code: null,
    village_name: null,
    postal_code: null,
};
const LABEL = "Sosromenduran, Gedongtengen, Kota Yogyakarta, DI Yogyakarta 55271";
const BOX = "Wilayah: Cari kelurahan, kecamatan, atau kode pos";

beforeEach(() => {
    vi.resetAllMocks();
    server.searchRegionsFn.mockResolvedValue([REGION, district]);
});

/** The trigger, whatever it names. */
const trigger = () => screen.getByRole("combobox", { name: /^Wilayah:/ });

async function open(chosen = chosenOf(undefined), error?: string) {
    await renderScreen(
        `/c/${COMPANY}`,
        () => <RegionBox place={own} chosen={chosen} onChoose={onChoose} error={error} />,
        [],
    );
    const user = userEvent.setup();
    await user.click(trigger());
    return user;
}
const input = () => screen.getByRole("combobox", { name: "Cari kelurahan, kecamatan, atau kode pos" });
const status = () => screen.getByRole("status").textContent;
const asked = () => server.searchRegionsFn.mock.calls.map(([options]) => options.data.q);

test("BR19: a search starts at 3 characters, after a rest, with one call", async () => {
    const user = await open();
    await user.type(input(), "so");
    await new Promise((done) => setTimeout(done, 400));
    expect(asked()).toEqual([]);
    expect(status()).toBe("");
    await user.type(input(), "sro ");
    expect(asked()).toEqual([]);
    expect(status()).toBe("Mencari...");
    await screen.findByRole("option", { name: LABEL });
    expect(asked()).toEqual(["sosro"]);
    screen.getByRole("option", { name: "Kecamatan Gedongtengen, Kota Yogyakarta, DI Yogyakarta" });
    expect(status()).toBe("");
});

test("an older answer never replaces a newer one", async () => {
    let late: (value: Region[]) => void = () => {};
    server.searchRegionsFn.mockImplementationOnce(() => new Promise((done) => (late = done)) as never);
    server.searchRegionsFn.mockResolvedValue([district]);
    const user = await open();
    await user.type(input(), "sos");
    await waitFor(() => expect(asked()).toEqual(["sos"]));
    await user.type(input(), "r");
    await screen.findByRole("option", { name: /^Kecamatan/ });
    late([REGION]);
    await new Promise((done) => setTimeout(done, 20));
    expect(screen.queryByRole("option", { name: LABEL })).toBeNull();
});

test("the old options go away while the next text waits", async () => {
    const user = await open();
    await user.type(input(), "sos");
    await screen.findByRole("option", { name: LABEL });
    await user.type(input(), "x");
    expect(screen.queryByRole("option")).toBeNull();
    expect(status()).toBe("Mencari...");
});

test("no result and 20 results have their texts", async () => {
    server.searchRegionsFn.mockResolvedValue([]);
    const user = await open();
    await user.type(input(), "zzz");
    await screen.findByText("Wilayah tidak ditemukan. Coba nama kecamatan atau kode pos.");
    server.searchRegionsFn.mockResolvedValue(
        Array.from({ length: 20 }, (_, index) => ({ ...district, district_code: `${index}` })),
    );
    await user.type(input(), "y");
    await screen.findByText("Hanya 20 hasil pertama. Tambahkan nama kota.");
});

test("a failed search offers Coba Lagi, which keeps the list open and the focus in the search", async () => {
    server.searchRegionsFn.mockRejectedValueOnce(failure({ status: 503, code: "unavailable" }));
    const user = await open();
    await user.type(input(), "sos");
    const shown = await screen.findByText("Wilayah tidak dapat dimuat.");
    // A failure is for the eye too, not for a screen reader only.
    expect(shown.className).not.toContain("sr-only");
    await user.tab();
    await user.keyboard("{Enter}");
    await screen.findByRole("option", { name: LABEL });
    expect(document.activeElement).toBe(input());
    expect(onChoose).not.toHaveBeenCalled();
});

test("AC18: the keyboard chooses, and each choice reaches the form, also the same one again", async () => {
    const user = await open();
    await user.type(input(), "sos");
    await screen.findByRole("option", { name: LABEL });
    await user.keyboard("{Enter}");
    expect(onChoose).toHaveBeenCalledExactlyOnceWith(REGION);
    screen.getByRole("combobox", { name: BOX }).focus();
    await user.keyboard("{ArrowDown}");
    await user.type(input(), "sos");
    await screen.findByRole("option", { name: LABEL });
    await user.keyboard("{ArrowDown}{Enter}");
    expect(onChoose).toHaveBeenLastCalledWith(district);
});

test("the chosen levels show as text below the box, and the message of the field too", async () => {
    await renderScreen(
        `/c/${COMPANY}`,
        () => <RegionBox place={own} chosen={chosenOf(RECORD)} onChoose={onChoose} error="Pilih wilayah." />,
        [],
    );
    for (const term of ["Kelurahan/Desa", "Kecamatan", "Kabupaten/Kota", "Provinsi"]) screen.getByText(term);
    screen.getByText("DKI Jakarta");
    const box = trigger();
    expect(box.getAttribute("aria-invalid")).toBe("true");
    const described = box.getAttribute("aria-describedby") ?? "";
    expect(document.getElementById(described)?.textContent).toBe("Pilih wilayah.");
});

test("a district without a village shows three levels", async () => {
    const chosen = { ...chosenOf(RECORD), village_name: null } as ReturnType<typeof chosenOf>;
    await renderScreen(`/c/${COMPANY}`, () => <RegionBox place={own} chosen={chosen} onChoose={onChoose} />, []);
    expect(screen.queryByText("Kelurahan/Desa")).toBeNull();
    screen.getByText("Kabupaten/Kota");
});

test.each([
    ["a village", chosenOf(RECORD), "Gambir, Gambir"],
    ["a district", { ...chosenOf(RECORD), village_name: null } as ReturnType<typeof chosenOf>, "Kecamatan Gambir"],
])("the box names %s as its value; the search keeps the hint", async (_, chosen, name) => {
    await open(chosen);
    // The open list takes the focus, and it hides the page from the queries by role.
    const shown = screen.getByText(name, { selector: "button span" });
    expect(shown.closest("button")?.getAttribute("aria-label")).toBe(`Wilayah: ${name}`);
    // A value does not look like a hint.
    expect(shown.className).not.toContain("muted");
    expect(input().getAttribute("placeholder")).toBe("Cari kelurahan, kecamatan, atau kode pos");
});

test("without a region the box shows the hint", async () => {
    await renderScreen(`/c/${COMPANY}`, () => <RegionBox place={own} chosen={null} onChoose={onChoose} />, []);
    expect(trigger().getAttribute("aria-label")).toBe(BOX);
    expect(screen.getByText("Cari kelurahan, kecamatan, atau kode pos").className).toContain("muted");
});

test("a choice of the region that is chosen already reaches the form again", async () => {
    const chosen = chosenOf(RECORD);
    const same = { ...REGION, ...chosen } as Region;
    server.searchRegionsFn.mockResolvedValue([same]);
    const user = await open(chosen);
    await user.type(input(), "gam");
    await user.click(await screen.findByRole("option"));
    expect(onChoose).toHaveBeenCalledExactlyOnceWith(same);
});
