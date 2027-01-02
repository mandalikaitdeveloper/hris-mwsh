import { group } from "@hris/web-core/active-context";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as functions from "../company.functions";
import type { GroupSetup } from "../company.server";
import { GroupStart } from "./group-start";

vi.mock("../company.functions");
const server = vi.mocked(functions);

const A = { id: COMPANY, name: "PT Contoh Satu" };
const B = { id: OTHER_COMPANY, name: "PT Contoh Dua" };
const EMPTY: GroupSetup = {
    group_name: null,
    active_companies: 0,
    without_structure: [],
    without_people: [],
    without_locations: [],
};
const DONE: GroupSetup = { ...EMPTY, group_name: "Grup Contoh", active_companies: 2 };
const ALL = [
    "company_setup:read",
    "company_setup:write",
    "organization_setup:read",
    "account_setup:read",
    "location_setup:read",
];

beforeEach(() => {
    vi.resetAllMocks();
    server.getGroupProfileFn.mockResolvedValue({ name: "Grup Contoh", version: 4 });
});

async function open(setup: GroupSetup, keys = ALL) {
    server.getGroupSetupFn.mockResolvedValue(setup);
    const view = await renderScreen("/group", () => <GroupStart />, keys);
    await screen.findAllByRole("listitem");
    return { ...view, user: userEvent.setup() };
}
/** "Step: state" of each row, in order. */
const states = () =>
    screen.getAllByRole("listitem").map((item) => {
        const name = within(item).getByRole("heading", { level: 2 }).textContent;
        return `${name}: ${within(item).getByTestId("state").textContent}`;
    });
/** The one action with the look of the primary button. */
const primary = () =>
    [...screen.queryAllByRole("button"), ...screen.queryAllByRole("link")]
        .filter((action) => action.className.includes("bg-primary "))
        .map((action) => action.getAttribute("aria-label"));

test("AC1: with an empty database every step is open, also the structure and the people (0 active Companies)", async () => {
    await open(EMPTY);
    screen.getByRole("heading", { level: 1, name: "Beranda Grup" });
    screen.getByText("Siapkan Grup dan setiap Perusahaan di sini.");
    screen.getByText("Grup"); // DS-HR05
    expect(states()).toEqual([
        "Nama Grup: Belum diisi",
        "Perusahaan: Belum diisi",
        "Struktur Organisasi: Belum diisi",
        "Pengguna: Belum diisi",
        "Lokasi: Belum diisi",
    ]);
    expect(primary()).toEqual(["Ubah Nama Grup"]);
});

test("AC1: a step names the one Company that is left, or counts several", async () => {
    await open({ ...DONE, without_structure: [B], without_people: [B, A] });
    expect(states()).toEqual([
        "Nama Grup: Selesai",
        "Perusahaan: 2 aktif",
        "Struktur Organisasi: PT Contoh Dua belum diisi",
        "Pengguna: 2 Perusahaan belum diisi",
        "Lokasi: Selesai",
    ]);
    // The first open step has the one primary button (DS-B01), and it opens the Company that is left.
    expect(primary()).toEqual(["Buka Struktur Organisasi"]);
    expect(screen.getByRole("link", { name: "Buka Struktur Organisasi" }).getAttribute("href")).toBe(
        `/group/organization?company=${OTHER_COMPANY}`,
    );
    expect(screen.getByRole("link", { name: "Buka Perusahaan" }).getAttribute("href")).toBe("/group/companies");
    expect(screen.getByRole("link", { name: "Buka Pengguna" }).getAttribute("href")).toBe("/group/accounts");
});

test("AC1: after the setup no step is open, and no button is the primary one", async () => {
    await open(DONE);
    expect(states()).toEqual([
        "Nama Grup: Selesai",
        "Perusahaan: 2 aktif",
        "Struktur Organisasi: Selesai",
        "Pengguna: Selesai",
        "Lokasi: Selesai",
    ]);
    expect(primary()).toEqual([]);
    expect(screen.getByRole("link", { name: "Buka Struktur Organisasi" }).getAttribute("href")).toBe(
        "/group/organization",
    );
});

test("an action hides without its right; the state stays (FS12)", async () => {
    await open(DONE, ["company_setup:read"]);
    screen.getByRole("link", { name: "Buka Perusahaan" });
    for (const name of ["Buka Struktur Organisasi", "Buka Pengguna"])
        expect(screen.queryByRole("link", { name })).toBeNull();
    expect(screen.queryByRole("button", { name: "Ubah Nama Grup" })).toBeNull();
    expect(states()).toHaveLength(5);
});

