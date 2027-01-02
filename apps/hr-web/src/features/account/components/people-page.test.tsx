import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { companyOptionsFn } from "#/features/organization/organization.functions";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as functions from "../account.functions";
import type { PeopleSearch } from "../account.schema";
import { GROUP_ROLE, HR_MANAGER, HR_STAFF, PERSON, TOKEN } from "../fake-people";
import { PeoplePage } from "./people-page";

// In the browser a server function is a network call, so this is the network boundary (FQ03).
vi.mock("../account.functions");
vi.mock("#/features/organization/organization.functions");
const server = vi.mocked(functions);
const own = company(COMPANY);
const row = {
    id: PERSON,
    name: "Budi Santoso",
    username: "bud",
    role_name: "HR · Manager",
    access_state: "active",
} as const;
const LINK = { url: `http://localhost:3202/access#${TOKEN}`, purpose: "activate" } as const;

beforeEach(() => {
    vi.resetAllMocks();
    server.searchPeopleFn.mockResolvedValue({ items: [row], total: 45 });
    server.searchGroupPeopleFn.mockResolvedValue({ items: [{ ...row, role_name: null }], total: 1 });
    server.roleOptionsFn.mockResolvedValue([
        { id: HR_MANAGER, label: "HR · Manager" },
        { id: HR_STAFF, label: "HR · Staff" },
    ]);
    server.companyRoleOptionsFn.mockResolvedValue([{ id: HR_STAFF, label: "HR · Staff" }]);
    server.groupRoleOptionsFn.mockResolvedValue([{ id: GROUP_ROLE, label: "HR Pusat" }]);
    vi.mocked(companyOptionsFn).mockResolvedValue([
        { id: COMPANY, label: "PT Contoh Satu", hint: "PTA" },
        { id: OTHER_COMPANY, label: "PT Contoh Dua", hint: "PTB" },
    ]);
});

const keysOf = ({ kind }: ActiveContext, actions: string[]) =>
    actions.map((action) => `${kind === "group" ? "account_setup" : "account"}:${action}`);

async function open(context: ActiveContext = own, actions = ["read", "write"], search: PeopleSearch = {}) {
    const onSearch = vi.fn();
    function Address() {
        const [at, setAt] = useState(search);
        const write = (next: Partial<PeopleSearch>) => {
            onSearch(next);
            // A navigation of the router changes the address a moment later, not in the same step.
            setTimeout(() => act(() => setAt((before) => ({ ...before, ...next }))), 20);
        };
        return <PeoplePage context={context} search={at} onSearch={write} />;
    }
    const path = context.kind === "group" ? "/group/accounts" : `/c/${COMPANY}/accounts`;
    const view = await renderScreen(path, () => <Address />, keysOf(context, actions));
    return { ...view, onSearch, user: userEvent.setup() };
}
type User = ReturnType<typeof userEvent.setup>;
const button = (name: string) => screen.findByRole<HTMLButtonElement>("button", { name });
const field = (name: string) => screen.findByRole<HTMLInputElement>("textbox", { name });
async function choose(user: User, name: RegExp, option: string) {
    await user.click(await screen.findByRole("combobox", { name }));
    await user.click(await screen.findByRole("option", { name: option }));
}
const FIRST = { page: 1, limit: 20, sort: "name" } as const;
const ownSearches = () => server.searchPeopleFn.mock.calls.map(([{ data }]) => data.search);

test("a row of a Company shows the name as a link with the username below it, the Jabatan, and the access (DS-G02)", async () => {
    await open();
    const link = await screen.findByRole("link", { name: "Budi Santoso" });
    expect(link.getAttribute("href")).toBe(`/c/${COMPANY}/accounts/${PERSON}`);
    screen.getByRole("heading", { level: 1, name: "Pengguna" });
    screen.getByText("Orang yang dapat memakai aplikasi HR.");
    expect(screen.getAllByRole("columnheader").map((cell) => cell.textContent)).toEqual([
        "Nama",
        "Jabatan",
        "Status Akses",
        "Detail",
    ]);
    screen.getByRole("heading", { level: 2, name: "Pengguna (45)" });
    expect(link.closest("td")?.textContent).toBe("Budi Santosobud");
    screen.getByRole("cell", { name: "HR · Manager" });
    screen.getByRole("cell", { name: "Aktif" });
    expect(screen.queryByRole("button", { name: /^Perusahaan/ })).toBeNull();
});

