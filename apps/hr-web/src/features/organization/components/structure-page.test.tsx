import { group } from "@hris/web-core/active-context";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { DIREKSI, DIVISIONS, HR, JABATAN, MANAGER, STRUCTURE } from "../fake-api";
import * as functions from "../organization.functions";
import type { CompanySearch } from "../organization.schema";
import { GroupStructurePage } from "./group-structure-page";
import { StructurePage } from "./structure-page";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
const server = vi.mocked(functions);

const own = { kind: "company", companyId: COMPANY } as const;
const COMPANY_ALL = ["organization:read", "organization:write", "organization:delete"];
const GROUP_ALL = ["organization_setup:read", "organization_setup:write", "organization_setup:delete"];
const PT_A = { id: COMPANY, label: "PT A", hint: "PTA" };
const PT_B = { id: OTHER_COMPANY, label: "PT B", hint: "PTB" };

beforeEach(() => {
    vi.resetAllMocks();
    server.getStructureFn.mockResolvedValue(STRUCTURE);
    server.getGroupStructureFn.mockResolvedValue(STRUCTURE);
    server.companyOptionsFn.mockImplementation(async ({ data: { ids } }) =>
        [PT_A, PT_B].filter(({ id }) => !ids || ids.includes(id)),
    );
});

async function open(keys = COMPANY_ALL) {
    const place = { mode: "company", companyId: COMPANY } as const;
    const view = await renderScreen(
        `/c/${COMPANY}/organization`,
        () => <StructurePage place={place} companyName="PT Contoh Satu" />,
        keys,
    );
    return { ...view, user: userEvent.setup() };
}
async function openGroup(search: CompanySearch = {}, keys = GROUP_ALL) {
    const onSearch = vi.fn();
    const view = await renderScreen(
        "/group/organization",
        () => <GroupStructurePage search={search} onSearch={onSearch} />,
        keys,
    );
    return { ...view, onSearch, user: userEvent.setup() };
}
type User = ReturnType<typeof userEvent.setup>;
const button = (name: string | RegExp) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string | RegExp) => expect(screen.queryByRole("button", { name })).toBeNull();
const name = () => screen.findByRole<HTMLInputElement>("textbox", { name: "Nama" });
async function pick(user: User, field: RegExp, option: RegExp) {
    await user.click(screen.getByRole("combobox", { name: field }));
    await user.click(await screen.findByRole("option", { name: option }));
}
async function act_on(user: User, row: string, action: string) {
    await user.click(await button(`Aksi ${row}`));
    await user.click(await screen.findByRole("menuitem", { name: action }));
}

test("the tree shows each Division with its Jabatan, their people, and their modules (BR4, DS-F02)", async () => {
    await open();
    screen.getByRole("heading", { level: 1, name: "Struktur Organisasi" });
    screen.getByText("Divisi dan Jabatan di PT Contoh Satu.");
    const tree = await screen.findByRole("list", { name: "Struktur Organisasi" });
    const row = (text: string) => within(tree).getByText(text).parentElement?.textContent;
    expect(row("Direksi")).toContain("1 jabatan");
    expect(row("Direktur")).toContain("1 orangBelum ada hak akses");
    expect(row("Manager")).toContain("3 orang4 modul");
    expect(server.getStructureFn).toHaveBeenCalledOnce();
});

test("the expand button closes and opens a Division", async () => {
    const { user } = await open();
    const toggle = await button("Direksi");
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    await user.click(toggle);
    expect(screen.queryByText("Manager")).toBeNull();
    await user.click(toggle);
    screen.getByText("Manager");
});

test("the search filters the loaded tree without a request, and says when nothing matches (DS-G06)", async () => {
    const { user } = await open();
    await screen.findByText("Direktur");
    const field = screen.getByRole("textbox", { name: "Cari divisi atau jabatan" });
    await user.type(field, "manag");
    screen.getByText("Manager");
    expect(screen.queryByText("Direktur")).toBeNull();
    await user.clear(field);
    await user.type(field, "gudang");
    screen.getByText("Divisi atau jabatan tidak ditemukan");
    screen.getByText("Ubah pencarian.");
    expect(server.getStructureFn).toHaveBeenCalledOnce();
});

test("Tambah Divisi needs a name, then saves at the top and tells both modes (DS-O04, FD10)", async () => {
    server.addDivisionFn.mockResolvedValue(DIVISIONS[0]);
    const { user, refresh } = await open();
    await user.click(await button("Tambah Divisi"));
    await screen.findByText("Lengkapi: Nama.");
    expect((await button("Tambah")).disabled).toBe(true);
    await user.type(await name(), " Keuangan ");
    await user.click(await button("Tambah"));
    await screen.findByText("Divisi disimpan");
    expect(server.addDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, body: { name: "Keuangan", parent_id: null } },
    });
    expect(refresh).toHaveBeenCalledWith(
        ["organization", group, "structure", COMPANY],
        ["organization", own, "structure", COMPANY],
    );
    expect(screen.queryByRole("dialog")).toBeNull();
});

