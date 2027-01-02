import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderToString } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { columnHelper, DataTable } from "../src/components/data-table";
import { arrange, emptyLayout, movedTo, parseLayout } from "../src/components/table-columns";

type Row = { id: string; code: string; name: string; role: string; access: string; city: string };
const column = columnHelper<Row>();
const columns = column.columns([
    column.accessor("code", { header: "Kode" }),
    column.accessor("name", { header: "Nama", meta: { identifier: true } }),
    column.accessor("role", { header: "Jabatan" }),
    column.accessor("access", { header: "Status Akses" }),
    column.accessor("city", { header: "Kota" }),
]);
const rows: Row[] = [{ id: "a", code: "SATU", name: "Budi", role: "Staf", access: "Aktif", city: "Jakarta" }];
const KEY = "hris-table:orang";

const Subject = ({ name = "orang" }: { name?: string }) => (
    <DataTable
        name={name}
        label="Pengguna"
        columns={columns}
        rows={rows}
        total={1}
        getRowId={(row) => row.id}
        nameOf={(row) => row.name}
        sort="name"
        onSort={() => {}}
        onReload={() => {}}
        detail={{ onOpen: () => {} }}
        pager={{ page: 1, limit: 20, onPage: () => {}, onLimit: () => {} }}
        reports={(shown) => <p data-testid="reports">{shown.join(",")}</p>}
        empty="Kosong"
    />
);
const heads = () => screen.getAllByRole("columnheader").map((head) => head.textContent);
const stored = () => JSON.parse(localStorage.getItem(KEY) ?? "null") as unknown;
const button = (name: string) => screen.getByRole("button", { name });
async function open() {
    const user = userEvent.setup();
    await user.click(button("Kolom"));
    await screen.findByRole("dialog", { name: "Urutan & Visibilitas" });
    await screen.findByRole("button", { name: "Reset ke Default" }); // the panel loads when it opens
    return user;
}

beforeEach(() => localStorage.clear());

describe("column panel (AC3, AC4, BR3)", () => {
    it("hides a column, keeps the choice, and resets it", async () => {
        const { unmount } = render(<Subject />);
        const user = await open();
        await user.click(screen.getByRole("checkbox", { name: "Status Akses" }));
        expect(heads()).toEqual(["Kode", "Nama", "Jabatan", "Kota", "Detail"]);
        expect(screen.getByTestId("reports").textContent).toBe("code,name,role,city");

        unmount();
        render(<Subject />);
        expect(heads()).not.toContain("Status Akses");
        await open();
        await user.click(button("Reset ke Default"));
        expect(heads()).toEqual(["Kode", "Nama", "Jabatan", "Status Akses", "Kota", "Detail"]);
        expect(stored()).toBeNull();
    });

    it("never hides or moves the identifier and what stands before it", async () => {
        render(<Subject />);
        await open();
        for (const name of ["Kode", "Nama"]) {
            const box = screen.getByRole("checkbox", { name });
            expect(box.hasAttribute("disabled")).toBe(true);
            expect(box.getAttribute("aria-checked")).toBe("true");
            expect(screen.queryByRole("button", { name: `Naik: ${name}` })).toBeNull();
        }
        expect(screen.queryByText("Detail", { selector: "[role=dialog] *" })).toBeNull();
    });

    it("moves a column with Naik and Turun, and stops at the ends", async () => {
        render(<Subject />);
        const user = await open();
        expect(button("Naik: Jabatan").getAttribute("aria-disabled")).toBe("true");
        await user.click(button("Turun: Jabatan"));
        expect(heads()).toEqual(["Kode", "Nama", "Status Akses", "Jabatan", "Kota", "Detail"]);
        expect(document.activeElement).toBe(button("Turun: Jabatan"));
        await user.click(button("Turun: Jabatan"));
        expect(button("Turun: Jabatan").getAttribute("aria-disabled")).toBe("true");
        await user.click(button("Naik: Kota"));
        expect(heads()).toEqual(["Kode", "Nama", "Kota", "Status Akses", "Jabatan", "Detail"]);
    });

    it("pins a column to a side and takes the pin off", async () => {
        render(<Subject />);
        const user = await open();
        await user.click(button("Pin Kiri: Kota"));
        expect(heads()).toEqual(["Kode", "Nama", "Kota", "Jabatan", "Status Akses", "Detail"]);
        await user.click(button("Pin Kanan: Jabatan"));
        expect(heads()).toEqual(["Kode", "Nama", "Kota", "Status Akses", "Jabatan", "Detail"]);
        expect(stored()).toMatchObject({ left: ["city"], right: ["role"] });
        // The other side takes it over.
        await user.click(button("Pin Kanan: Kota"));
        expect(stored()).toMatchObject({ left: [], right: ["role", "city"] });
        await user.click(button("Lepas Pin: Kota"));
        expect(stored()).toMatchObject({ right: ["role"] });
    });

    it("refuses a pin that leaves less than 200 px", async () => {
        const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(150);
        const box = vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockReturnValue(600);
        render(<Subject />);
        const user = await open();
        // Nama and Detail take 300 px. One pin leaves 150 px.
        await user.click(button("Pin Kiri: Kota"));
        screen.getByText("Ruang tabel tidak cukup. Lepas pin lain dahulu.");
        expect(stored()).toBeNull();
        box.mockReturnValue(650);
        await user.click(button("Pin Kiri: Kota"));
        expect(screen.queryByText(/Ruang tabel/)).toBeNull();
        expect(stored()).toMatchObject({ left: ["city"] });
        width.mockRestore();
        box.mockRestore();
    });

    it("closes with Escape and gives the focus back", async () => {
        render(<Subject />);
        const user = await open();
        await user.keyboard("{Escape}");
        await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
        expect(document.activeElement).toBe(button("Kolom"));
    });
});