test("the filters and the table are one card, with one filter panel and one title (DS-F07, DS-F06)", async () => {
    await open();
    await screen.findByRole("link", { name: "Budi Santoso" });
    const panels = [...document.querySelectorAll("div")].filter((part) => part.classList.contains("bg-muted/50"));
    expect(panels).toHaveLength(1);
    const card = screen.getByRole("separator").parentElement as HTMLElement; // reason: the card holds the line
    expect(card.contains(screen.getByRole("textbox", { name: "Cari" }))).toBe(true);
    expect(card.contains(screen.getByRole("table"))).toBe(true);
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
});

test("the Group mode shows the Group role, an empty one in words, and says Grup (DS-HR05)", async () => {
    await open(group);
    const link = await screen.findByRole("link", { name: "Budi Santoso" });
    expect(link.getAttribute("href")).toBe(`/group/accounts/${PERSON}`);
    screen.getByRole("columnheader", { name: "Role Grup" });
    screen.getByRole("cell", { name: "Belum ada" });
    const detail = screen.getByRole("link", { name: "Buka detail Budi Santoso" });
    expect(detail.getAttribute("href")).toBe(`/group/accounts/${PERSON}`); // AC5
    screen.getByText("Grup");
});

test("the search stays out of the address, waits for the last key, and leaves the old page at once (FS11, FD04)", async () => {
    const { user, onSearch, router } = await open(own, ["read"], { page: 2 });
    await screen.findByRole("link", { name: "Budi Santoso" });
    await user.type(await field("Cari"), "bud");
    expect(ownSearches()).toEqual([{ ...FIRST, page: 2 }]);
    await waitFor(() => expect(ownSearches()).toHaveLength(2));
    // One request: never the new text with the page of the old list.
    expect(ownSearches()[1]).toEqual({ q: "bud", ...FIRST });
    expect(onSearch).toHaveBeenCalledExactlyOnceWith({ page: undefined });
    expect(JSON.stringify(onSearch.mock.calls) + router.state.location.href).not.toContain("bud");
});

test("after a search, the pager goes on, also to a page that it had before", async () => {
    const { user } = await open(own, ["read"], { page: 2 });
    await user.type(await field("Cari"), "bud");
    await waitFor(() => expect(ownSearches().at(-1)).toEqual({ q: "bud", ...FIRST }));
    await user.click(await button("Halaman berikutnya"));
    await waitFor(() => expect(ownSearches().at(-1)).toEqual({ q: "bud", ...FIRST, page: 2 }));
});

test("the filters write the address and go to page 1; Hapus Filter clears the search too (FD04)", async () => {
    const { user, onSearch } = await open(group, ["read"], { page: 2 });
    await user.click(await screen.findByRole("combobox", { name: "Status Akses" }));
    expect(screen.getAllByRole("option").map((option) => option.textContent)).toEqual([
        "Semua Status",
        "Belum Aktif",
        "Aktif",
        "Ditutup",
    ]);
    await user.click(screen.getByRole("option", { name: "Belum Aktif" }));
    expect(onSearch).toHaveBeenLastCalledWith({ access: "no_password", page: undefined });
    await user.click(await button("Perusahaan: Semua Perusahaan"));
    await user.click(await screen.findByRole("option", { name: /PT Contoh Dua/ }));
    expect(onSearch).toHaveBeenLastCalledWith({ company: OTHER_COMPANY, page: undefined });
    await waitFor(() =>
        expect(server.searchGroupPeopleFn.mock.lastCall?.[0].data.search).toEqual({
            access: "no_password",
            company_id: OTHER_COMPANY,
            ...FIRST,
        }),
    );
    await user.type(await field("Cari"), "bud");
    await user.click(await button("Hapus Filter"));
    expect(onSearch).toHaveBeenLastCalledWith({ access: undefined, company: undefined, page: undefined });
    expect((await field("Cari")).value).toBe("");
});

test("no person, no match, and a failed read each have their own text (DS-G06, FU04)", async () => {
    server.searchPeopleFn.mockResolvedValue({ items: [], total: 0 });
    const first = await open();
    await screen.findByText("Belum ada Pengguna");
    screen.getByText("Tambahkan orang yang mengelola HR.");
    first.unmount();
    const none = await open(own, ["read"], { access: "closed" });
    await screen.findByText("Pengguna tidak ditemukan");
    screen.getByText("Ubah pencarian atau filter.");
    none.unmount();
    server.searchPeopleFn.mockRejectedValue(failure({ status: 504, code: "timeout", message: "Terlalu lama." }));
    await open();
    expect((await screen.findByRole("alert")).textContent).toContain("Terlalu lama.");
    await button("Coba Lagi");
});