test("AC2: a taken name shows at its field, keeps the input, and a change opens the button (FF06)", async () => {
    const details = [{ path: "name", code: "taken", message: "x" }];
    server.addDivisionFn.mockRejectedValue(failure({ code: "name_taken", details }));
    const { user } = await open();
    await user.click(await button("Tambah Divisi"));
    await user.type(await name(), "keuangan");
    await user.click(await button("Tambah"));
    await screen.findByText("Nama ini sudah dipakai di tempat yang sama.");
    expect((await name()).value).toBe("keuangan");
    await user.type(await name(), "2");
    expect((await button("Tambah")).disabled).toBe(false);
});

test("AC1: a move below itself is refused at the parent (FF06)", async () => {
    const details = [{ path: "parent_id", code: "invalid", message: "x" }];
    server.changeDivisionFn.mockRejectedValue(failure({ code: "division_cycle", details }));
    const { user } = await open();
    await act_on(user, "Direksi", "Pindahkan");
    screen.getByRole("dialog", { name: "Pindahkan Divisi" });
    await pick(user, /^Divisi Induk/, /^HR/);
    await user.click(await button("Simpan"));
    await screen.findByText("Divisi tidak dapat dipindahkan ke bawah dirinya sendiri.");
    expect(server.changeDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, id: DIREKSI, body: { name: "Direksi", parent_id: HR, version: 1 } },
    });
});

test("a Division cannot choose itself as its parent, and can go to the top", async () => {
    server.changeDivisionFn.mockResolvedValue(DIVISIONS[1]);
    const { user } = await open();
    await act_on(user, "HR", "Pindahkan");
    await user.click(screen.getByRole("combobox", { name: "Divisi Induk: Direksi" }));
    expect(screen.getAllByRole("option").map(({ textContent }) => textContent)).toEqual([
        "Tanpa divisi induk",
        "Direksi",
    ]);
    await user.click(screen.getByRole("option", { name: "Tanpa divisi induk" }));
    await user.click(await button("Simpan"));
    await screen.findByText("Divisi disimpan");
    expect(server.changeDivisionFn.mock.calls[0]?.[0].data.body).toEqual({ name: "HR", parent_id: null, version: 2 });
});

test("the limit of the tree shows its own text", async () => {
    server.addDivisionFn.mockRejectedValue(failure({ code: "limit_reached", message: "umum" }));
    const { user } = await open();
    await user.click(await button("Tambah Divisi"));
    await user.type(await name(), "A");
    await user.click(await button("Tambah"));
    expect((await screen.findByRole("alert")).textContent).toContain("Struktur divisi sudah mencapai batas tingkat");
});

test("a lost answer is uncertain, never a failure, and the tree reads again (DS-M07)", async () => {
    server.addDivisionFn.mockRejectedValue(failure({ status: 0, code: "no_connection", message: "Koneksi terputus." }));
    const { user, refresh } = await open();
    await user.click(await button("Tambah Divisi"));
    await user.type(await name(), "A");
    await user.click(await button("Tambah"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa struktur organisasi dahulu.",
    );
    expect(refresh).toHaveBeenCalled();
});

test("a Division that changed elsewhere shows the banner and keeps the draft (FD11, DS-M09)", async () => {
    const { user } = await open();
    await screen.findByText("Direktur");
    server.getStructureFn.mockResolvedValue({
        ...STRUCTURE,
        divisions: STRUCTURE.divisions.map((one) => (one.id === HR ? { ...one, name: "SDM", version: 9 } : one)),
    });
    await act_on(user, "HR", "Ubah");
    await user.type(await name(), " 2");
    expect((await screen.findByRole("status")).textContent).toContain("Data ini sudah berubah.");
    expect((await name()).value).toBe("HR 2");
    await user.click(await button("Muat Ulang"));
    await user.click(await button("Buang"));
    expect((await name()).value).toBe("SDM");
    server.changeDivisionFn.mockResolvedValue(DIVISIONS[1]);
    await user.type(await name(), " 3");
    await user.click(await button("Simpan"));
    await waitFor(() => expect(server.changeDivisionFn.mock.calls[0]?.[0].data.body.version).toBe(9));
    expect(server.getStructureFn.mock.calls.at(-1)?.[0].data.background).toBe(true); // S31
});

test("a changed sheet asks before it closes; an unchanged one does not (DS-O05)", async () => {
    const { user } = await open();
    await user.click(await button("Tambah Divisi"));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await user.click(await button("Tambah Divisi"));
    await user.type(await name(), "A");
    await user.click(await button("Batal"));
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Buang"));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(server.addDivisionFn).not.toHaveBeenCalled();
});

test("AC4: a Jabatan is a Division with a Position; an existing pair shows at the Position (FF06)", async () => {
    const details = [{ path: "position_id", code: "taken", message: "x" }];
    server.addRoleFn.mockRejectedValue(failure({ code: "role_exists", details }));
    const { user } = await open();
    await act_on(user, "HR", "Tambah Jabatan");
    await screen.findByRole("combobox", { name: "Divisi: HR" });
    screen.getByText("Lengkapi: Posisi.");
    await pick(user, /^Posisi/, /^Manager/);
    await user.click(await button("Tambah"));
    await screen.findByText("Jabatan ini sudah ada di divisi tersebut.");
    expect(server.addRoleFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, body: { division_id: HR, position_id: MANAGER } },
    });
});

