// The chart of the Group over every Company (L13).
import { group } from "@hris/web-core/active-context";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import { DIVISIONS, HR, JABATAN, STRUCTURE } from "../fake-api";
import * as functions from "../organization.functions";
import { structureSearch } from "../organization.schema";
import * as positions from "../positions.functions";
import { GroupStructurePage } from "./group-structure-page";
import { OWN_RIGHTS, viewport } from "./structure-fixtures";

vi.mock("../organization.functions");
vi.mock("../positions.functions");
const server = vi.mocked(functions);

const ALL = [
    "organization_setup:read",
    "organization_setup:write",
    "organization_setup:delete",
    "organization_setup:grant",
    "company_setup:read",
];
const PT_A = { id: COMPANY, label: "PT A", hint: "PTA" };
const PT_B = { id: OTHER_COMPANY, label: "PT B", hint: "PTB" };
const EMPTY = { divisions: [], roles: [], positions: STRUCTURE.positions };
const many = (n: number) =>
    Array.from({ length: n }, (_, at) => ({
        id: `99999999-9999-4999-8999-${String(at).padStart(12, "0")}`,
        label: `PT ${at}`,
        hint: `P${at}`,
    }));

function companies(all: (typeof PT_A)[]) {
    server.companyOptionsFn.mockImplementation(async ({ data: { ids } }) =>
        all.filter(({ id }) => !ids || ids.includes(id)),
    );
}

beforeEach(() => {
    vi.resetAllMocks();
    companies([PT_A, PT_B]);
    server.getGroupStructureFn.mockImplementation(async ({ data }) => (data.companyId === COMPANY ? STRUCTURE : EMPTY));
    server.getGroupCompanyRoleFn.mockResolvedValue(OWN_RIGHTS);
    vi.mocked(positions.listPositionsFn).mockResolvedValue(STRUCTURE.positions);
    viewport(1280);
});

function Page() {
    const search = structureSearch.parse(useSearch({ strict: false }));
    const navigate = useNavigate();
    return (
        <GroupStructurePage
            search={search}
            onSearch={(next, replace) => void navigate({ to: ".", search: next, replace })}
        />
    );
}
async function open(query = "", keys = ALL) {
    const view = await renderScreen(`/group/organization${query}`, () => <Page />, keys);
    return { ...view, user: userEvent.setup() };
}
const button = (name: string | RegExp) => screen.findByRole<HTMLButtonElement>("button", { name });
const missing = (name: string | RegExp) => expect(screen.queryByRole("button", { name })).toBeNull();
const reads = () => server.getGroupStructureFn.mock.calls.map(([options]) => options.data.companyId);

test("one chart shows the Group, each Company, its Divisions, and their Jabatan", async () => {
    await open();
    await button("PT A, 2 divisi · 2 jabatan");
    await button("PT B, Struktur belum diisi");
    await button("HR · Manager, 3 orang");
    screen.getByText("Grup", { selector: "p" });
    screen.getByText("2 Perusahaan");
    screen.getByRole("button", { name: "Perusahaan: Semua Perusahaan" });
    expect(reads().sort()).toEqual([COMPANY, OTHER_COMPANY].sort());
    expect(server.getStructureFn).not.toHaveBeenCalled();
});

test("at most 4 Companies load at once; each waiting box has a skeleton", async () => {
    companies(many(6));
    const answers: (() => void)[] = [];
    server.getGroupStructureFn.mockImplementation(() => new Promise((resolve) => answers.push(() => resolve(EMPTY))));
    await open();
    await waitFor(() => expect(answers).toHaveLength(4));
    await act(() => new Promise((resolve) => setTimeout(resolve, 20)));
    expect(answers).toHaveLength(4);
    expect(screen.getAllByRole("status", { name: /^Memuat struktur/ })).toHaveLength(6);
    await act(async () => answers[0]?.());
    await waitFor(() => expect(answers).toHaveLength(5));
});

