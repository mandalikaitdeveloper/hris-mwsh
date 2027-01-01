// The structure of one Company: the chart, its panels, and the forms in them.
import { group } from "@hris/web-core/active-context";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { DIREKSI, DIVISIONS, HR, JABATAN, MANAGER, STRUCTURE } from "../fake-api";
import * as functions from "../organization.functions";
import { panelSearch } from "../organization.schema";
import { OWN_RIGHTS, viewport } from "./structure-fixtures";
import { StructurePage } from "./structure-page";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
const server = vi.mocked(functions);

const own = { kind: "company", companyId: COMPANY } as const;
const COMPANY_ALL = ["organization:read", "organization:write", "organization:delete", "organization:grant"];
const ADDRESS = `/c/${COMPANY}/organization`;
const STAFF_ROLE = "cccccccc-cccc-4ccc-8ccc-ccccccccccc1";
const EMPTY = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa3";
const WITH_EMPTY = {
    ...STRUCTURE,
    divisions: [...STRUCTURE.divisions, { id: EMPTY, parent_id: null, name: "Gudang", version: 1 }],
};

beforeEach(() => {
    vi.resetAllMocks();
    server.getStructureFn.mockResolvedValue(STRUCTURE);
    server.getRoleFn.mockResolvedValue(OWN_RIGHTS);
    viewport(1280);
});

function Page() {
    const search = panelSearch.parse(useSearch({ strict: false }));
    const navigate = useNavigate();
    return (
        <StructurePage
            place={{ mode: "company", companyId: COMPANY }}
            companyName="PT Contoh Satu"
            search={search}
            onSearch={(next, replace) => void navigate({ to: ".", search: next, replace })}
        />
    );
}

async function open(keys = COMPANY_ALL, query = "") {
    const view = await renderScreen(`${ADDRESS}${query}`, () => <Page />, keys);
    return { ...view, user: userEvent.setup() };
}
type User = ReturnType<typeof userEvent.setup>;
const button = (name: string | RegExp) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string | RegExp) => expect(screen.queryByRole("button", { name })).toBeNull();
const field = () => screen.findByRole<HTMLInputElement>("textbox", { name: "Nama" });
const chart = () => screen.findByRole("region", { name: /^Bagan struktur organisasi/ });
const closed = () => waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
async function pick(user: User, label: RegExp, option: RegExp) {
    await user.click(screen.getByRole("combobox", { name: label }));
    await user.click(await screen.findByRole("option", { name: option }));
}
/** The address invalidates like the app does, so a delete takes the row away. */
function readAgain(view: Awaited<ReturnType<typeof open>>) {
    view.refresh.mockImplementation((...keys) =>
        keys.forEach((queryKey) => void view.queryClient.invalidateQueries({ queryKey })),
    );
}

test("each box has its name, its own Jabatan, their people, and each Jabatan with its number (L6)", async () => {
    await open();
    screen.getByRole("heading", { level: 1, name: "Struktur Organisasi" });
    screen.getByText("Atur divisi, posisi, jabatan, dan hak akses. Klik kotak untuk membuka detailnya.");
    const region = await chart();
    within(region).getByRole("button", { name: "Direksi, 1 jabatan · 1 orang" });
    within(region).getByRole("button", { name: "HR, 1 jabatan · 3 orang" });
    within(region).getByRole("button", { name: "Direksi · Direktur, 1 orang" });
    within(region).getByRole("button", { name: "HR · Manager, 3 orang" });
    expect(server.getStructureFn).toHaveBeenCalledOnce();
});

test("Tab goes from a Division to its fold button, its Jabatan, and then its children (L7)", async () => {
    const { user } = await open();
    (await button(/^Direksi,/)).focus();
    const order = ["Tutup Direksi", "Direksi · Direktur, 1 orang", "HR, 1 jabatan · 3 orang"];
    for (const name of [...order, "HR · Manager, 3 orang"]) {
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("button", { name }));
    }
});