test("without a Position, Tambah Jabatan says where one comes from", async () => {
    server.getStructureFn.mockResolvedValue({ ...STRUCTURE, positions: [] });
    const { user } = await open();
    await user.click(await button("Tambah Jabatan"));
    await screen.findByText("Belum ada Posisi. Posisi ditambahkan di mode Grup, menu Posisi.");
});

test("a delete of a Division asks first, and Batal changes nothing (FF08, DS-W04)", async () => {
    server.removeDivisionFn.mockResolvedValue(undefined);
    const { user } = await open();
    await act_on(user, "HR", "Hapus");
    const dialog = await screen.findByRole("alertdialog", { name: "Hapus divisi HR?" });
    within(dialog).getByText("Tindakan ini tidak dapat dibatalkan.");
    await user.click(await button("Batal"));
    expect(server.removeDivisionFn).not.toHaveBeenCalled();
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("button", { name: "Aksi HR" })));
    await act_on(user, "HR", "Hapus");
    await user.click(await button("Hapus"));
    await screen.findByText("Divisi dihapus");
    expect(server.removeDivisionFn).toHaveBeenCalledExactlyOnceWith({ data: { context: own, id: HR } });
});

test("AC15: a Division in use says why, inside the dialog (FF06)", async () => {
    server.removeDivisionFn.mockRejectedValue(failure({ code: "in_use", message: "umum" }));
    const { user } = await open();
    await act_on(user, "Direksi", "Hapus");
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe("Divisi ini masih memiliki sub-divisi atau jabatan.");
    screen.getByRole("alertdialog", { name: "Hapus divisi Direksi?" });
});

test("AC15: a Jabatan with people says how many hold it", async () => {
    server.removeRoleFn.mockRejectedValue(failure({ code: "in_use", message: "umum" }));
    const { user } = await open();
    await user.click(await button("Hapus HR · Manager"));
    await screen.findByRole("alertdialog", { name: "Hapus jabatan HR · Manager?" });
    screen.getByText("Hak akses jabatan ini ikut terhapus. Tindakan ini tidak dapat dibatalkan.");
    await user.click(await button("Hapus"));
    expect((await screen.findByRole("alert")).textContent).toBe("Jabatan ini masih dipegang 3 orang.");
    expect(server.removeRoleFn).toHaveBeenCalledExactlyOnceWith({ data: { context: own, id: JABATAN } });
});

test("after a delete the focus goes to the title, because the row is gone (DS-A07)", async () => {
    server.removeRoleFn.mockResolvedValue(undefined);
    const { user, queryClient, refresh } = await open();
    await user.click(await button("Hapus HR · Manager"));
    server.getStructureFn.mockResolvedValue({ ...STRUCTURE, roles: STRUCTURE.roles.slice(0, 1) });
    refresh.mockImplementation((...keys) =>
        keys.forEach((queryKey) => void queryClient.invalidateQueries({ queryKey })),
    );
    await user.click(await button("Hapus"));
    await waitFor(() => expect(screen.queryByText("Manager")).toBeNull());
    await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("heading", { level: 1 })));
});

test("AC6: each action shows only with its own right (FS12, DS-G04)", async () => {
    const view = await open(["organization:read"]);
    await screen.findByText("Direktur");
    for (const action of ["Tambah Divisi", "Tambah Jabatan", /^Aksi/, /^Hapus/]) missing(action);
    view.unmount();
    const { user } = await open(["organization:read", "organization:write"]);
    missing(/^Hapus/);
    await user.click(await button("Aksi HR"));
    expect(screen.getAllByRole("menuitem").map(({ textContent }) => textContent)).toEqual([
        "Tambah Jabatan",
        "Tambah Divisi",
        "Ubah",
        "Pindahkan",
    ]);
});