test("a Company that fails shows its error in its own box, with Coba Lagi; the others stay", async () => {
    let fail = true;
    server.getGroupStructureFn.mockImplementation(async ({ data }) => {
        if (data.companyId === OTHER_COMPANY && fail)
            throw failure({ status: 500, code: "internal", message: "Terjadi kendala." });
        return data.companyId === COMPANY ? STRUCTURE : EMPTY;
    });
    const { user } = await open();
    await screen.findByText("Struktur ini gagal dimuat");
    await button("HR · Manager, 3 orang");
    fail = false;
    await user.click(await button("Coba Lagi"));
    await button("PT B, Struktur belum diisi");
});

test("with more than 10 Companies each starts folded and loads when it opens", async () => {
    companies(many(11));
    server.getGroupStructureFn.mockResolvedValue(STRUCTURE);
    const { user } = await open();
    await button("Buka PT 3");
    expect(reads()).toEqual([]);
    await user.click(await button("Buka PT 3"));
    await button("PT 3, 2 divisi · 2 jabatan");
    expect(reads()).toEqual([many(11)[3]?.id]);
});

test("with more than 10 Companies a search loads each one and marks the hits", async () => {
    companies(many(11));
    server.getGroupStructureFn.mockResolvedValue(STRUCTURE);
    const { user } = await open();
    await button("Buka PT 3");
    await user.type(screen.getByRole("textbox", { name: "Cari perusahaan, divisi, atau jabatan" }), "manager");
    await waitFor(() => expect(reads()).toHaveLength(11));
    await waitFor(() =>
        expect(screen.getAllByRole("button", { name: /^HR · Manager, 3 orang, Hasil/ })).toHaveLength(11),
    );
});

test("a search by the name of a Company keeps it with everything below, and drops the others", async () => {
    const { user } = await open();
    await button("HR · Manager, 3 orang");
    const search = screen.getByRole("textbox", { name: "Cari perusahaan, divisi, atau jabatan" });
    await user.type(search, "pt b");
    await button("PT B, Struktur belum diisi, Hasil pencarian");
    missing(/^PT A,/);
    await user.clear(search);
    await user.type(search, "zzz");
    screen.getByText("Divisi atau jabatan tidak ditemukan");
});

test("a Company box opens its panel with the three ways on", async () => {
    const { user, router } = await open();
    await user.click(await button(/^PT A,/));
    const panel = await screen.findByRole("dialog", { name: "PT A" });
    expect(router.state.location.search).toEqual({ of: COMPANY });
    expect(within(panel).getByRole("link", { name: "Salin dari Perusahaan Lain" }).getAttribute("href")).toBe(
        `/group/organization/copy?company=${COMPANY}`,
    );
    expect(within(panel).getByRole("link", { name: "Buka Halaman Perusahaan" }).getAttribute("href")).toBe(
        `/group/companies/${COMPANY}`,
    );
    await user.click(within(panel).getByRole("button", { name: "Tambah Divisi" }));
    await screen.findByText("Berlaku untuk 1 Perusahaan: PT A.");
});

test("a Jabatan of the chart of every Company opens with its Company in the address (L5)", async () => {
    const { user, router } = await open();
    await user.click(await button("HR · Manager, 3 orang"));
    const panel = await screen.findByRole("dialog", { name: "HR · Manager" });
    expect(router.state.location.search).toEqual({ of: COMPANY, role: JABATAN });
    within(panel).getByText("PT A / Direksi / HR");
    await user.click(await within(panel).findByRole("button", { name: "Atur Hak Akses" }));
    await screen.findByRole("dialog", { name: "Hak Akses · HR · Manager" });
    screen.getByText("Berlaku untuk 1 Perusahaan: PT A. Perubahan berlaku untuk 3 orang setelah disimpan.");
});

test("a holder in the panel of the Group mode is a link only with the read right for people (S27)", async () => {
    const href = () => screen.queryByRole("link", { name: "Budi Santoso" })?.getAttribute("href");
    const found = [];
    for (const keys of [ALL, [...ALL, "account_setup:read"]]) {
        const { unmount } = await open(`?company=${COMPANY}&role=${JABATAN}`, keys);
        await screen.findByText("Budi Santoso");
        found.push(href());
        unmount();
    }
    expect(found).toEqual([undefined, `/group/accounts/${OWN_RIGHTS.holders[0]?.account_id}`]);
});