test("a folded box says how many Divisions it hides; Lipat Semua and Buka Semua fold each one (L6, L7)", async () => {
    const { user } = await open();
    const toggle = await button("Tutup Direksi");
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    await user.click(toggle);
    expect((await button("Buka Direksi")).getAttribute("aria-expanded")).toBe("false");
    screen.getByText("1 sub-divisi dilipat");
    missing(/^HR,/);
    await user.click(await button("Buka Direksi"));
    await button(/^HR,/);
    await user.click(await button("Lipat Semua"));
    missing(/^HR,/);
    await user.click(await button("Buka Semua"));
    await button(/^HR,/);
});

test("a search marks the hits and shows their parents, also below a folded box, without a request (L6)", async () => {
    const { user } = await open();
    await user.click(await button("Lipat Semua"));
    const search = screen.getByRole("textbox", { name: "Cari divisi atau jabatan" });
    await user.type(search, "manag");
    await button("HR · Manager, 3 orang, Hasil pencarian");
    await button(/^Direksi,/);
    missing(/Direktur/);
    await user.clear(search);
    await user.type(search, "gudang");
    screen.getByText("Divisi atau jabatan tidak ditemukan");
    screen.getByText("Ubah pencarian.");
    expect(server.getStructureFn).toHaveBeenCalledOnce();
});

test("the zoom has buttons, so no action needs a drag (L7)", async () => {
    const { user } = await open();
    await chart();
    screen.getByText("100%");
    await user.click(await button("Perbesar Bagan"));
    screen.getByText("110%");
    await user.click(await button("Perkecil Bagan"));
    await user.click(await button("Perkecil Bagan"));
    screen.getByText("90%");
    await user.click(await button("Reset"));
    screen.getByText("100%");
    await user.click(await button("Pas Layar"));
    screen.getByText("100%"); // a chart without a size stays as it is
});

test("the named region takes the focus, the arrow keys scroll it, and a drag of the background too (L7)", async () => {
    const { user } = await open();
    const region = await chart();
    expect(region.tabIndex).toBe(0);
    region.focus();
    await user.keyboard("{ArrowRight}{ArrowRight}{ArrowDown}");
    expect([region.scrollLeft, region.scrollTop]).toEqual([80, 40]);
    await user.keyboard("{ArrowLeft}{ArrowUp}");
    expect([region.scrollLeft, region.scrollTop]).toEqual([40, 0]);
    fireEvent.pointerDown(region, { button: 0, clientX: 100, clientY: 100 });
    fireEvent.pointerMove(region, { clientX: 70, clientY: 80 });
    fireEvent.pointerUp(region);
    fireEvent.pointerMove(region, { clientX: 0, clientY: 0 });
    expect([region.scrollLeft, region.scrollTop]).toEqual([70, 20]);
});

test("a panel is URL state: a box opens it, Back closes it, and the focus returns to the box (L5, L7)", async () => {
    const { user, router } = await open();
    await user.click(await button(/^HR,/));
    const panel = await screen.findByRole("dialog", { name: "HR" });
    expect(router.state.location.search).toEqual({ division: HR });
    expect(panel.contains(document.activeElement)).toBe(true);
    await act(async () => router.history.back());
    await closed();
    await user.click(await button("HR · Manager, 3 orang"));
    await screen.findByRole("dialog", { name: "HR · Manager" });
    expect(router.state.location.search).toEqual({ role: JABATAN });
    await user.keyboard("{Escape}");
    await closed();
    expect(router.state.location.search).toEqual({});
    await waitFor(() =>
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "HR · Manager, 3 orang" })),
    );
});

test("a shared or reloaded address opens its panel; an unknown id opens none (L5)", async () => {
    const view = await open(COMPANY_ALL, `?role=${JABATAN}`);
    await screen.findByRole("dialog", { name: "HR · Manager" });
    view.unmount();
    await open(COMPANY_ALL, `?division=${EMPTY}`);
    await chart();
    expect(screen.queryByRole("dialog")).toBeNull();
});

