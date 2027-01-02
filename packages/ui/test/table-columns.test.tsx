import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderToString } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { columnHelper, type Columns, DataTable } from "../src/components/data-table";
import { arrange, emptyLayout, movedTo, parseLayout, placedAt } from "../src/components/table-columns";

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

const Subject = ({ name = "orang", shown = columns }: { name?: string; shown?: Columns<Row> }) => (
    <DataTable
        name={name}
        label="Pengguna"
        columns={shown}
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
            expect(screen.queryByRole("button", { name: `Seret: ${name}` })).toBeNull();
        }
        expect(screen.queryByText("Detail", { selector: "[role=dialog] *" })).toBeNull();
    });

    it("has a handle, a checkbox, and nothing else per column", async () => {
        render(<Subject />);
        await open();
        const row = screen.getByRole("checkbox", { name: "Jabatan" }).closest("li") as HTMLElement;
        expect(within(row).getAllByRole("button")).toEqual([button("Seret: Jabatan")]);
    });

    it("closes with Escape and gives the focus back", async () => {
        render(<Subject />);
        const user = await open();
        await user.keyboard("{Escape}");
        await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
        expect(document.activeElement).toBe(button("Kolom"));
    });
});

/** Chooses one action in the menu of a header. */
async function choose(name: string, action: string) {
    const user = userEvent.setup();
    await user.click(button(`Atur pin: ${name}`));
    const menu = screen.getByRole("dialog", { name: `Pin kolom ${name}` });
    await user.click(within(menu).getByRole("button", { name: action }));
}

describe("pin in the header (AC3, BR3)", () => {
    it("pins a column to a side, changes the side, and takes the pin off", async () => {
        render(<Subject />);
        await choose("Kota", "Pin Kiri");
        expect(heads()).toEqual(["Kode", "Nama", "Kota", "Jabatan", "Status Akses", "Detail"]);
        expect(screen.queryByRole("dialog")).toBeNull();
        expect(document.activeElement).toBe(button("Atur pin: Kota"));
        await choose("Jabatan", "Pin Kanan");
        expect(heads()).toEqual(["Kode", "Nama", "Kota", "Status Akses", "Jabatan", "Detail"]);
        expect(stored()).toMatchObject({ left: ["city"], right: ["role"] });
        await choose("Kota", "Pin Kanan");
        expect(stored()).toMatchObject({ left: [], right: ["role", "city"] });
        await choose("Kota", "Lepas Pin");
        expect(stored()).toMatchObject({ right: ["role"] });
    });

    it("says which choice is active", async () => {
        render(<Subject />);
        await choose("Kota", "Pin Kiri");
        await userEvent.click(button("Atur pin: Kota"));
        expect(button("Pin Kiri").getAttribute("aria-pressed")).toBe("true");
        expect(button("Lepas Pin").getAttribute("aria-pressed")).toBe("false");
    });

    it("gives no pin to the identifier, the columns before it, and Detail", () => {
        render(<Subject />);
        expect(screen.getAllByRole("button", { name: /^Atur pin/ })).toHaveLength(3);
        for (const name of ["Kode", "Nama", "Detail"])
            expect(screen.queryByRole("button", { name: `Atur pin: ${name}` })).toBeNull();
    });

    it("moves a column one place, and stops at the ends of its side", async () => {
        render(<Subject />);
        await choose("Jabatan", "Geser Kanan");
        expect(heads()).toEqual(["Kode", "Nama", "Status Akses", "Jabatan", "Kota", "Detail"]);
        await choose("Kota", "Geser Kiri");
        expect(heads()).toEqual(["Kode", "Nama", "Status Akses", "Kota", "Jabatan", "Detail"]);
        await userEvent.click(button("Atur pin: Jabatan"));
        expect(button("Geser Kanan").getAttribute("aria-disabled")).toBe("true");
        expect(button("Geser Kiri").getAttribute("aria-disabled")).toBe("false");
    });

    it("goes back to the first order and takes all pins off with the reset", async () => {
        render(<Subject />);
        await choose("Jabatan", "Geser Kanan");
        await choose("Kota", "Pin Kiri");
        const user = await open();
        await user.click(button("Reset ke Default"));
        expect(heads()).toEqual(["Kode", "Nama", "Jabatan", "Status Akses", "Kota", "Detail"]);
        const panel = screen.getByRole("list", { name: "Kolom" });
        expect(within(panel).getAllByRole("listitem")[2]?.textContent).toContain("Jabatan");
        expect(stored()).toBeNull();
    });

    it("refuses a pin that leaves less than 200 px of a table that scrolls", async () => {
        const width = vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockImplementation(function (
            this: HTMLElement,
        ) {
            return this.tagName === "TABLE" ? 1000 : 150;
        });
        const box = vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockReturnValue(750);
        render(<Subject />);
        // Kode, Nama, and Detail take 450 px. One pin leaves 150 px.
        await choose("Kota", "Pin Kiri");
        screen.getByText("Ruang tabel tidak cukup. Lebarkan jendela atau lepas pin lain.");
        expect(stored()).toBeNull();
        box.mockReturnValue(800);
        await choose("Kota", "Pin Kiri");
        expect(screen.queryByText(/Ruang tabel/)).toBeNull();
        expect(stored()).toMatchObject({ left: ["city"] });
        // A table that fits needs no room for a pin.
        box.mockReturnValue(1000);
        await choose("Jabatan", "Pin Kiri");
        await choose("Status Akses", "Pin Kiri");
        expect(stored()).toMatchObject({ left: ["city", "role", "access"] });
        width.mockRestore();
        box.mockRestore();
    });
});