test("the filter shows one Company without the boxes above, and its panel needs no other address", async () => {
    const { user, router } = await open(`?company=${COMPANY}`);
    await button("HR, 1 jabatan · 3 orang");
    missing(/^PT A,/);
    expect(screen.queryByText("2 Perusahaan")).toBeNull();
    expect(reads()).toEqual([COMPANY]);
    await user.click(await button(/^HR,/));
    await screen.findByRole("dialog", { name: "HR" });
    expect(router.state.location.search).toEqual({ company: COMPANY, division: HR });
});

test("the choice of the Company goes to the address, with Semua Perusahaan first (FD04)", async () => {
    const { user, router } = await open(`?company=${OTHER_COMPANY}`);
    await user.click(await button("Perusahaan: PT B"));
    await user.click(await screen.findByRole("option", { name: /PT A/ }));
    await waitFor(() => expect(router.state.location.search).toEqual({ company: COMPANY }));
    await user.click(await button("Perusahaan: PT A"));
    await user.click(await screen.findByRole("option", { name: "Semua Perusahaan" }));
    await waitFor(() => expect(router.state.location.search).toEqual({}));
});

test("the server searches the Companies 300 ms after the last key", async () => {
    const { user } = await open();
    await user.click(await button("Perusahaan: Semua Perusahaan"));
    await user.type(screen.getByRole("combobox", { name: "Cari perusahaan" }), "ptb");
    const texts = () => server.companyOptionsFn.mock.calls.map(([options]) => options.data.q).filter(Boolean);
    expect(texts()).toEqual([]);
    await waitFor(() => expect(texts()).toEqual(["ptb"]));
});

test("Tambah Divisi over every Company asks which one, and names it before it saves (DS-HR05)", async () => {
    server.addGroupDivisionFn.mockResolvedValue(DIVISIONS[0]);
    const { user } = await open();
    await user.click(await button("Tambah Divisi"));
    await screen.findByText("Lengkapi: Perusahaan, Nama.");
    await user.click(screen.getByRole("combobox", { name: /^Perusahaan/ }));
    await user.click(await screen.findByRole("option", { name: /PT B/ }));
    screen.getByText("Berlaku untuk 1 Perusahaan: PT B.");
    await user.type(screen.getByRole("textbox", { name: "Nama" }), "Keuangan");
    await user.click(await button("Tambah"));
    await screen.findByText("Divisi disimpan");
    expect(server.addGroupDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, companyId: OTHER_COMPANY, body: { name: "Keuangan", parent_id: null } },
    });
    expect(server.addDivisionFn).not.toHaveBeenCalled();
});

test("Tambah Divisi of a filtered chart goes to that Company", async () => {
    server.addGroupDivisionFn.mockResolvedValue(DIVISIONS[0]);
    const { user } = await open(`?company=${COMPANY}`);
    await user.click(await button("Tambah Divisi"));
    await screen.findByText("Berlaku untuk 1 Perusahaan: PT A.");
    await user.type(screen.getByRole("textbox", { name: "Nama" }), "Keuangan");
    await user.click(await button("Tambah"));
    await screen.findByText("Divisi disimpan");
    expect(server.addGroupDivisionFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, companyId: COMPANY, body: { name: "Keuangan", parent_id: null } },
    });
});

test("the empty structure of one Company offers the first Division or a copy (DS-G06)", async () => {
    await open(`?company=${OTHER_COMPANY}`);
    await screen.findByText("Tambahkan Divisi pertama, atau salin dari Perusahaan lain.");
});

test("without the name of its Company, the Group mode offers no action (DS-HR05)", async () => {
    server.companyOptionsFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Belum dapat." }));
    await open(`?company=${COMPANY}&role=${JABATAN}`);
    await screen.findByRole("dialog", { name: "HR · Manager" });
    missing("Hapus Jabatan");
    missing("Atur Hak Akses");
});

test("a delete of the Group mode names its Company before it runs (DS-HR05)", async () => {
    server.getGroupStructureFn.mockResolvedValue({
        ...STRUCTURE,
        roles: STRUCTURE.roles.map((role) => ({ ...role, people_count: 0 })),
    });
    const { user } = await open(`?company=${COMPANY}&role=${JABATAN}`);
    await user.click(await button("Hapus Jabatan"));
    const dialog = await screen.findByRole("alertdialog");
    within(dialog).getByText(/^Berlaku untuk 1 Perusahaan: PT A\. Hak akses jabatan ini ikut terhapus\./);
});