test("the empty structure offers the first Division; the copy is an offer of the Group mode only (DS-G06)", async () => {
    const empty = { divisions: [], roles: [], positions: [] };
    server.getStructureFn.mockResolvedValue(empty);
    server.getGroupStructureFn.mockResolvedValue(empty);
    const view = await open();
    await screen.findByText("Belum ada Divisi");
    screen.getByText("Tambahkan Divisi pertama.");
    missing("Tambah Jabatan");
    view.unmount();
    await openGroup();
    await screen.findByText("Tambahkan Divisi pertama, atau salin dari Perusahaan lain.");
});

test("a failed read says so and offers a new try (DS-M08)", async () => {
    server.getStructureFn.mockRejectedValueOnce(
        failure({ status: 500, code: "internal", message: "Terjadi kendala." }),
    );
    const { user } = await open();
    await screen.findByText("Terjadi kendala.");
    await user.click(await button("Coba Lagi"));
    await screen.findByText("Direktur");
});

test("the Group mode opens the first Company, names it, and uses its operations (DS-HR05)", async () => {
    server.addGroupDivisionFn.mockResolvedValue(DIVISIONS[0]);
    const { user } = await openGroup();
    await screen.findByText("Divisi dan Jabatan di PT A.");
    screen.getByText("Grup");
    await screen.findByText("Direktur");
    await user.click(await button("Tambah Divisi"));
    screen.getByText("Berlaku untuk 1 Perusahaan: PT A.");
    await user.type(await name(), "Keuangan");
    await user.click(await button("Tambah"));
    await screen.findByText("Divisi disimpan");
    expect(server.addGroupDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, companyId: COMPANY, body: { name: "Keuangan", parent_id: null } },
    });
    expect(server.addDivisionFn).not.toHaveBeenCalled();
    expect(server.getStructureFn).not.toHaveBeenCalled();
});

test("without the name of its Company, the Group mode offers no action (DS-HR05)", async () => {
    server.companyOptionsFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Belum dapat." }));
    await openGroup({ company: COMPANY });
    await screen.findByText("Direktur");
    for (const action of ["Tambah Divisi", "Tambah Jabatan", /^Aksi/, /^Hapus/]) missing(action);
});

test("a delete of the Group mode names its Company before it runs (DS-HR05)", async () => {
    const { user } = await openGroup();
    await user.click(await button("Hapus HR · Manager"));
    const dialog = await screen.findByRole("alertdialog");
    within(dialog).getByText(/Berlaku untuk 1 Perusahaan: PT A\./);
});

test("the choice of the Company goes to the address, and the address decides (FD04)", async () => {
    const { user, onSearch } = await openGroup({ company: OTHER_COMPANY });
    await screen.findByText("Divisi dan Jabatan di PT B.");
    expect(server.getGroupStructureFn.mock.calls[0]?.[0].data.companyId).toBe(OTHER_COMPANY);
    await user.click(await button("Perusahaan: PT B"));
    await user.click(await screen.findByRole("option", { name: /PT A/ }));
    expect(onSearch).toHaveBeenCalledExactlyOnceWith({ company: COMPANY });
});

test("the server searches the Companies 300 ms after the last key", async () => {
    const { user } = await openGroup();
    await user.click(await button("Perusahaan: PT A"));
    await user.type(screen.getByRole("combobox", { name: "Cari perusahaan" }), "ptb");
    const texts = () => server.companyOptionsFn.mock.calls.map(([options]) => options.data.q).filter(Boolean);
    expect(texts()).toEqual([]);
    await waitFor(() => expect(texts()).toEqual(["ptb"]));
});

test("the copy opens for the shown Company, only with the right to change", async () => {
    const view = await openGroup();
    await screen.findByText("Direktur");
    const link = screen.getByRole("link", { name: "Salin dari Perusahaan Lain" });
    expect(link.getAttribute("href")).toBe(`/group/organization/copy?company=${COMPANY}`);
    view.unmount();
    await openGroup({}, ["organization_setup:read"]);
    await screen.findByText("Direktur");
    expect(screen.queryByRole("link", { name: "Salin dari Perusahaan Lain" })).toBeNull();
});

test("without a Company there is nothing to prepare, and a refused choice says so", async () => {
    server.companyOptionsFn.mockResolvedValue([]);
    const view = await openGroup();
    await screen.findByText("Belum ada Perusahaan");
    view.unmount();
    server.companyOptionsFn.mockRejectedValue(failure({ status: 403, code: "permission_denied", message: "Ditolak." }));
    await openGroup();
    await screen.findByText("Ditolak.");
    await act(async () => {});
    expect(server.getGroupStructureFn).not.toHaveBeenCalled();
});
