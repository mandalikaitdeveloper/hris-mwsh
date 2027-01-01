// The tab "Posisi & Urutan" of the structure in the Group mode (L12).
import { group } from "@hris/web-core/active-context";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { failure, renderScreen } from "../../../../test/screen";
import { DIREKTUR, MANAGER } from "../fake-api";
import type { Position } from "../organization.server";
import * as functions from "../positions.functions";
import { moveRow, PositionsTab } from "./positions-tab";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
const server = vi.mocked(functions);

const STAFF = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb3";
const ROWS: [Position, Position, Position] = [
    { id: DIREKTUR, name: "Direktur", rank: 1, version: 1 },
    { id: MANAGER, name: "Manager", rank: 2, version: 3 },
    { id: STAFF, name: "Staff", rank: 3, version: 2 },
];
const ALL = ["organization_setup:read", "organization_setup:write", "organization_setup:delete"];

beforeEach(() => {
    vi.resetAllMocks();
    server.listPositionsFn.mockResolvedValue(ROWS);
});

async function open(keys = ALL) {
    const view = await renderScreen("/group/organization", () => <PositionsTab />, keys);
    await screen.findByText("Urutan 1 adalah posisi tertinggi. Seret baris, atau pakai Naik dan Turun.");
    return { ...view, user: userEvent.setup() };
}
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string | RegExp) => expect(screen.queryByRole("button", { name })).toBeNull();
const waits = async () => {
    for (const name of ["Simpan Urutan", "Batalkan"]) expect((await button(name)).disabled).toBe(true);
};
const shown = () =>
    within(screen.getByRole("table", { name: "Posisi" }))
        .getAllByRole("row")
        .slice(1)
        .map((row) =>
            within(row)
                .getAllByRole("cell")
                .slice(0, 2)
                .map(({ textContent }) => textContent)
                .join(" "),
        );

test("a drag moves a row to the place that it is dropped on (L12)", () => {
    const ids = (rows: Position[]) => rows.map(({ id }) => id);
    expect(ids(moveRow(ROWS, STAFF, DIREKTUR))).toEqual([STAFF, DIREKTUR, MANAGER]);
    expect(ids(moveRow(ROWS, DIREKTUR, STAFF))).toEqual([MANAGER, STAFF, DIREKTUR]);
    expect(moveRow(ROWS, STAFF, STAFF)).toBe(ROWS);
    expect(moveRow(ROWS, "gone", STAFF)).toBe(ROWS);
});

test("the ranked list shows its order; a reader has no action (AC3, FS12)", async () => {
    await open(["organization_setup:read"]);
    await screen.findByText("Direktur");
    expect(shown()).toEqual(["1 Direktur", "2 Manager", "3 Staff"]);
    for (const name of ["Tambah Posisi", /^Seret/, /^Naik/, /^Turun/, /^Aksi/, "Simpan Urutan", "Batalkan"])
        missing(name);
});

test("each row has a handle for the drag, and Naik and Turun stay beside it (WCAG 2.5.7)", async () => {
    await open();
    for (const { name } of ROWS) {
        await button(`Seret: ${name}`);
        await button(`Naik: ${name}`);
        await button(`Turun: ${name}`);
    }
});

test("Naik and Turun change the order here; Simpan Urutan waits for a change", async () => {
    server.orderPositionsFn.mockResolvedValue(ROWS);
    const { user, refresh } = await open();
    expect((await button("Naik: Direktur")).disabled).toBe(true);
    expect((await button("Turun: Staff")).disabled).toBe(true);
    await waits();
    await user.click(await button("Naik: Staff"));
    expect(shown()).toEqual(["1 Direktur", "2 Staff", "3 Manager"]);
    screen.getByText("Urutan berubah dan belum disimpan.");
    missing("Tambah Posisi");
    missing(/^Aksi/); // a change of a row would make the order old
    await user.click(await button("Simpan Urutan"));
    await screen.findByText("Urutan posisi disimpan");
    expect(server.orderPositionsFn).toHaveBeenCalledExactlyOnceWith({
        data: {
            context: group,
            body: {
                positions: [
                    { id: DIREKTUR, version: 1 },
                    { id: STAFF, version: 2 },
                    { id: MANAGER, version: 3 },
                ],
            },
        },
    });
    expect(refresh).toHaveBeenCalledWith(["organization"]);
    await button("Tambah Posisi");
});

test("a row at the end keeps the focus on the button that still works (DS-A07)", async () => {
    const { user } = await open();
    await user.click(await button("Naik: Manager"));
    expect(document.activeElement).toBe(await button("Turun: Manager"));
});