test("a reader has no Tambah Pengguna (FS12)", async () => {
    await open(own, ["read"]);
    await screen.findByRole("link", { name: "Budi Santoso" });
    expect(screen.queryByRole("button", { name: "Tambah Pengguna" })).toBeNull();
});

test("the sort and the row count go to page 1, and the pager writes its page (AC6, AC8, AC10)", async () => {
    const { user, onSearch } = await open(own, ["read"], { page: 3 });
    const pager = await screen.findByRole("navigation", { name: "Halaman Pengguna" });
    expect(pager.textContent).toContain("Menampilkan 41-45 dari 45");
    screen.getByText("3 / 3");
    await user.click(await button("Halaman sebelumnya"));
    expect(onSearch).toHaveBeenLastCalledWith({ page: 2 });
    await user.click(await button("Nama"));
    expect(onSearch).toHaveBeenLastCalledWith({ sort: "-name", page: undefined });
    await waitFor(() => expect(ownSearches().at(-1)).toEqual({ ...FIRST, sort: "-name" }));
    await choose(user, /^Baris/, "50");
    expect(onSearch).toHaveBeenLastCalledWith({ limit: 50, page: undefined });
    await waitFor(() => expect(ownSearches().at(-1)).toEqual({ page: 1, limit: 50, sort: "-name" }));
    expect(screen.queryByRole("button", { name: "Status Akses" })).toBeNull(); // BR6: the database cannot sort by it
});

test("a page after the last one leads to page 1 (AC9)", async () => {
    server.searchPeopleFn.mockResolvedValue({ items: [], total: 45 });
    const { user, onSearch } = await open(own, ["read"], { page: 9 });
    await screen.findByText("Halaman ini tidak ada lagi.");
    await user.click(await button("Ke Halaman Pertama"));
    expect(onSearch).toHaveBeenLastCalledWith({ page: undefined });
});

test("Muat Ulang reads the list again (AC2)", async () => {
    const { user } = await open();
    await screen.findByRole("link", { name: "Budi Santoso" });
    await user.click(await button("Muat Ulang"));
    await waitFor(() => expect(ownSearches()).toHaveLength(2));
});