test("L9: the panel of a Jabatan shows its Position, order, people, rights, and holders", async () => {
    await open(["account:read", ...COMPANY_ALL], `?role=${JABATAN}`);
    const panel = await screen.findByRole("dialog", { name: "HR · Manager" });
    within(panel).getByText("PT Contoh Satu / Direksi / HR");
    const fact = (label: string) => within(panel).getByText(label, { selector: "dt" }).nextElementSibling?.textContent;
    expect([fact("Posisi"), fact("Urutan"), fact("Orang")]).toEqual(["Manager", "2", "3"]);
    expect((await within(panel).findByRole("list", { name: "Hak Akses" })).textContent).toBe(
        "Struktur OrganisasiLihat",
    );
    within(panel).getByRole("link", { name: "Budi Santoso" });
    within(panel).getByText("dan 2 orang lainnya");
    within(panel).getByRole("button", { name: "Atur Hak Akses" });
});

test("L9: Atur Hak Akses opens the dialog above the panel, and closing it returns to the button (DS-A07)", async () => {
    const { user, router } = await open(COMPANY_ALL, `?role=${JABATAN}`);
    await user.click(await button("Atur Hak Akses"));
    await screen.findByRole("dialog", { name: "Hak Akses · HR · Manager" });
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog", { name: /^Hak Akses/ })).toBeNull());
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "Atur Hak Akses" })));
    expect(router.state.location.search).toEqual({ role: JABATAN });
});

test("L9, L11: Salin dari Jabatan Lain opens the dialog with the other Jabatan to choose", async () => {
    const { user } = await open(COMPANY_ALL, `?role=${JABATAN}`);
    await user.click(await button("Salin dari Jabatan Lain"));
    await screen.findByRole("combobox", { name: "Cari jabatan" });
    expect(screen.getAllByRole("option").map(({ textContent }) => textContent)).toEqual(["Direksi · Direktur"]);
});

test("a navigation that closes the panel asks first when the dialog has a draft (DS-O05)", async () => {
    const { user, router } = await open();
    await user.click(await button("HR · Manager, 3 orang"));
    await user.click(await button("Atur Hak Akses"));
    const dialog = await screen.findByRole("dialog", { name: "Hak Akses · HR · Manager" });
    const module = within(dialog).getByRole("region", { name: "Struktur Organisasi" });
    await user.click(within(module).getByRole("radio", { name: "Kelola" }));
    // The memory history of a test blocks no Back; a browser blocks both the same way.
    await act(async () => void router.navigate({ to: ".", search: {} }));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Buang"));
    await closed();
    expect(router.state.location.search).toEqual({});
});

test("the panel of a Division without a Jabatan says so (DS-G06)", async () => {
    server.getStructureFn.mockResolvedValue(WITH_EMPTY);
    await open(COMPANY_ALL, `?division=${EMPTY}`);
    const panel = await screen.findByRole("dialog", { name: "Gudang" });
    within(panel).getByText("Belum ada jabatan");
    expect(within(panel).queryByRole("list", { name: "Jabatan" })).toBeNull();
});

test("the own Jabatan is text only, without the way to change its rights (BR8)", async () => {
    server.getRoleFn.mockResolvedValue({ ...OWN_RIGHTS, is_own: true, keys: [] });
    await open(COMPANY_ALL, `?role=${JABATAN}`);
    await screen.findByText("Anda tidak dapat mengubah hak akses Anda sendiri.");
    screen.getByText("Belum ada hak akses");
    missing("Atur Hak Akses");
    missing("Salin dari Jabatan Lain");
    await button("Lihat Hak Akses");
});

test("AC15: a Jabatan with people cannot be deleted, and the panel says why", async () => {
    await open(COMPANY_ALL, `?role=${JABATAN}`);
    const remove = await button("Hapus Jabatan");
    expect(remove.disabled).toBe(true);
    expect(document.getElementById(remove.getAttribute("aria-describedby") ?? "")?.textContent).toBe(
        "Pindahkan 3 orang ke jabatan lain sebelum menghapus.",
    );
});