describe("drag of a header (AC3, BR3)", () => {
    const head = (name: string) => screen.getByRole("columnheader", { name });
    const drag = (from: string, to: string) => {
        const dataTransfer = { setData: () => {} };
        fireEvent.dragStart(head(from), { dataTransfer });
        fireEvent.dragOver(head(to), { dataTransfer });
        const line = head(to).dataset.drop;
        fireEvent.drop(head(to), { dataTransfer });
        fireEvent.dragEnd(head(from), { dataTransfer });
        expect(head(to).dataset.drop).toBeUndefined();
        return line;
    };

    it("puts the column on the place of the other one, and shows where", () => {
        render(<Subject />);
        expect(drag("Jabatan", "Kota")).toBe("right");
        expect(heads()).toEqual(["Kode", "Nama", "Status Akses", "Kota", "Jabatan", "Detail"]);
        expect(drag("Jabatan", "Status Akses")).toBe("left");
        expect(heads()).toEqual(["Kode", "Nama", "Jabatan", "Status Akses", "Kota", "Detail"]);
    });

    it("pins at the fixed columns, and takes the side of the place", () => {
        render(<Subject />);
        expect(drag("Kota", "Nama")).toBe("right");
        expect(stored()).toMatchObject({ left: ["city"], right: [] });
        expect(drag("Jabatan", "Detail")).toBe("left");
        expect(stored()).toMatchObject({ left: ["city"], right: ["role"] });
        drag("Kota", "Status Akses");
        expect(stored()).toMatchObject({ left: [], right: ["role"] });
    });

    /** Gives each header 100 px, from left to right, and records the slides of the contents. */
    function lay() {
        const slides: Record<string, string[]> = {};
        vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
            const cell = this.closest("th");
            const left = cell ? [...(cell.parentElement?.children ?? [])].indexOf(cell) * 100 : 0;
            return new DOMRect(left, 0, 100, 20);
        });
        HTMLElement.prototype.animate = function (this: HTMLElement, frames) {
            const cell = this.closest("th");
            if (cell) slides[cell.textContent ?? ""] = (frames as Keyframe[]).map((frame) => String(frame.transform));
            return { cancel: () => {} } as Animation;
        };
        return slides;
    }
    afterEach(() => {
        vi.restoreAllMocks();
        Reflect.deleteProperty(HTMLElement.prototype, "animate");
    });

    it("makes room for the column while it is over another one", () => {
        const slides = lay();
        render(<Subject />);
        const dataTransfer = { setData: () => {} };
        fireEvent.dragStart(head("Jabatan"), { dataTransfer });
        fireEvent.dragOver(head("Kota"), { dataTransfer });
        const to = (x: number) => ["translateX(0px)", `translateX(${x}px)`];
        expect(slides).toEqual({ Jabatan: to(200), "Status Akses": to(-100), Kota: to(-100) });
        expect(stored()).toBeNull();
    });

    it("shows the drop line beside the fixed columns when the header is behind them", () => {
        lay();
        render(<Subject />);
        const behind = head("Jabatan");
        behind.getBoundingClientRect = () => new DOMRect(150, 0, 100, 20);
        const dataTransfer = { setData: () => {} };
        fireEvent.dragStart(head("Kota"), { dataTransfer });
        fireEvent.dragOver(behind, { dataTransfer });
        expect(behind.dataset.drop).toBeUndefined();
        expect(head("Nama").dataset.drop).toBe("right");
        fireEvent.dragEnd(head("Kota"), { dataTransfer });
        expect(head("Nama").dataset.drop).toBeUndefined();
    });

    it("never moves a fixed column", () => {
        render(<Subject />);
        expect(head("Nama").getAttribute("draggable")).toBe("false");
        expect(drag("Nama", "Kota")).toBeUndefined();
        expect(stored()).toBeNull();
    });
});

