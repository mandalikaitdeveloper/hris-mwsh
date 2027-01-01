import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { columnHelper, DataTable } from "../src/components/data-table";

type Row = { id: string; name: string; people: number };
const column = columnHelper<Row>();
const columns = column.columns([
    column.accessor("name", { header: "Nama" }),
    column.accessor("people", { header: "Orang", meta: { align: "right" } }),
]);
const rows: Row[] = [
    { id: "a", name: "PT Contoh Satu", people: 2 },
    { id: "b", name: "PT Contoh Dua", people: 0 },
];
const getRowId = (row: Row) => row.id;

type Props = Partial<Parameters<typeof DataTable<Row>>[0]>;
const Subject = (props: Props) => (
    <DataTable
        label="Perusahaan"
        columns={columns}
        rows={rows}
        getRowId={getRowId}
        empty="Belum ada Perusahaan"
        {...props}
    />
);
const pager = (over = {}) => ({ hasPrevious: false, onFirst: vi.fn(), onNext: vi.fn(), ...over });

describe("DataTable (FU01, FU04, DS-G03, DS-A02)", () => {
    it("names the table, its column headers, and its rows", () => {
        render(<Subject />);
        const table = screen.getByRole("table", { name: "Perusahaan" });
        expect(
            within(table)
                .getAllByRole("columnheader")
                .map((h) => h.textContent),
        ).toEqual(["Nama", "Orang"]);
        expect(within(table).getAllByRole("row")).toHaveLength(3);
        expect(within(table).getByRole("cell", { name: "2" }).className).toContain("text-right");
    });

    it("shows a named skeleton before the first answer", () => {
        render(<Subject rows={undefined} />);
        screen.getByRole("status", { name: "Memuat data" });
        expect(screen.queryByRole("table")).toBeNull();
    });

    it("shows the empty text without a table", () => {
        render(<Subject rows={[]} />);
        screen.getByText("Belum ada Perusahaan");
        expect(screen.queryByRole("table")).toBeNull();
    });

    it("offers Coba Lagi after a failed first load", async () => {
        const onRetry = vi.fn();
        render(<Subject rows={undefined} error={{ text: "Gagal dimuat.", onRetry }} />);
        expect(screen.getByRole("alert").textContent).toContain("Gagal dimuat.");
        await userEvent.click(screen.getByRole("button", { name: "Coba Lagi" }));
        expect(onRetry).toHaveBeenCalledOnce();
    });

    it("keeps the rows under the message when a reload fails", () => {
        render(<Subject error={{ text: "Gagal dimuat.", onRetry: () => {} }} />);
        screen.getByRole("alert");
        screen.getByRole("table", { name: "Perusahaan" });
    });

    it("marks the region busy while the next rows load", () => {
        render(<Subject busy />);
        expect(screen.getByRole("table").closest("[aria-busy]")?.getAttribute("aria-busy")).toBe("true");
    });

    it("lets the keyboard reach the scroll box", () => {
        render(<Subject />);
        expect(screen.getByRole("region", { name: "Perusahaan" }).tabIndex).toBe(0);
    });
});

describe("DataTable pager of a paged list (ADR 0004)", () => {
    it("counts the rows of the page and pages with the keyboard", async () => {
        const user = userEvent.setup();
        const paged = pager({ hasPrevious: true, nextCursor: "next" });
        render(<Subject pager={paged} />);
        const nav = screen.getByRole("navigation", { name: "Halaman Perusahaan" });
        expect(nav.textContent).toContain("2 baris");
        within(nav).getByRole("button", { name: "Halaman Pertama" }).focus();
        await user.keyboard("{Enter}");
        expect(paged.onFirst).toHaveBeenCalledOnce();
        await user.tab();
        await user.keyboard("{Enter}");
        expect(paged.onNext).toHaveBeenCalledExactlyOnceWith("next");
    });

    it("disables each button that has nowhere to go", () => {
        render(<Subject pager={pager({ nextCursor: null })} />);
        expect(screen.getByRole<HTMLButtonElement>("button", { name: "Halaman Pertama" }).disabled).toBe(true);
        expect(screen.getByRole<HTMLButtonElement>("button", { name: "Berikutnya" }).disabled).toBe(true);
    });

    it("does not page twice while the next rows load", () => {
        render(<Subject busy pager={pager({ nextCursor: "next" })} />);
        expect(screen.getByRole<HTMLButtonElement>("button", { name: "Berikutnya" }).disabled).toBe(true);
    });

    it("keeps the way back when a later page is empty", () => {
        render(<Subject rows={[]} pager={pager({ hasPrevious: true })} />);
        screen.getByText("Belum ada Perusahaan");
        screen.getByRole("button", { name: "Halaman Pertama" });
    });
});
