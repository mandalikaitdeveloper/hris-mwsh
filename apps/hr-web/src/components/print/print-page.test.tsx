import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { z } from "zod";
import { COMPANY } from "../../../test/mock-api";
import { failure, renderScreen } from "../../../test/screen";
import { offerPrint } from "./print-channel";
import { PrintPage } from "./print-page";

const schema = z.object({ q: z.string() });
const print = vi.fn();
const dialog = vi.fn();
const setHash = (hash: string) => window.history.replaceState(null, "", `/c/${COMPANY}/print/accounts${hash}`);
const ANSWER = {
    columns: [
        { key: "name", label: "Nama" },
        { key: "role", label: "Jabatan" },
    ],
    rows: [
        ["Budi <b>Santoso</b>", "HR · Manager"],
        ["Sari", ""],
    ],
    total: 2,
    printed_at: "2027-01-02T01:30:00Z",
    filters: ['Cari "bud"', "Status Akses: Aktif"],
};
let list: ReturnType<typeof offerPrint>;

beforeEach(() => {
    print.mockReset().mockResolvedValue(ANSWER);
    dialog.mockReset();
    vi.stubGlobal("print", dialog);
    Object.defineProperty(document, "fonts", { value: { ready: Promise.resolve() }, configurable: true }); // not in happy-dom
    list = offerPrint({ q: "bud" });
    setHash(`#${list.name}`);
});
afterEach(() => {
    list.close();
    vi.unstubAllGlobals();
    vi.useRealTimers();
});
const open = (path = `/c/${COMPANY}/accounts`) =>
    renderScreen(path, () => <PrintPage title="Pengguna" schema={schema} print={print} />, []);

test("the tab asks the list, prints once after the data is there, and shows who and when (DS-P01)", async () => {
    let answer: (value: typeof ANSWER) => void = () => {};
    print.mockReturnValue(new Promise((done) => (answer = done)));
    await open();
    screen.getByText("Menyiapkan data cetak...");
    await waitFor(() => expect(print).toHaveBeenCalledExactlyOnceWith({ q: "bud" }));
    expect(dialog).not.toHaveBeenCalled();
    await act(async () => answer(ANSWER));
    await waitFor(() => expect(dialog).toHaveBeenCalledOnce());

    screen.getByRole("heading", { level: 1, name: "Pengguna" });
    screen.getByText("PT Contoh Satu");
    screen.getByText('Cari "bud" · Status Akses: Aktif');
    screen.getByText("Dicetak 2 Jan 2027, 08.30 WIB oleh Sari Wulandari");
    screen.getByText("2 baris");
    expect(screen.getAllByRole("columnheader").map((cell) => cell.textContent)).toEqual(["Nama", "Jabatan"]);
    screen.getByRole("cell", { name: "Budi <b>Santoso</b>" }); // FS03: a name is text
    screen.getByRole("cell", { name: "—" });
    fireEvent.click(screen.getByRole("button", { name: "Cetak" }));
    expect(dialog).toHaveBeenCalledTimes(2);
});

test("the Group mode names the Group, and a report without a filter says so", async () => {
    print.mockResolvedValue({ ...ANSWER, filters: [] });
    await open("/group/accounts");
    await screen.findByText("Grup");
    screen.getByText("Semua data");
});

test("no data: a text, and no print dialog", async () => {
    print.mockResolvedValue({ ...ANSWER, rows: [], total: 0 });
    await open();
    await screen.findByText("Tidak ada data untuk dicetak.");
    expect(dialog).not.toHaveBeenCalled();
});

test.each([
    ["the list tab is closed", () => list.close()],
    ["the address names no channel", () => setHash("")],
    [
        "the channel answers something else",
        () => {
            list.close();
            list = offerPrint({ other: 1 }, list.name);
        },
    ],
])("%s: after 5 s a text, and no request (N6)", async (_name, before) => {
    before();
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    await open();
    await act(() => vi.advanceTimersByTimeAsync(5_000));
    expect(screen.getByRole("alert").textContent).toBe("Data cetak tidak tersedia. Buka lagi dari daftar.");
    expect(print).not.toHaveBeenCalled();
});

test("a refused print says why, and Coba Lagi asks again with the same request", async () => {
    print.mockRejectedValueOnce(failure({ status: 429, code: "rate_limited" }));
    await open();
    expect((await screen.findByRole("alert")).textContent).toContain("Terlalu banyak unduhan.");
    expect(dialog).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Coba Lagi" }));
    await waitFor(() => expect(dialog).toHaveBeenCalledOnce());
    expect(print.mock.calls).toEqual([[{ q: "bud" }], [{ q: "bud" }]]);
});