describe("more columns than room", () => {
    const rail = () => document.querySelector<HTMLElement>("[data-rail]");
    const box = () => screen.getByRole("region", { name: "Pengguna" });
    const cell = (text: string) => screen.getByText(text).closest("td") as HTMLElement;
    /** Kode and Nama take 300 px at the left, and Detail 150 px at the right. */
    function room(width: number) {
        vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockImplementation(function (this: HTMLElement) {
            if (this.tagName === "TABLE") return 1000;
            return this.role === "region" ? width + 8 : 150; // 8 px for the bar of the rows
        });
        vi.spyOn(HTMLElement.prototype, "clientWidth", "get").mockReturnValue(width);
        vi.spyOn(HTMLElement.prototype, "scrollTo").mockImplementation(function (this: HTMLElement, to) {
            this.scrollLeft = (to as ScrollToOptions).left ?? 0;
            fireEvent.scroll(this);
        } as typeof HTMLElement.prototype.scrollTo);
        HTMLElement.prototype.setPointerCapture ??= () => {};
        render(<Subject />);
    }
    afterEach(() => vi.restoreAllMocks());

    it("shows no bar when all columns fit", () => {
        room(1000);
        expect(rail()).toBeNull();
    });

    it("has a bar in the frame of the table, between the fixed columns", () => {
        room(800);
        expect([rail()?.style.marginLeft, rail()?.style.marginRight]).toEqual(["300px", "158px"]);
        expect(rail()?.parentElement).toBe(box().parentElement);
        // A focused header never stops behind a fixed column.
        expect(box().style.scrollPaddingLeft).toBe("300px");
    });

    it("scrolls with the buttons and the keys of the bar", () => {
        room(800);
        const bar = screen.getByRole("scrollbar", { name: "Gulir kolom" });
        expect(bar.getAttribute("aria-valuemax")).toBe("200");
        fireEvent.click(button("Gulir ke kanan"));
        expect(bar.getAttribute("aria-valuenow")).toBe("160");
        fireEvent.keyDown(bar, { key: "End" });
        expect(box().scrollLeft).toBe(200);
        fireEvent.keyDown(bar, { key: "ArrowLeft" });
        expect(box().scrollLeft).toBe(120);
        fireEvent.keyDown(bar, { key: "Home" });
        expect(box().scrollLeft).toBe(0);
    });

    it("scrolls when the mouse pulls a cell that is not fixed", () => {
        room(800);
        const pull = (from: HTMLElement, x: number, y = 0, pointerType = "mouse") => {
            const at = { pointerId: 1, pointerType, button: 0 };
            fireEvent.pointerDown(from, { ...at, clientX: 300, clientY: 0 });
            fireEvent.pointerMove(from, { ...at, clientX: 300 + x, clientY: y });
            const panning = box().dataset.panning !== undefined;
            fireEvent.pointerUp(from, at);
            expect(box().dataset.panning).toBeUndefined();
            return panning;
        };
        expect(pull(cell("Jakarta"), -90)).toBe(true);
        expect(box().scrollLeft).toBe(90);
        expect(pull(cell("Jakarta"), -3)).toBe(false); // a click
        expect(pull(cell("Jakarta"), -8, 40)).toBe(false); // down the rows
        expect(pull(cell("Budi"), -90)).toBe(false); // fixed
        expect(pull(cell("Jakarta"), -90, 0, "touch")).toBe(false); // the browser does it
        expect(box().scrollLeft).toBe(90);
    });
});

describe("a column with two values", () => {
    it("gives both ids to the reports", () => {
        const both = columns.map((item) =>
            item.id === "name" || ("accessorKey" in item && item.accessorKey === "name")
                ? { ...item, meta: { identifier: true, reports: ["code", "name"] } }
                : item,
        );
        render(<Subject shown={both.slice(1)} />);
        expect(screen.getByTestId("reports").textContent).toBe("code,name,role,access,city");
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

    it("places a column at a side, beside another one, or back", () => {
        const start = { ...emptyLayout, order: ids };
        const pinned = placedAt(start, ids, "city", "left");
        expect(pinned).toMatchObject({ order: ids, left: ["city"] });
        expect(placedAt(pinned, ids, "city", undefined)).toEqual(start);
        expect(placedAt(pinned, ids, "role", "left", "city")).toMatchObject({
            order: ["role", "city", "access"],
            left: ["city", "role"],
        });
    });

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