test("the copy opens for the chosen Company, only with the right to change", async () => {
    const view = await open(`?company=${COMPANY}`);
    const link = await screen.findByRole("link", { name: "Salin dari Perusahaan Lain" });
    expect(link.getAttribute("href")).toBe(`/group/organization/copy?company=${COMPANY}`);
    view.unmount();
    await open("", ["organization_setup:read"]);
    await button(/^PT A,/);
    expect(screen.queryByRole("link", { name: "Salin dari Perusahaan Lain" })).toBeNull();
    missing("Tambah Divisi");
});

test("the tab of the Positions is URL state (L5, L12)", async () => {
    const { user, router } = await open();
    await user.click(await screen.findByRole("tab", { name: "Posisi & Urutan" }));
    await screen.findByRole("table", { name: "Posisi" });
    expect(router.state.location.search).toEqual({ tab: "positions" });
    await act(async () => router.history.back());
    await screen.findByRole("tab", { name: "Bagan", selected: true });
});

test("without a Company there is nothing to prepare, and a refused choice says so", async () => {
    server.companyOptionsFn.mockResolvedValue([]);
    const view = await open();
    await screen.findByText("Belum ada Perusahaan");
    view.unmount();
    server.companyOptionsFn.mockRejectedValue(failure({ status: 403, code: "permission_denied", message: "Ditolak." }));
    await open();
    await screen.findByText("Ditolak.");
    await act(async () => {});
    expect(server.getGroupStructureFn).not.toHaveBeenCalled();
});

test("when the choice gives 20 Companies, the chart says that there can be more", async () => {
    companies(many(20));
    await open();
    await screen.findByText("Bagan menampilkan paling banyak 20 Perusahaan. Pilih Perusahaan untuk melihat yang lain.");
});

test("while a search runs, a box says its hits apart from its totals, which stay those of the whole structure", async () => {
    const { user } = await open();
    await button("HR, 1 jabatan · 3 orang");
    await user.type(screen.getByRole("textbox", { name: "Cari perusahaan, divisi, atau jabatan" }), "manager");
    await button("PT A, 2 divisi · 2 jabatan, 1 hasil");
    await button("HR, 1 jabatan · 3 orang, 1 hasil");
    // Its own Jabatan is no hit, and its totals do not change.
    await button("Direksi, 1 jabatan · 1 orang");
    expect(screen.getAllByText("1 hasil")).toHaveLength(2);
});

test("below md, a row of a search keeps its total and says its hits apart", async () => {
    viewport(375);
    const { user } = await open(`?company=${COMPANY}`);
    await screen.findByRole("button", { name: "Divisi Direksi" });
    await user.type(screen.getByRole("textbox", { name: "Cari divisi atau jabatan" }), "manager");
    await screen.findByRole("button", { name: "HR · Manager, 3 orang, Hasil pencarian" });
    expect(screen.getAllByText("1 jabatan")).toHaveLength(2);
    screen.getByText("1 hasil");
});

test("Tambah Sub-divisi of the Group mode names the Company and the parent, and opens the new panel", async () => {
    const added = { id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa4", parent_id: HR, name: "Payroll", version: 1 };
    server.addGroupDivisionFn.mockResolvedValue(added);
    const { user, router } = await open(`?of=${COMPANY}&division=${HR}`);
    await user.click(await button("Tambah Sub-divisi"));
    const sheet = await screen.findByRole("dialog", { name: "Tambah Sub-divisi" });
    within(sheet).getByText("Berlaku untuk 1 Perusahaan: PT A. Di bawah HR.");
    await user.type(within(sheet).getByRole("textbox", { name: "Nama" }), "Payroll");
    await user.click(within(sheet).getByRole("button", { name: "Tambah" }));
    await screen.findByText("Divisi disimpan");
    await waitFor(() => expect(router.state.location.search).toEqual({ of: COMPANY, division: added.id }));
});