describe("saved choice (BR4, FS14)", () => {
    const save = (value: unknown, key = KEY) => localStorage.setItem(key, JSON.stringify(value));

    it("holds ids of columns only", async () => {
        render(<Subject />);
        const user = await open();
        await user.click(screen.getByRole("checkbox", { name: "Kota" }));
        expect(stored()).toEqual({ order: ["role", "access", "city"], hidden: ["city"], left: [], right: [] });
        expect(localStorage.length).toBe(1);
    });

    it("renders the same HTML on the server with and without a choice", () => {
        const plain = renderToString(<Subject />);
        save({ ...emptyLayout, hidden: ["city"] });
        expect(renderToString(<Subject />)).toBe(plain);
    });

    it("belongs to one table", () => {
        save({ ...emptyLayout, hidden: ["city"] });
        render(<Subject name="lain" />);
        expect(heads()).toContain("Kota");
    });

    it("follows another tab", () => {
        render(<Subject />);
        save({ ...emptyLayout, hidden: ["city"] });
        act(() => void window.dispatchEvent(new StorageEvent("storage", { key: KEY })));
        expect(heads()).not.toContain("Kota");
    });
});

describe("layout", () => {
    const ids = ["role", "access", "city"];

    it("ignores what it does not know and adds what is new", () => {
        for (const raw of [null, "", "{", "[]", "3", "null", '{"order":3,"hidden":{"a":1}}'])
            expect(parseLayout(raw, ids)).toEqual({ order: ids, hidden: [], left: [], right: [] });
        const raw = JSON.stringify({
            order: ["city", "gone", "city", "name", 4],
            hidden: ["gone", "role", "name"],
            left: ["city", "gone"],
            right: ["city", "access"],
        });
        expect(parseLayout(raw, ids)).toEqual({
            order: ["city", "role", "access"],
            hidden: ["role"],
            left: ["city"],
            right: ["access"],
        });
    });

    it("puts the pins at their sides and leaves the hidden ones out", () => {
        const layout = { order: ids, hidden: ["access"], left: ["city"], right: ["role"] };
        expect(arrange(ids, layout)).toEqual(["city", "access", "role"]);
        expect(arrange(ids, layout, true)).toEqual(["city", "role"]);
    });

    it("moves a column to the place of another one", () => {
        expect(movedTo(ids, "city", "role")).toEqual(["city", "role", "access"]);
        expect(movedTo(ids, "role", "city")).toEqual(["access", "city", "role"]);
        expect(movedTo(ids, "role", "gone")).toEqual(ids);
    });

    it("lists the panel rows within a named list", async () => {
        render(<Subject />);
        await open();
        const list = screen.getByRole("list", { name: "Kolom" });
        expect(within(list).getAllByRole("listitem")).toHaveLength(5);
    });
});
