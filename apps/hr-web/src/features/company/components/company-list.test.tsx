import { group } from "@hris/web-core/active-context";
import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { COMPANY, RECORD } from "../../../../test/mock-api";
import { failure, renderScreen } from "../../../../test/screen";
import * as functions from "../company.functions";
import type { CompanySearch } from "../company.schema";
import { CompanyList } from "./company-list";

// In the browser a server function is a network call, so this is the network boundary (FQ03).
vi.mock("../company.functions");
const server = vi.mocked(functions);
const row = { id: COMPANY, code: "PTA", name: "PT Contoh Satu", logo_url: null, status: "active" } as const;

beforeEach(() => {
    vi.resetAllMocks();
    server.listCompaniesFn.mockResolvedValue({ items: [row], total: 45 });
});

const WRITE = ["company_setup:read", "company_setup:write"];

async function open(search: CompanySearch = {}, groupKeys = WRITE) {
    const onSearch = vi.fn();
    const view = await renderScreen(
        "/group/companies",
        () => <CompanyList search={search} onSearch={onSearch} />,
        groupKeys,
    );
    return { ...view, onSearch, user: userEvent.setup() };
}
const button = (name: string) => screen.findByRole("button", { name });
const field = (name: string) => screen.findByRole<HTMLInputElement>("textbox", { name });

test("a row shows initials, name as a link, code, and status (DS-G02)", async () => {
    await open();
    const link = await screen.findByRole("link", { name: "PT Contoh Satu" });
    expect(link.getAttribute("href")).toBe(`/group/companies/${COMPANY}`);
    screen.getByText("CS");
    screen.getByRole("cell", { name: "PTA" });
    screen.getByRole("cell", { name: "Aktif" });
    screen.getByRole("heading", { level: 1, name: "Perusahaan" });
    screen.getByText("Semua Perusahaan dalam Grup.");
    screen.getByText("Grup"); // DS-HR05
});

test("the code comes first, and the filters and the table are one card (DS-F07, DS-G02)", async () => {
    await open();
    await screen.findByRole("link", { name: "PT Contoh Satu" });
    expect(screen.getAllByRole("columnheader").map((cell) => cell.textContent)).toEqual([
        "Kode",
        "Nama",
        "Status",
        "Detail",
    ]);
    screen.getByRole("heading", { level: 2, name: "Perusahaan (45)" });
    const detail = screen.getByRole("link", { name: "Buka detail PT Contoh Satu" });
    expect(detail.getAttribute("href")).toBe(`/group/companies/${COMPANY}`); // AC5
    const panels = [...document.querySelectorAll("div")].filter((part) => part.classList.contains("bg-muted/50"));
    expect(panels).toHaveLength(1);
    const card = screen.getByRole("separator").parentElement as HTMLElement; // reason: the card holds the line
    expect(card.contains(screen.getByRole("textbox", { name: "Cari" }))).toBe(true);
    expect(card.contains(screen.getByRole("table"))).toBe(true);
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
});

test("a row shows its logo instead of the initials, and the link keeps the name (BR8)", async () => {
    const logo_url = "https://files.test/bucket/logo?signature=1";
    server.listCompaniesFn.mockResolvedValue({ items: [{ ...row, logo_url }], total: 1 });
    await open();
    const link = await screen.findByRole("link", { name: "PT Contoh Satu" });
    expect(link.querySelector("img")?.getAttribute("src")).toBe(logo_url);
    expect(screen.queryByText("CS")).toBeNull();
});

test("the pager, the sort, and the status write the address; the last two go to page 1 (FD04, FU06)", async () => {
    const { user, onSearch } = await open({ page: 2, sort: "code" });
    await user.click(await button("Halaman berikutnya"));
    expect(onSearch).toHaveBeenLastCalledWith({ page: 3 });
    await user.click(await button("Halaman pertama"));
    expect(onSearch).toHaveBeenLastCalledWith({ page: undefined });
    await user.click(await button("Kode"));
    expect(onSearch).toHaveBeenLastCalledWith({ sort: "-code", page: undefined });
    await user.click(screen.getByRole("combobox", { name: "Status" }));
    await user.click(await screen.findByRole("option", { name: "Nonaktif" }));
    expect(onSearch).toHaveBeenLastCalledWith({ status: "inactive", page: undefined });
});

test("the search waits until the person stops typing, and asks once (FD04)", async () => {
    const { user, onSearch } = await open();
    await user.type(await field("Cari"), "pta");
    expect(onSearch).not.toHaveBeenCalled();
    await waitFor(() => expect(onSearch).toHaveBeenCalledExactlyOnceWith({ q: "pta", page: undefined }));
});