test("without the export right no row can be selected (AC12)", async () => {
    await open();
    await screen.findByRole("link", { name: "Budi Santoso" });
    expect(screen.queryByRole("checkbox")).toBeNull();
    expect(screen.queryByRole("button", { name: "CSV" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Cetak" })).toBeNull();
});

test.each<[string, (user: User) => Promise<void>, boolean]>([
    ["another page", async (user) => user.click(await button("Halaman berikutnya")), true],
    ["another row count", (user) => choose(user, /^Baris/, "50"), true],
    ["another sort", async (user) => user.click(await button("Nama")), false],
    ["another filter", (user) => choose(user, /^Status Akses/, "Aktif"), false],
    ["a search", async (user) => user.type(await field("Cari"), "bud"), false],
])("%s after a selection keeps it or ends it (AC11, BR9)", async (_name, change, stays) => {
    const { user } = await open(own, ["read", "export"]);
    await user.click(await screen.findByRole("checkbox", { name: "Pilih Budi Santoso" }));
    screen.getByText("1 terpilih");
    await change(user);
    await waitFor(() => expect(ownSearches()).toHaveLength(2));
    if (stays) screen.getByText("1 terpilih");
    else await waitFor(() => expect(screen.queryByText("1 terpilih")).toBeNull());
});

test("AC13: the CSV holds the search, the filter, the sort, and the visible columns in their order", async () => {
    server.exportPeopleFn.mockResolvedValue(new Response("x") as never); // reason: the type of a server function hides the class
    const { user } = await open(own, ["read", "export"], { access: "active", sort: "-username", page: 2 });
    await user.type(await field("Cari"), "bud");
    await waitFor(() => expect(ownSearches().at(-1)).toMatchObject({ q: "bud" }));
    expect((screen.getByRole("link", { name: "Cetak" }) as HTMLAnchorElement).pathname).toBe(
        `/c/${COMPANY}/print/accounts`,
    );
    await user.click(await button("CSV"));
    await waitFor(() => expect(server.exportPeopleFn).toHaveBeenCalledOnce());
    expect(server.exportPeopleFn.mock.lastCall?.[0]).toEqual({
        data: {
            context: own,
            report: {
                q: "bud",
                access: "active",
                sort: "-username",
                columns: ["username", "name", "role", "access"],
            },
        },
    });
});

async function fillOwn() {
    const view = await open();
    await view.user.click(await button("Tambah Pengguna"));
    await screen.findByRole("dialog", { name: "Tambah Pengguna" });
    return view;
}

test("AC7: the people rights alone add a person with a Jabatan, and the link shows once (BR7, BR16, DS-M02)", async () => {
    server.addPersonFn.mockResolvedValue(LINK);
    const { user, refresh, queryClient } = await fillOwn();
    screen.getByText("Lengkapi: Nama, Jabatan.");
    expect((await button("Tambah")).disabled).toBe(true);
    const name = await field("Nama");
    expect([name.autocomplete, (await field("Email")).autocomplete]).toEqual(["off", "off"]); // FF09
    await user.type(name, "Budi Santoso");
    await choose(user, /^Jabatan/, "HR · Staff");
    await user.click(await button("Tambah"));

    const dialog = await screen.findByRole("alertdialog", { name: "Kirim tautan ini ke Budi Santoso" });
    within(dialog).getByText("Tautan hanya tampil sekali dan berlaku 24 jam.");
    within(dialog).getByText(LINK.url);
    expect(server.addPersonFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: own, body: { name: "Budi Santoso", email: "", role_id: HR_STAFF } },
    });
    expect(refresh).toHaveBeenCalledWith(["account"], ["organization"], ["company", group, "setup"]);
    // The token lives in the state of the page only.
    const caches = [queryClient.getQueryCache().getAll(), queryClient.getMutationCache().getAll()].map((cache) =>
        JSON.stringify(cache.map(({ state }) => state)),
    );
    expect(caches.join()).not.toContain(TOKEN);

    await user.click(within(dialog).getByRole("button", { name: "Salin Tautan" }));
    expect(await navigator.clipboard.readText()).toBe(LINK.url);
    await screen.findByText("Tautan disalin");
    await user.click(within(dialog).getByRole("button", { name: "Tutup" }));
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(document.body.textContent).not.toContain(TOKEN);
    await waitFor(() => expect(document.activeElement?.textContent).toBe("Pengguna")); // DS-A07
});

test("a taken email shows at its field and names nobody; the input stays (BR17, FF06)", async () => {
    server.addPersonFn.mockRejectedValue(
        failure({ code: "email_taken", details: [{ path: "email", code: "taken", message: "x" }] }),
    );
    const { user } = await fillOwn();
    await user.type(await field("Nama"), "Budi");
    await user.type(await field("Email"), "budi@contoh.test");
    await choose(user, /^Jabatan/, "HR · Staff");
    await user.click(await button("Tambah"));
    await screen.findByText("Email ini tidak dapat dipakai. Periksa kembali, atau hubungi HR Grup.");
    expect((await field("Email")).value).toBe("budi@contoh.test");
    expect(screen.queryByRole("alertdialog")).toBeNull();
});

test("a lost answer of Tambah is uncertain and leads to the list (DS-M07)", async () => {
    server.addPersonFn.mockRejectedValue(failure({ status: 0, code: "no_connection" }));
    const { user } = await fillOwn();
    await user.type(await field("Nama"), "Budi");
    await choose(user, /^Jabatan/, "HR · Staff");
    await user.click(await button("Tambah"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa daftar Pengguna dahulu.",
    );
});

test("a choice that does not load says so and can be asked again (DS-M08)", async () => {
    server.roleOptionsFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Belum dapat." }));
    const { user } = await fillOwn();
    await screen.findByText(/Belum dapat\./);
    server.roleOptionsFn.mockResolvedValue([{ id: HR_STAFF, label: "HR · Staff" }]);
    await user.click(await button("Coba Lagi"));
    await choose(user, /^Jabatan/, "HR · Staff");
});

test("AC16: the Group adds a person with a Jabatan in two Companies and a Group role (BR16, DS-HR05)", async () => {
    server.addGroupPersonFn.mockResolvedValue(LINK);
    const { user } = await open(group);
    await user.click(await button("Tambah Pengguna"));
    // No field "Jabatan" is on the screen yet, so the line names the two choices that are (DS-O04).
    await screen.findByText("Lengkapi: Nama, Perusahaan atau Role Grup.");
    screen.getByText("Pilih minimal satu Perusahaan, atau satu Role Grup.");
    await user.type(await field("Nama"), "Budi Santoso");
    const [first, second] = [/PT Contoh Satu/, /PT Contoh Dua/];
    const addCompany = async (name: RegExp) => {
        await user.click(await screen.findByRole("combobox", { name: /^Perusahaan/ }));
        await user.click(await screen.findByRole("option", { name }));
    };
    await addCompany(first);
    screen.getByText("Lengkapi: Jabatan."); // the line misses its Jabatan, so nothing is wrong yet (DS-O04)
    screen.getByText("Berlaku untuk 1 Perusahaan: PT Contoh Satu.");
    await addCompany(second);
    screen.getByText("Berlaku untuk 2 Perusahaan: PT Contoh Satu, PT Contoh Dua.");
    // A chosen Company is no choice any more: one Jabatan per Company (BR10).
    await user.click(await screen.findByRole("combobox", { name: /^Perusahaan/ }));
    expect(screen.queryAllByRole("option")).toHaveLength(0);
    await user.keyboard("{Escape}");
    expect((await button("Tambah")).disabled).toBe(true);
    await choose(user, /^Jabatan di PT Contoh Satu/, "HR · Staff");
    await choose(user, /^Jabatan di PT Contoh Dua/, "HR · Staff");
    await choose(user, /^Role Grup/, "HR Pusat");
    screen.getByRole("combobox", { name: /^Alasan/ });
    await user.click(await button("Tambah"));
    await screen.findByRole("alertdialog", { name: "Kirim tautan ini ke Budi Santoso" });
    expect(server.addGroupPersonFn).toHaveBeenCalledExactlyOnceWith({
        data: {
            context: { kind: "group" },
            body: {
                name: "Budi Santoso",
                email: "",
                roles: [
                    { company_id: COMPANY, role_id: HR_STAFF },
                    { company_id: OTHER_COMPANY, role_id: HR_STAFF },
                ],
                group_role_id: GROUP_ROLE,
                reason: "first_setup",
            },
        },
    });
});

test("Keluarkan takes a line out again, and a Group role alone is enough", async () => {
    server.addGroupPersonFn.mockResolvedValue(LINK);
    const { user } = await open(group);
    await user.click(await button("Tambah Pengguna"));
    await user.type(await field("Nama"), "Budi");
    await user.click(await screen.findByRole("combobox", { name: /^Perusahaan/ }));
    await user.click(await screen.findByRole("option", { name: /PT Contoh Satu/ }));
    await user.click(await button("Keluarkan PT Contoh Satu"));
    expect(screen.queryByRole("combobox", { name: /^Jabatan di/ })).toBeNull();
    await choose(user, /^Role Grup/, "HR Pusat");
    await user.click(await button("Tambah"));
    await waitFor(() => expect(server.addGroupPersonFn).toHaveBeenCalledOnce());
    expect(server.addGroupPersonFn.mock.calls[0]?.[0].data.body).toMatchObject({
        roles: [],
        group_role_id: GROUP_ROLE,
    });
});

test("after a choice the sheet says that another Company can follow, and drops the help", async () => {
    const { user } = await open(group);
    await user.click(await button("Tambah Pengguna"));
    const choice = () => screen.findByRole("combobox", { name: /^Perusahaan/ });
    const help = () => screen.queryByText("Pilih minimal satu Perusahaan, atau satu Role Grup.");
    expect((await choice()).textContent).toBe("Pilih perusahaan");
    expect(help()).not.toBeNull();

    await user.click(await choice());
    await user.click(await screen.findByRole("option", { name: /PT Contoh Satu/ }));
    expect((await choice()).textContent).toBe("Tambah perusahaan lain");
    expect(help()).toBeNull();

    await user.click(await button("Keluarkan PT Contoh Satu"));
    expect((await choice()).textContent).toBe("Pilih perusahaan");
    expect(help()).not.toBeNull();

    await choose(user, /^Role Grup/, "HR Pusat");
    expect((await choice()).textContent).toBe("Pilih perusahaan");
    expect(help()).toBeNull();
});

test("the page keeps its rows while another search loads (DS-M04)", async () => {
    const { user } = await open();
    await screen.findByRole("link", { name: "Budi Santoso" });
    server.searchPeopleFn.mockImplementation(() => new Promise(() => {}));
    await user.type(await field("Cari"), "x");
    await act(() => new Promise((done) => setTimeout(done, 350)));
    screen.getByRole("link", { name: "Budi Santoso" });
});