test("a delete of a Jabatan asks, closes the panel, and gives the focus to the title (FF08, DS-A07)", async () => {
    server.getStructureFn.mockResolvedValue({
        ...STRUCTURE,
        roles: STRUCTURE.roles.map((role) => ({ ...role, people_count: 0 })),
    });
    server.removeRoleFn.mockResolvedValue(undefined);
    const view = await open();
    const { user, router } = view;
    await user.click(await button("HR · Manager, 0 orang"));
    await user.click(await button("Hapus Jabatan"));
    const dialog = await screen.findByRole("alertdialog", { name: "Hapus jabatan HR · Manager?" });
    within(dialog).getByText("Hak akses jabatan ini ikut terhapus. Tindakan ini tidak dapat dibatalkan.");
    server.getStructureFn.mockResolvedValue({ ...STRUCTURE, roles: STRUCTURE.roles.slice(0, 1) });
    readAgain(view);
    await user.click(await button("Hapus"));
    await screen.findByText("Jabatan dihapus");
    expect(server.removeRoleFn).toHaveBeenCalledExactlyOnceWith({ data: { context: own, id: JABATAN } });
    expect(router.state.location.search).toEqual({});
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("heading", { level: 1 })));
});

test("AC15: a Jabatan that somebody received meanwhile says so in the dialog", async () => {
    server.getStructureFn.mockResolvedValue({
        ...STRUCTURE,
        roles: STRUCTURE.roles.map((role) => ({ ...role, people_count: 0 })),
    });
    server.removeRoleFn.mockRejectedValue(failure({ code: "in_use", message: "Data ini masih dipakai." }));
    const { user } = await open(COMPANY_ALL, `?role=${STAFF_ROLE}`);
    await user.click(await button("Hapus Jabatan"));
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe("Data ini masih dipakai.");
});

test("Tambah Divisi needs a name, then saves at the top and tells both modes (DS-O04, FD10)", async () => {
    server.addDivisionFn.mockResolvedValue(DIVISIONS[0]);
    const { user, refresh } = await open();
    await user.click(await button("Tambah Divisi"));
    await screen.findByText("Lengkapi: Nama.");
    expect((await button("Tambah")).disabled).toBe(true);
    await user.type(await field(), " Keuangan ");
    await user.click(await button("Tambah"));
    await screen.findByText("Divisi disimpan");
    expect(server.addDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, body: { name: "Keuangan", parent_id: null } },
    });
    expect(refresh).toHaveBeenCalledWith(
        ["organization", group, "structure", COMPANY],
        ["organization", own, "structure", COMPANY],
    );
    await closed();
});

test("AC2: a taken name shows at its field, keeps the input, and a change opens the button (FF06)", async () => {
    const details = [{ path: "name", code: "taken", message: "x" }];
    server.addDivisionFn.mockRejectedValue(failure({ code: "name_taken", details }));
    const { user } = await open();
    await user.click(await button("Tambah Divisi"));
    await user.type(await field(), "keuangan");
    await user.click(await button("Tambah"));
    await screen.findByText("Nama ini sudah dipakai di tempat yang sama.");
    expect((await field()).value).toBe("keuangan");
    await user.type(await field(), "2");
    expect((await button("Tambah")).disabled).toBe(false);
});

test("L8, AC1: the panel changes name and parent; a move below itself is refused at the parent", async () => {
    const details = [{ path: "parent_id", code: "invalid", message: "x" }];
    server.changeDivisionFn.mockRejectedValue(failure({ code: "division_cycle", details }));
    const { user } = await open(COMPANY_ALL, `?division=${DIREKSI}`);
    await screen.findByRole("dialog", { name: "Direksi" });
    screen.getByText("Profil Divisi");
    await pick(user, /^Divisi Induk/, /^HR/);
    await user.click(await button("Simpan Perubahan"));
    await screen.findByText("Divisi tidak dapat dipindahkan ke bawah dirinya sendiri.");
    expect(server.changeDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, id: DIREKSI, body: { name: "Direksi", parent_id: HR, version: 1 } },
    });
});