test("Hapus Filter shows only with a filter, and a search that still waits is dropped", async () => {
    const { onSearch } = await open({ q: "pt", status: "active" });
    // Both in one step: a slow machine must not let the wait of the search end between them.
    fireEvent.change(screen.getByRole("textbox", { name: "Cari" }), { target: { value: "ptx" } });
    fireEvent.click(screen.getByRole("button", { name: "Hapus Filter" }));
    expect((await field("Cari")).value).toBe("");
    await new Promise((done) => setTimeout(done, 350));
    expect(onSearch).toHaveBeenCalledExactlyOnceWith({ q: undefined, status: undefined, page: undefined });
});

test("a selection stays on another page and ends with another filter, also through Back (AC11, BR9)", async () => {
    const { go } = await openAt({ page: 1 }, [...WRITE, "company_setup:export"]);
    fireEvent.click(await screen.findByRole("checkbox", { name: "Pilih PT Contoh Satu" }));
    go({ page: 2 });
    screen.getByText("1 terpilih");
    go({ status: "active" });
    expect(screen.queryByText("1 terpilih")).toBeNull();
    go({ page: 2 });
    expect(screen.queryByText("1 terpilih")).toBeNull();
});

test("CSV and Cetak need the export right, and take the selected rows (AC12, AC13)", async () => {
    server.exportCompaniesFn.mockResolvedValue(new Response("x") as never); // reason: the type of a server function hides the class
    const reader = await open();
    await screen.findByRole("cell", { name: "PTA" });
    expect(screen.queryByRole("button", { name: "CSV" })).toBeNull();
    reader.unmount();
    const { user } = await open({ q: "pt", sort: "-code" }, [...WRITE, "company_setup:export"]);
    await user.click(await screen.findByRole("checkbox", { name: "Pilih PT Contoh Satu" }));
    expect(screen.getByRole("link", { name: "Cetak (1)" }).getAttribute("href")).toBe("/group/print/companies");
    await user.click(await button("CSV (1)"));
    await waitFor(() => expect(server.exportCompaniesFn).toHaveBeenCalledOnce());
    expect(server.exportCompaniesFn.mock.lastCall?.[0]).toEqual({
        data: {
            context: group,
            report: { q: "pt", sort: "-code", ids: [COMPANY], columns: ["code", "name", "status"] },
        },
    });
});

/** The list with an address that the test moves, as Back or an own navigation does. */
async function openAt(search: CompanySearch, groupKeys = WRITE) {
    const onSearch = vi.fn();
    let go: (next: CompanySearch) => void = () => {};
    function Address() {
        const [at, setAt] = useState(search);
        go = setAt;
        return <CompanyList search={at} onSearch={onSearch} />;
    }
    const view = await renderScreen("/group/companies", () => <Address />, groupKeys);
    const input = await field("Cari");
    const type = (value: string) => fireEvent.change(input, { target: { value } });
    return { ...view, onSearch, type, go: (next: CompanySearch) => act(() => go(next)) };
}
const pastTheWait = () => act(() => new Promise((done) => setTimeout(done, 350)));

test.each<[string, CompanySearch, CompanySearch]>([
    ["another search", { q: "pt" }, { q: "cv" }],
    ["another page of the same search", { q: "pt", page: 2 }, { q: "pt" }],
])("F2: Back to %s ends a search that still waits, and the field shows the address (FD04)", async (_name, from, to) => {
    const { onSearch, type, go } = await openAt(from);
    type("ptx");
    go(to);
    expect((await field("Cari")).value).toBe(to.q);
    await pastTheWait();
    expect(onSearch).not.toHaveBeenCalled();
});

test("F2: an answer to an own search keeps the text that the person typed since", async () => {
    const { onSearch, type, go } = await openAt({});
    type("p");
    await pastTheWait();
    expect(onSearch).toHaveBeenLastCalledWith({ q: "p", page: undefined });
    type("pt");
    go({ q: "p" });
    expect((await field("Cari")).value).toBe("pt");
    await pastTheWait();
    expect(onSearch).toHaveBeenLastCalledWith({ q: "pt", page: undefined });
});

test("F2: a choice of the status keeps the search that still waits", async () => {
    const { onSearch, type, go } = await openAt({ page: 2 });
    const user = userEvent.setup();
    await user.click(screen.getByRole("combobox", { name: "Status" }));
    const option = await screen.findByRole("option", { name: "Nonaktif" });
    type("pt");
    fireEvent.keyDown(option, { key: "Enter" });
    expect(onSearch).toHaveBeenLastCalledWith({ status: "inactive", page: undefined });
    go({ status: "inactive" });
    await pastTheWait();
    expect(onSearch).toHaveBeenLastCalledWith({ q: "pt", page: undefined });
});

test("without a filter there is no Hapus Filter", async () => {
    await open();
    await screen.findByRole("cell", { name: "PTA" });
    expect(screen.queryByRole("button", { name: "Hapus Filter" })).toBeNull();
});

