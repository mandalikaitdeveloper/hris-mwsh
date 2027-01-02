import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { columnHelper, DataTable } from "./data-table";

type Row = { id: string; name: string };
const column = columnHelper<Row>();
const columns = column.columns([column.accessor("name", { header: "Nama", meta: { identifier: true } })]);
const rowsOf = (count: number) => Array.from({ length: count }, (_, i) => ({ id: `${i}`, name: `Lokasi ${i}` }));
const two = rowsOf(2);
const four = rowsOf(4);

/** happy-dom has no layout, so a test says when the observed row comes into view. */
const watched = new Map<object, { target: Element; callback: IntersectionObserverCallback }>();
class FakeObserver {
    constructor(private readonly callback: IntersectionObserverCallback) {}
    observe(target: Element) {
        watched.set(this, { target, callback: this.callback });
    }
    disconnect() {
        watched.delete(this);
    }
}
beforeEach(() => vi.stubGlobal("IntersectionObserver", FakeObserver));
afterEach(() => {
    watched.clear();
    vi.unstubAllGlobals();
});
const arrive = () =>
    act(() => {
        for (const { target, callback } of [...watched.values()])
            callback(
                [{ target, isIntersecting: true } as IntersectionObserverEntry], // reason: the two fields that count
                {} as IntersectionObserver, // reason: not read
            );
    });

const text = {
    loaded: (count: string) => `${count} Lokasi dimuat`,
    loading: "Memuat...",
    more: "Muat Lagi",
    failed: "Lokasi berikutnya tidak dapat dimuat.",
};
type State = {
    hasMore?: boolean;
    loading?: boolean;
    failed?: boolean;
    busy?: boolean;
    rows?: Row[] | undefined;
    detail?: boolean;
};
const onMore = vi.fn();
const table = ({ hasMore = true, loading = false, failed = false, busy, rows = two, detail = true }: State) => (
    <DataTable
        name="lokasi"
        label="Lokasi"
        columns={columns}
        rows={rows}
        busy={busy}
        getRowId={(row) => row.id}
        nameOf={(row) => row.name}
        empty="Belum ada Lokasi"
        sort="name"
        onSort={() => {}}
        onReload={() => {}}
        detail={detail ? { onOpen: () => {} } : undefined}
        feed={{ count: rows.length, hasMore, loading, failed, onMore, text }}
    />
);
beforeEach(() => onMore.mockReset());
const button = () => screen.queryByRole("button", { name: "Muat Lagi" });

describe("DataTable, the infinite form (FD04, ADR 0004)", () => {
    it("has no total, no page numbers, and no checkbox, and says how many rows are loaded", () => {
        render(table({}));
        screen.getByRole("heading", { name: "Lokasi" });
        expect(screen.queryByRole("navigation")).toBeNull();
        expect(screen.queryByRole("checkbox")).toBeNull();
        expect(screen.getByText("2 Lokasi dimuat").getAttribute("aria-live")).toBe("polite");
    });

    it("loads one page when the last row comes into view", async () => {
        render(table({}));
        expect([...watched.values()].map(({ target }) => target.textContent)).toEqual(["Lokasi 1"]);
        await arrive();
        await arrive();
        expect(onMore).toHaveBeenCalledOnce();
    });

    it("loads no page while one loads, and says so", async () => {
        render(table({ loading: true }));
        screen.getByText("Memuat...");
        await arrive();
        await userEvent.click(button() as HTMLElement);
        expect(onMore).not.toHaveBeenCalled();
    });

    it("loads the next page when the first one does not fill the screen", async () => {
        const view = render(table({}));
        await arrive();
        view.rerender(table({ loading: true }));
        view.rerender(table({ rows: four }));
        expect([...watched.values()].map(({ target }) => target.textContent)).toEqual(["Lokasi 3"]);
        await arrive();
        expect(onMore).toHaveBeenCalledTimes(2);
    });

    it("keeps the rows after a failed page, and loads nothing before Coba Lagi", async () => {
        render(table({ failed: true }));
        expect(screen.getByRole("alert").textContent).toContain("Lokasi berikutnya tidak dapat dimuat.");
        expect(screen.getAllByRole("row")).toHaveLength(3);
        await arrive();
        expect(onMore).not.toHaveBeenCalled();
        await userEvent.click(screen.getByRole("button", { name: "Coba Lagi" }));
        expect(onMore).toHaveBeenCalledOnce();
        // The message goes away with the retry, so the focus moves first (DS-A07).
        expect(document.activeElement).toBe(button());
    });

    it("shows the loading and not the old failure while a retry runs", () => {
        render(table({ failed: true, loading: true }));
        expect(screen.queryByRole("alert")).toBeNull();
        screen.getByText("Memuat...");
    });

    it("has Muat Lagi for the keyboard", async () => {
        render(table({}));
        (button() as HTMLElement).focus();
        await userEvent.keyboard("{Enter}");
        expect(onMore).toHaveBeenCalledOnce();
    });

    it("does not load from old rows that a new filter replaces", async () => {
        render(table({ busy: true }));
        await arrive();
        expect(onMore).not.toHaveBeenCalled();
    });

    it("ends without a button and without an observer, and keeps the focus in the list", async () => {
        const view = render(table({}));
        await userEvent.click(button() as HTMLElement);
        view.rerender(table({ hasMore: false, rows: four }));
        expect(button()).toBeNull();
        expect(watched.size).toBe(0);
        expect(document.activeElement).toBe(screen.getByText("4 Lokasi dimuat"));
    });

    it("has no Detail column while its records have no page (DS-G04)", () => {
        render(table({ detail: false }));
        expect(screen.getAllByRole("columnheader").map((cell) => cell.textContent)).toEqual(["Nama"]);
        expect(screen.getAllByRole("cell")).toHaveLength(2);
        expect(screen.queryByRole("button", { name: /^Buka detail/ })).toBeNull();
    });

    it("shows the empty text without a count", () => {
        render(table({ rows: [], hasMore: false }));
        screen.getByText("Belum ada Lokasi");
        expect(screen.queryByText(/dimuat/)).toBeNull();
    });
});