test("an option of Divisi Induk says below which Division it stands, so it is not read as one name", async () => {
    const { user } = await open(COMPANY_ALL, `?division=${DIREKSI}`);
    await screen.findByRole("dialog", { name: "Direksi" });
    await user.click(screen.getByRole("combobox", { name: /^Divisi Induk/ }));
    expect(screen.getAllByRole("option").map(({ textContent }) => textContent)).toEqual([
        "Tanpa divisi induk",
        "HRdi bawah Direksi",
    ]);
});

test("a Division cannot choose itself as its parent, can go to the top, and the panel closes", async () => {
    server.changeDivisionFn.mockResolvedValue(DIVISIONS[1]);
    const { user, router } = await open(COMPANY_ALL, `?division=${HR}`);
    await user.click(await screen.findByRole("combobox", { name: "Divisi Induk: Direksi" }));
    expect(screen.getAllByRole("option").map(({ textContent }) => textContent)).toEqual([
        "Tanpa divisi induk",
        "Direksi",
    ]);
    await user.click(screen.getByRole("option", { name: "Tanpa divisi induk" }));
    await user.click(await button("Simpan Perubahan"));
    await screen.findByText("Divisi disimpan");
    expect(server.changeDivisionFn.mock.calls[0]?.[0].data.body).toEqual({ name: "HR", parent_id: null, version: 2 });
    // The saved draft must not ask before the panel closes.
    await closed();
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(router.state.location.search).toEqual({});
});

test("a Division that changed elsewhere shows the banner and keeps the draft (FD11, DS-M09)", async () => {
    const view = await open();
    await chart();
    const { user } = view;
    server.getStructureFn.mockResolvedValue({
        ...STRUCTURE,
        divisions: STRUCTURE.divisions.map((one) => (one.id === HR ? { ...one, name: "SDM", version: 9 } : one)),
    });
    await user.click(await button(/^HR,/));
    await user.type(await field(), " 2");
    await waitFor(() => expect(document.body.textContent).toContain("Data ini sudah berubah."));
    expect((await field()).value).toBe("HR 2");
    await user.click(await button("Muat Ulang"));
    await user.click(await button("Buang"));
    expect((await field()).value).toBe("SDM");
    server.changeDivisionFn.mockResolvedValue(DIVISIONS[1]);
    await user.type(await field(), " 3");
    await user.click(await button("Simpan Perubahan"));
    await waitFor(() => expect(server.changeDivisionFn.mock.calls[0]?.[0].data.body.version).toBe(9));
    expect(server.getStructureFn.mock.calls.some(([options]) => options.data.background === true)).toBe(true); // S31
});

test("a changed panel asks before it closes; an unchanged sheet does not (DS-O05)", async () => {
    const { user, router } = await open();
    await user.click(await button("Tambah Divisi"));
    await field();
    await user.keyboard("{Escape}");
    await closed();
    await user.click(await button(/^HR,/));
    await user.type(await field(), " 2");
    await user.click(await button("Batal"));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Buang"));
    await closed();
    expect(router.state.location.search).toEqual({});
    expect(server.changeDivisionFn).not.toHaveBeenCalled();
});

test("L8: the panel lists the Jabatan and says why a Division cannot be deleted (AC15)", async () => {
    const { user, router } = await open(COMPANY_ALL, `?division=${HR}`);
    const panel = await screen.findByRole("dialog", { name: "HR" });
    const remove = within(panel).getByRole<HTMLButtonElement>("button", { name: "Hapus Divisi" });
    expect(remove.disabled).toBe(true);
    within(panel).getByText("Hapus butuh divisi tanpa sub-divisi dan tanpa jabatan.");
    await user.click(within(panel).getByRole("button", { name: "HR · Manager, 3 orang" }));
    await screen.findByRole("dialog", { name: "HR · Manager" });
    expect(router.state.location.search).toEqual({ role: JABATAN });
});