test("the step of the structure needs the right for the structure, not the one for the Group roles (L14)", async () => {
    await open(DONE, ["company_setup:read", "group_role:read"]);
    screen.getByRole("link", { name: "Buka Perusahaan" });
    expect(screen.queryByRole("link", { name: "Buka Struktur Organisasi" })).toBeNull();
});

test("AC16: the fifth step names the Company that has no active Location", async () => {
    await open({ ...DONE, without_locations: [B] });
    expect(states().at(-1)).toBe("Lokasi: PT Contoh Dua belum diisi");
});

test("AC16: the button of the fifth step opens the list of the Company that is left", async () => {
    await open({ ...DONE, without_locations: [B] });
    expect(screen.getByRole("link", { name: "Buka Lokasi" }).getAttribute("href")).toBe(
        `/group/locations?company=${OTHER_COMPANY}`,
    );
});

test("AC16: the button of the Locations hides without their right (FS12)", async () => {
    await open({ ...DONE, without_locations: [B] }, ["company_setup:read"]);
    expect(screen.queryByRole("link", { name: "Buka Lokasi" })).toBeNull();
});

test("a failed read says so and can be repeated; the way to the employee app stays (FU04, DS-M10)", async () => {
    server.getGroupSetupFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Belum dapat." }));
    await renderScreen("/group", () => <GroupStart />, ALL);
    expect((await screen.findByRole("alert")).textContent).toContain("Belum dapat.");
    screen.getByRole("link", { name: "Buka Aplikasi Karyawan" });
    server.getGroupSetupFn.mockResolvedValue(DONE);
    await userEvent.click(screen.getByRole("button", { name: "Coba Lagi" }));
    await waitFor(() => expect(states()).toHaveLength(5));
});

async function openName(setup = DONE) {
    const view = await open(setup);
    await view.user.click(screen.getByRole("button", { name: "Ubah Nama Grup" }));
    await screen.findByRole("dialog", { name: "Nama Grup" });
    return view;
}
const field = () => screen.findByRole<HTMLInputElement>("textbox", { name: "Nama" });
const save = () => screen.findByRole<HTMLButtonElement>("button", { name: "Simpan" });

test("the first name of the Group sends version 0, and the switcher reads it again (AC1, FD05)", async () => {
    server.getGroupProfileFn.mockResolvedValue({ name: null, version: 0 });
    server.changeGroupProfileFn.mockResolvedValue({ name: "Grup Baru", version: 1 });
    const { user, refresh } = await openName(EMPTY);
    screen.getByText("Berlaku untuk semua Perusahaan."); // DS-HR05
    await user.type(await field(), "Grup Baru");
    await user.click(await save());
    await screen.findByText("Nama Grup disimpan");
    expect(server.changeGroupProfileFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, body: { name: "Grup Baru", version: 0 } },
    });
    expect(refresh).toHaveBeenCalledWith(["company", group], ["current-session"]);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
});

test("a name that changed elsewhere shows the banner and keeps the draft (FD11, DS-M09)", async () => {
    server.changeGroupProfileFn.mockRejectedValue(failure({ code: "stale_version", message: "Sudah diubah." }));
    const { user, queryClient, refresh } = await openName();
    refresh.mockImplementation((...keys) =>
        keys.forEach((queryKey) => void queryClient.invalidateQueries({ queryKey })),
    );
    expect((await field()).value).toBe("Grup Contoh");
    expect((await save()).disabled).toBe(true);
    await user.type(await field(), " A");
    server.getGroupProfileFn.mockResolvedValue({ name: "Grup Lain", version: 5 });
    await user.click(await save());
    await screen.findByText(/Data ini sudah berubah/);
    expect((await field()).value).toBe("Grup Contoh A");
    await user.click(screen.getByRole("button", { name: "Muat Ulang" }));
    await user.click(await screen.findByRole("button", { name: "Buang" }));
    expect((await field()).value).toBe("Grup Lain");
});

test("a lost answer is uncertain, and a started form asks before it closes (DS-M07, DS-O05)", async () => {
    server.changeGroupProfileFn.mockRejectedValue(failure({ status: 0, code: "no_connection" }));
    const { user } = await openName();
    await user.type(await field(), " A");
    await user.click(await save());
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa nama Grup dahulu.",
    );
    await user.keyboard("{Escape}");
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
});

test("a name that does not load says so inside the sheet", async () => {
    server.getGroupProfileFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Belum dapat." }));
    await openName();
    expect((await screen.findByRole("alert")).textContent).toContain("Belum dapat.");
    expect(screen.queryByRole("textbox")).toBeNull();
});