test("the first use, no match, and a failed read each have their own text (DS-G06, FU04)", async () => {
    server.listCompaniesFn.mockResolvedValue({ items: [], total: 0 });
    const first = await open();
    await screen.findByText("Belum ada Perusahaan");
    screen.getByText("Tambahkan Perusahaan pertama untuk memulai.");
    first.unmount();

    const none = await open({ q: "zzz" });
    await screen.findByText("Perusahaan tidak ditemukan");
    screen.getByText("Ubah pencarian atau filter.");
    none.unmount();

    server.listCompaniesFn.mockRejectedValue(failure({ status: 503, code: "unavailable", message: "Belum dapat." }));
    const { user } = await open();
    expect((await screen.findByRole("alert")).textContent).toContain("Belum dapat.");
    server.listCompaniesFn.mockResolvedValue({ items: [row], total: 1 });
    await user.click(await button("Coba Lagi"));
    await screen.findByRole("cell", { name: "PTA" });
});

test("a reader sees the list without an action that needs the write right (FS12)", async () => {
    server.listCompaniesFn.mockResolvedValue({ items: [], total: 0 });
    await open({}, ["company_setup:read"]);
    await screen.findByText("Belum ada Perusahaan");
    expect(screen.queryByText("Tambahkan Perusahaan pertama untuk memulai.")).toBeNull();
    expect(screen.queryByRole("button", { name: "Tambah Perusahaan" })).toBeNull();
});

async function fill() {
    const view = await open();
    await view.user.click(await button("Tambah Perusahaan"));
    await view.user.type(await field("Kode"), "pta");
    await view.user.type(await field("Nama"), "PT Baru");
    return view;
}

test("the button names the open fields until the form is complete (DS-O04)", async () => {
    const { user } = await open();
    await user.click(await button("Tambah Perusahaan"));
    await screen.findByText("Lengkapi: Kode, Nama.");
    expect((await button("Tambah")).hasAttribute("disabled")).toBe(true);
    screen.getByText("Singkatan yang unik, paling banyak 20 karakter. Contoh: PTA.");
    await user.type(await field("Email"), "bukan email");
    screen.getByText("Lengkapi: Kode, Nama. Perbaiki: Email.");
    await user.tab();
    await screen.findByText("Isi email seperti nama@perusahaan.co.id.");
});

test("AC2: a taken code shows at its field, the input stays, and a change opens the button (FF06)", async () => {
    server.addCompanyFn.mockRejectedValue(
        failure({ code: "code_taken", details: [{ path: "code", code: "taken", message: "x" }] }),
    );
    const { user, refresh } = await fill();
    await user.click(await button("Tambah"));
    await screen.findByText("Kode ini sudah dipakai.");
    const code = await field("Kode");
    expect(document.activeElement).toBe(code);
    expect([code.value, (await field("Nama")).value]).toEqual(["pta", "PT Baru"]);
    expect((await button("Tambah")).hasAttribute("disabled")).toBe(true);
    await user.type(code, "b");
    expect((await button("Tambah")).hasAttribute("disabled")).toBe(false);
    expect(refresh).not.toHaveBeenCalled();
});

test("a new Company opens its detail page, and the lists of all tabs read again (FD05, FD10)", async () => {
    server.addCompanyFn.mockResolvedValue({ ...RECORD, version: 1 });
    const { user, router, refresh } = await fill();
    await user.click(await button("Tambah"));
    // The form still holds the typed values, and nobody asks about them.
    await waitFor(() => expect(router.state.location.pathname).toBe(`/group/companies/${COMPANY}`));
    expect(screen.queryByText("Buang perubahan?")).toBeNull();
    await screen.findByText("Perusahaan disimpan");
    expect(server.addCompanyFn).toHaveBeenCalledExactlyOnceWith({
        data: { context: group, body: { code: "pta", name: "PT Baru", address: "", phone: "", email: "" } },
    });
    // The switcher lists Companies too.
    expect(refresh).toHaveBeenCalledWith(["company", group], ["current-session"]);
});

test.each([
    ["a lost answer", new TypeError("lost")],
    ["a system that stopped", failure({ status: 503, code: "unavailable" })],
])("%s of Tambah is uncertain, never a failure (DS-M07)", async (_name, cause) => {
    server.addCompanyFn.mockRejectedValue(cause);
    const { user } = await fill();
    await user.click(await button("Tambah"));
    expect((await screen.findByRole("alert")).textContent).toBe(
        "Status penyimpanan belum pasti. Periksa daftar Perusahaan dahulu.",
    );
});

test("a started form asks before it closes; an empty one does not (DS-O05)", async () => {
    const { user } = await fill();
    await user.keyboard("{Escape}");
    await screen.findByRole("alertdialog", { name: "Buang perubahan?" });
    await user.click(await button("Batal"));
    expect((await field("Nama")).value).toBe("PT Baru");
    await user.click(await button("Batal"));
    await user.click(await button("Buang"));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    await user.click(await button("Tambah Perusahaan"));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
});