test("a delete of an empty Division asks first, and Batal changes nothing (FF08, DS-W04)", async () => {
    server.getStructureFn.mockResolvedValue(WITH_EMPTY);
    server.removeDivisionFn.mockResolvedValue(undefined);
    const { user } = await open(COMPANY_ALL, `?division=${EMPTY}`);
    await user.click(await button("Hapus Divisi"));
    const dialog = await screen.findByRole("alertdialog", { name: "Hapus divisi Gudang?" });
    within(dialog).getByText("Tindakan ini tidak dapat dibatalkan.");
    await user.click(await button("Batal"));
    expect(server.removeDivisionFn).not.toHaveBeenCalled();
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "Hapus Divisi" })));
    await user.click(await button("Hapus Divisi"));
    await user.click(await button("Hapus"));
    await screen.findByText("Divisi dihapus");
    expect(server.removeDivisionFn).toHaveBeenCalledExactlyOnceWith({ data: { context: own, id: EMPTY } });
});

test("AC15: a Division in use says why, inside the dialog (FF06)", async () => {
    server.getStructureFn.mockResolvedValue(WITH_EMPTY);
    server.removeDivisionFn.mockRejectedValue(failure({ code: "in_use", message: "umum" }));
    const { user } = await open(COMPANY_ALL, `?division=${EMPTY}`);
    await user.click(await button("Hapus Divisi"));
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe("Divisi ini masih memiliki sub-divisi atau jabatan.");
});

test("AC4: Tambah Jabatan of a panel fills the Division; an existing pair shows at the Position (FF06)", async () => {
    const details = [{ path: "position_id", code: "taken", message: "x" }];
    server.addRoleFn.mockRejectedValue(failure({ code: "role_exists", details }));
    const { user } = await open(COMPANY_ALL, `?division=${HR}`);
    await user.click(await button("Tambah Jabatan"));
    await screen.findByRole("combobox", { name: "Divisi: HR" });
    screen.getByText("Lengkapi: Posisi.");
    await pick(user, /^Posisi/, /^Manager/);
    await user.click(await button("Tambah"));
    await screen.findByText("Jabatan ini sudah ada di divisi tersebut.");
    expect(server.addRoleFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, body: { division_id: HR, position_id: MANAGER } },
    });
});

test("Tambah Sub-divisi fills the parent, names it, and opens the panel of the new Division", async () => {
    const added = { id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa4", parent_id: HR, name: "Payroll", version: 1 };
    server.addDivisionFn.mockResolvedValue(added);
    const view = await open(COMPANY_ALL, `?division=${HR}`);
    const { user, router } = view;
    await user.click(await button("Tambah Sub-divisi"));
    const sheet = await screen.findByRole("dialog", { name: "Tambah Sub-divisi" });
    within(sheet).getByText("Di bawah HR.");
    await user.type(within(sheet).getByRole("textbox", { name: "Nama" }), "Payroll");
    server.getStructureFn.mockResolvedValue({ ...STRUCTURE, divisions: [...STRUCTURE.divisions, added] });
    readAgain(view);
    await user.click(within(sheet).getByRole("button", { name: "Tambah" }));
    await screen.findByText("Divisi disimpan");
    expect(server.addDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, body: { name: "Payroll", parent_id: HR } },
    });
    await screen.findByRole("dialog", { name: "Payroll" });
    expect(router.state.location.search).toEqual({ division: added.id });
    expect(screen.queryByRole("alertdialog")).toBeNull();
});

test("Batal of Tambah Sub-divisi stays on the panel of the parent", async () => {
    const { user, router } = await open(COMPANY_ALL, `?division=${HR}`);
    await user.click(await button("Tambah Sub-divisi"));
    await user.click(await button("Batal"));
    await screen.findByRole("dialog", { name: "HR" });
    expect(router.state.location.search).toEqual({ division: HR });
});

