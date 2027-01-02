import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { type ReactNode, useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { columnHelper, DataTable, DataTableRow } from "../src/components/data-table";

type Row = { id: string; code: string; name: string; people: number };
const column = columnHelper<Row>();
const columns = column.columns([
    column.accessor("code", { header: "Kode", meta: { sortable: true } }),
    column.accessor("name", { header: "Nama", meta: { sortable: true, identifier: true } }),
    column.accessor("people", { header: "Orang", meta: { align: "right" } }),
]);
const rows: Row[] = [
    { id: "a", code: "SATU", name: "PT Contoh Satu", people: 2 },
    { id: "b", code: "DUA", name: "PT Contoh Dua", people: 0 },
];
const getRowId = (row: Row) => row.id;
const nameOf = (row: Row) => row.name;

const list = () => ({
    name: "perusahaan",
    label: "Perusahaan",
    columns,
    rows: rows as Row[] | undefined,
    total: 45 as number | undefined,
    getRowId,
    nameOf,
    empty: "Belum ada Perusahaan",
    sort: "name",
    onSort: vi.fn(),
    onReload: vi.fn(),
    detail: { onOpen: vi.fn() },
    pager: { page: 1, limit: 20, onPage: vi.fn(), onLimit: vi.fn() },
});
type Over = Partial<ReturnType<typeof list>> & {
    busy?: boolean;
    error?: { text: string; onRetry: () => void };
    selection?: { ids: string[]; onChange: (ids: string[]) => void };
    reports?: (columns: string[]) => ReactNode;
};
function show(over: Over = {}) {
    const props = { ...list(), ...over };
    const view = render(<DataTable {...props} />);
    return { ...props, ...view };
}
const button = (name: string) => screen.getByRole("button", { name });
const off = (name: string) => button(name).getAttribute("aria-disabled") === "true";

describe("DataTable, the form of a list (FU01, FU05, DS-G03)", () => {
    it("names the table, its headers, and its rows", () => {
        show();
        const table = screen.getByRole("table", { name: "Perusahaan" });
        expect(
            within(table)
                .getAllByRole("columnheader")
                .map((head) => head.textContent),
        ).toEqual(["Kode", "Nama", "Orang", "Detail"]);
        expect(within(table).getAllByRole("row")).toHaveLength(3);
        expect(screen.getByRole("region", { name: "Perusahaan" }).tabIndex).toBe(0);
    });

    it("shows the title with the total and the reload (AC2)", async () => {
        const { onReload } = show();
        screen.getByRole("heading", { name: "Perusahaan (45)" });
        await userEvent.click(button("Muat Ulang"));
        expect(onReload).toHaveBeenCalledOnce();
    });

    it("shows a named skeleton before the first answer", () => {
        show({ rows: undefined, total: undefined });
        screen.getByRole("status", { name: "Memuat data" });
        screen.getByRole("heading", { name: "Perusahaan" });
        expect(screen.queryByRole("table")).toBeNull();
        expect(screen.queryByRole("navigation")).toBeNull();
    });

    it("shows the empty text without a table and a pager", () => {
        show({ rows: [], total: 0 });
        screen.getByText("Belum ada Perusahaan");
        expect(screen.queryByRole("table")).toBeNull();
        expect(screen.queryByRole("navigation")).toBeNull();
    });

    it("offers Coba Lagi after a failed first load", async () => {
        const onRetry = vi.fn();
        show({ rows: undefined, total: undefined, error: { text: "Gagal dimuat.", onRetry } });
        expect(screen.getByRole("alert").textContent).toContain("Gagal dimuat.");
        expect(screen.queryByRole("status", { name: "Memuat data" })).toBeNull();
        await userEvent.click(button("Coba Lagi"));
        expect(onRetry).toHaveBeenCalledOnce();
    });

    it("keeps the rows under the message when a reload fails", () => {
        show({ error: { text: "Gagal dimuat.", onRetry: () => {} } });
        screen.getByRole("alert");
        screen.getByRole("table", { name: "Perusahaan" });
    });

    it("marks the region busy while the next rows load", () => {
        show({ busy: true });
        expect(screen.getByRole("table").closest("[aria-busy]")?.getAttribute("aria-busy")).toBe("true");
    });
});

describe("sort (AC6, FU06)", () => {
    it("says the order on the header and asks for the other one", async () => {
        const { onSort, rerender } = show();
        const head = (name: string) => screen.getByRole("columnheader", { name });
        expect(head("Nama").getAttribute("aria-sort")).toBe("ascending");
        expect(head("Kode").getAttribute("aria-sort")).toBe("none");
        expect(head("Orang").hasAttribute("aria-sort")).toBe(false);
        expect(within(head("Orang")).queryByRole("button", { name: "Orang" })).toBeNull();

        await userEvent.click(button("Nama"));
        expect(onSort).toHaveBeenLastCalledWith("-name");
        await userEvent.click(button("Kode"));
        expect(onSort).toHaveBeenLastCalledWith("code");
        // The table does not sort: the API does.
        expect(screen.getAllByRole("row")[1]?.textContent).toContain("PT Contoh Satu");

        rerender(<DataTable {...list()} sort="-name" onSort={onSort} />);
        expect(head("Nama").getAttribute("aria-sort")).toBe("descending");
        await userEvent.click(button("Nama"));
        expect(onSort).toHaveBeenLastCalledWith("name");
    });
});

describe("detail (AC5)", () => {
    it("opens by an action", async () => {
        const { detail } = show();
        await userEvent.click(button("Buka detail PT Contoh Dua"));
        expect(detail.onOpen).toHaveBeenCalledExactlyOnceWith(rows[1]);
    });

    it("opens by a link that the keyboard reaches", () => {
        const props = list();
        render(
            <DataTable
                {...props}
                detail={{ link: (row: Row, icon) => <a href={`/perusahaan/${row.id}`}>{icon}</a> }}
            />,
        );
        const link = screen.getByRole("link", { name: "Buka detail PT Contoh Satu" });
        expect(link.getAttribute("href")).toBe("/perusahaan/a");
    });
});

describe("selection (AC11)", () => {
    function Selecting({ start = [] as string[] }) {
        const [ids, setIds] = useState(start);
        return <DataTable {...list()} selection={{ ids, onChange: setIds }} />;
    }
    const box = (name: string) => screen.getByRole("checkbox", { name });

    it("has no checkbox without a use", () => {
        show();
        expect(screen.queryByRole("checkbox")).toBeNull();
    });

    it("selects a row, the page, and nothing, and keeps the rows of another page", async () => {
        const user = userEvent.setup();
        render(<Selecting start={["z"]} />);
        screen.getByText("1 terpilih");
        const all = box("Pilih semua di halaman ini");
        expect(all.getAttribute("aria-checked")).toBe("false");

        await user.click(box("Pilih PT Contoh Dua"));
        screen.getByText("2 terpilih");
        expect(all.getAttribute("aria-checked")).toBe("mixed");
        await user.click(all);
        screen.getByText("3 terpilih");
        expect(all.getAttribute("aria-checked")).toBe("true");
        await user.click(all);
        screen.getByText("1 terpilih");

        await user.click(button("Batalkan Pilihan"));
        expect(screen.queryByText(/terpilih/)).toBeNull();
        // The button is gone, so the focus goes to the title (DS-A07).
        expect(document.activeElement).toBe(screen.getByRole("heading", { name: "Perusahaan (45)" }));
    });
});

describe("reports", () => {
    it("gives the buttons the columns on the screen", () => {
        show({ reports: (shown) => <p>{shown.join(",")}</p> });
        screen.getByText("code,name,people");
    });
});

describe("pager (AC8, AC9, AC10)", () => {
    const nav = () => screen.getByRole("navigation", { name: "Halaman Perusahaan" });
    const at = (page: number, limit = 20) => ({ ...list().pager, page, limit });

    it("says the range and the page, and goes to each place", async () => {
        const pager = at(2);
        show({ pager });
        expect(nav().textContent).toContain("Menampilkan 21-40 dari 45");
        expect(nav().textContent).toContain("2 / 3");
        for (const [name, page] of [
            ["Halaman pertama", 1],
            ["Halaman sebelumnya", 1],
            ["Halaman berikutnya", 3],
            ["Halaman terakhir", 3],
        ] as const) {
            await userEvent.click(button(name));
            expect(pager.onPage).toHaveBeenLastCalledWith(page);
        }
    });

    it("stops at both ends and keeps the focus on the button", async () => {
        const last = at(3);
        const { unmount } = show({ pager: last });
        expect(nav().textContent).toContain("41-45 dari 45");
        expect([off("Halaman berikutnya"), off("Halaman terakhir"), off("Halaman pertama")]).toEqual([
            true,
            true,
            false,
        ]);
        await userEvent.click(button("Halaman berikutnya"));
        expect(last.onPage).not.toHaveBeenCalled();
        expect(document.activeElement).toBe(button("Halaman berikutnya"));
        unmount();
        show({ pager: at(1) });
        expect([off("Halaman pertama"), off("Halaman sebelumnya"), off("Halaman berikutnya")]).toEqual([
            true,
            true,
            false,
        ]);
    });

    it("writes large numbers the Indonesian way", () => {
        show({ total: 12345, pager: at(100) });
        expect(nav().textContent).toContain("1.981-2.000 dari 12.345");
    });

    it("never goes past page 1 000, the last one that the API serves", async () => {
        const pager = at(1000, 10);
        show({ total: 17000, pager });
        expect(nav().textContent).toContain("1.000 / 1.000");
        expect(off("Halaman berikutnya")).toBe(true);
    });

    it("offers 10, 20, 50, and 100 rows", async () => {
        const user = userEvent.setup();
        const pager = at(3);
        show({ pager });
        const choice = screen.getByRole("combobox", { name: "Baris" });
        expect(choice.textContent).toBe("20");
        choice.focus();
        await user.keyboard("{Enter}");
        expect(screen.getAllByRole("option").map((option) => option.textContent)).toEqual(["10", "20", "50", "100"]);
        await user.keyboard("{ArrowDown}{Enter}");
        expect(pager.onLimit).toHaveBeenCalledExactlyOnceWith(50);
    });

    it("shows a limit of the address that is no choice", () => {
        show({ pager: at(1, 7) });
        expect(screen.getByRole("combobox", { name: "Baris" }).textContent).toBe("7");
    });

    it("leads back from a page that is gone", async () => {
        const pager = at(9);
        show({ rows: [], pager });
        screen.getByText("Halaman ini tidak ada lagi.");
        expect(screen.queryByText("Belum ada Perusahaan")).toBeNull();
        await userEvent.click(button("Ke Halaman Pertama"));
        expect(pager.onPage).toHaveBeenCalledExactlyOnceWith(1);
    });
});

describe("DataTable, the form plain", () => {
    it("shows the header and the rows only", () => {
        render(<DataTable form="plain" label="Posisi" columns={columns} rows={rows} getRowId={getRowId} />);
        const table = screen.getByRole("table", { name: "Posisi" });
        expect(within(table).getAllByRole("row")).toHaveLength(3);
        expect(screen.queryByRole("button")).toBeNull();
        expect(screen.queryByRole("heading")).toBeNull();
        expect(screen.queryByRole("navigation")).toBeNull();
    });

    it("lets a screen wrap each row, for a drag", () => {
        const Wrapped = ({ row, children }: { row: Row; children: ReactNode }) => (
            <DataTableRow data-testid={row.id}>{children}</DataTableRow>
        );
        render(
            <DataTable form="plain" label="Posisi" columns={columns} rows={rows} getRowId={getRowId} Row={Wrapped} />,
        );
        expect(screen.getByTestId("b").textContent).toContain("PT Contoh Dua");
    });
});