test("a move back to the saved order leaves nothing to save", async () => {
    const { user } = await open();
    await user.click(await button("Naik: Staff"));
    await user.click(await button("Turun: Staff"));
    await waits();
    await button("Tambah Posisi");
});

test("Batalkan and a navigation ask before the new order is lost (DS-O05)", async () => {
    const { user, router } = await open();
    await user.click(await button("Naik: Staff"));
    await act(async () => void router.navigate({ to: "/group" }));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Batal" }));
    expect(router.state.location.pathname).toBe("/group/organization");
    await user.click(await button("Batalkan"));
    await user.click(await button("Buang"));
    expect(shown()).toEqual(["1 Direktur", "2 Manager", "3 Staff"]);
});

test("an old order shows the banner, and Muat Ulang takes the new list (FD11, DS-M09)", async () => {
    server.orderPositionsFn.mockRejectedValue(failure({ code: "stale_version", message: "Sudah diubah." }));
    const { user, queryClient, refresh } = await open();
    refresh.mockImplementation((...keys) =>
        keys.forEach((queryKey) => void queryClient.invalidateQueries({ queryKey })),
    );
    await user.click(await button("Naik: Staff"));
    server.listPositionsFn.mockResolvedValue([ROWS[0], { ...ROWS[1], name: "Manajer", version: 4 }, ROWS[2]]);
    await user.click(await button("Simpan Urutan"));
    await waitFor(() => expect(document.body.textContent).toContain("Data ini sudah berubah."));
    expect(shown()).toEqual(["1 Direktur", "2 Staff", "3 Manager"]);
    await user.click(await button("Muat Ulang"));
    await user.click(await button("Buang"));
    expect(shown()).toEqual(["1 Direktur", "2 Manajer", "3 Staff"]);
});

test("a new Position names its reach, and a taken name shows at its field (DS-HR05, FF06)", async () => {
    const details = [{ path: "name", code: "taken", message: "x" }];
    server.addPositionFn.mockRejectedValueOnce(failure({ code: "name_taken", details }));
    server.addPositionFn.mockResolvedValue(ROWS[2]);
    const { user } = await open();
    await user.click(await button("Tambah Posisi"));
    const sheet = await screen.findByRole("dialog", { name: "Tambah Posisi" });
    within(sheet).getByText("Berlaku untuk semua Perusahaan.");
    await user.type(within(sheet).getByRole("textbox", { name: "Nama" }), "Staff");
    await user.click(await button("Tambah"));
    await screen.findByText("Nama ini sudah dipakai di tempat yang sama.");
    await user.type(within(sheet).getByRole("textbox", { name: "Nama" }), " 2");
    await user.click(await button("Tambah"));
    await screen.findByText("Posisi disimpan");
    expect(server.addPositionFn).toHaveBeenLastCalledWith({ data: { context: group, body: { name: "Staff 2" } } });
});

test("a new name goes with the version that the person saw (FD11)", async () => {
    server.renamePositionFn.mockResolvedValue(ROWS[1]);
    const { user } = await open();
    await user.click(await button("Aksi Manager"));
    await user.click(await screen.findByRole("menuitem", { name: "Ubah" }));
    const sheet = await screen.findByRole("dialog", { name: "Ubah Posisi" });
    await user.type(within(sheet).getByRole("textbox", { name: "Nama" }), " Senior");
    await user.click(await button("Simpan"));
    await screen.findByText("Posisi disimpan");
    expect(server.renamePositionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, id: MANAGER, body: { name: "Manager Senior", version: 3 } },
    });
});

test("AC15: a delete asks first, and a used Position says why (FF08)", async () => {
    server.removePositionFn.mockRejectedValue(failure({ code: "in_use", message: "umum" }));
    const { user } = await open();
    await user.click(await button("Aksi Manager"));
    await user.click(await screen.findByRole("menuitem", { name: "Hapus" }));
    await screen.findByRole("alertdialog", { name: "Hapus posisi Manager?" });
    expect(server.removePositionFn).not.toHaveBeenCalled();
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe("Posisi ini masih dipakai jabatan.");
});

test("the first use says where to begin (DS-W05)", async () => {
    server.listPositionsFn.mockResolvedValue([]);
    await open();
    await screen.findByText("Belum ada Posisi");
    screen.getByText("Tambahkan tingkat jabatan, mulai dari yang tertinggi.");
    await waitFor(() => expect(screen.queryByRole("table")).toBeNull());
});