test("without a Position, Tambah Jabatan says where one comes from", async () => {
    server.getStructureFn.mockResolvedValue({ ...STRUCTURE, positions: [] });
    const { user } = await open(COMPANY_ALL, `?division=${HR}`);
    await user.click(await button("Tambah Jabatan"));
    await screen.findByText(/tab Posisi & Urutan\.$/);
});

test("the limit of the tree shows its own text", async () => {
    server.addDivisionFn.mockRejectedValue(failure({ code: "limit_reached", message: "umum" }));
    const { user } = await open();
    await user.click(await button("Tambah Divisi"));
    await user.type(await field(), "A");
    await user.click(await button("Tambah"));
    expect((await screen.findByRole("alert")).textContent).toContain("Struktur divisi sudah mencapai batas tingkat");
});

test("a lost answer is uncertain, never a failure, and the chart reads again (DS-M07)", async () => {
    server.addDivisionFn.mockRejectedValue(failure({ status: 0, code: "no_connection", message: "Koneksi terputus." }));
    const { user, refresh } = await open();
    await user.click(await button("Tambah Divisi"));
    await user.type(await field(), "A");
    await user.click(await button("Tambah"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa struktur organisasi dahulu.",
    );
    expect(refresh).toHaveBeenCalled();
});

test("AC6: each action shows only with its own right (FS12)", async () => {
    const view = await open(["organization:read"], `?division=${HR}`);
    const panel = await screen.findByRole("dialog", { name: "HR" });
    for (const action of ["Tambah Jabatan", "Tambah Sub-divisi", "Simpan Perubahan", "Hapus Divisi"])
        expect(within(panel).queryByRole("button", { name: action })).toBeNull();
    expect(within(panel).queryByRole("textbox")).toBeNull();
    view.unmount();
    const role = await open(["organization:read"], `?role=${JABATAN}`);
    await screen.findByRole("dialog", { name: "HR · Manager" });
    missing("Hapus Jabatan");
    missing("Atur Hak Akses");
    missing("Salin dari Jabatan Lain");
    await role.user.click(await button("Lihat Hak Akses"));
    const dialog = await screen.findByRole("dialog", { name: "Hak Akses · HR · Manager" });
    expect(within(dialog).queryByRole("radio")).toBeNull();
    expect(within(dialog).queryByRole("button", { name: "Simpan Hak Akses" })).toBeNull();
    role.unmount();
    await open(["organization:read"]);
    await chart();
    missing("Tambah Divisi");
});

test("below 768 px the indented list replaces the chart, and its names open the panels (L7)", async () => {
    viewport(320);
    const { user, router } = await open();
    const list = await screen.findByRole("list", { name: "Struktur Organisasi" });
    expect(screen.queryByRole("region", { name: /^Bagan/ })).toBeNull();
    missing("Perbesar Bagan");
    await user.click(within(list).getByRole("button", { name: "HR · Manager, 3 orang" }));
    await screen.findByRole("dialog", { name: "HR · Manager" });
    expect(router.state.location.search).toEqual({ role: JABATAN });
});

test("the empty structure offers the first Division (DS-G06)", async () => {
    server.getStructureFn.mockResolvedValue({ divisions: [], roles: [], positions: [] });
    await open();
    await screen.findByText("Belum ada Divisi");
    screen.getByText("Tambahkan Divisi pertama.");
    await button("Tambah Divisi");
});

test("a failed read says so and offers a new try (DS-M08)", async () => {
    server.getStructureFn.mockRejectedValueOnce(
        failure({ status: 500, code: "internal", message: "Terjadi kendala." }),
    );
    const { user } = await open();
    await screen.findByText("Terjadi kendala.");
    await user.click(await button("Coba Lagi"));
    await button(/^Direksi,/);
});
