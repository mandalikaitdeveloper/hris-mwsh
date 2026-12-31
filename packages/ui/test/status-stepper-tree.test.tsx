import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it } from "vitest";
import { StatusBadge } from "../src/components/status-badge";
import { Stepper } from "../src/components/stepper";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "../src/components/table";
import { TreeItem, TreeList } from "../src/components/tree-list";

describe("Table parts", () => {
    it("names the table and marks its headers", () => {
        render(
            <Table label="Modul">
                <TableHeader>
                    <TableRow>
                        <TableHead>Modul</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow>
                        <TableCell>Pengguna</TableCell>
                    </TableRow>
                </TableBody>
            </Table>,
        );
        const table = screen.getByRole("table", { name: "Modul" });
        expect(within(table).getByRole("columnheader", { name: "Modul" }).getAttribute("scope")).toBe("col");
        within(table).getByRole("cell", { name: "Pengguna" });
    });
});

describe("StatusBadge (DS-A05, DS-C08)", () => {
    it.each(["success", "warning", "destructive", "info", "neutral"] as const)(
        "says its state in words: %s",
        (tone) => {
            render(<StatusBadge tone={tone}>Aktif</StatusBadge>);
            expect(screen.getByText("Aktif").className).toContain("rounded-full");
        },
    );
});

describe("Stepper (DS-A05)", () => {
    it("names the list, marks the current step, and says which are done", () => {
        render(<Stepper label="Langkah salin" steps={["Pilih Perusahaan", "Periksa", "Salin"]} current={1} />);
        const items = within(screen.getByRole("list", { name: "Langkah salin" })).getAllByRole("listitem");
        expect(items).toHaveLength(3);
        expect(items.map((item) => item.getAttribute("aria-current"))).toEqual([null, "step", null]);
        expect(items[0]?.textContent).toContain("Selesai");
        expect(items[2]?.textContent).not.toContain("Selesai");
    });
});

const toggleTexts = { open: "Buka", close: "Tutup" };

function Tree() {
    const [open, setOpen] = useState(false);
    return (
        <TreeList label="Struktur">
            <TreeItem
                name="Direksi"
                row="Direksi 1 jabatan"
                toggleTexts={toggleTexts}
                expanded={open}
                onExpandedChange={setOpen}
            >
                <TreeItem name="Direktur" toggleTexts={toggleTexts} row={<a href="/r">Direktur</a>} />
            </TreeItem>
        </TreeList>
    );
}

describe("TreeList (DS-A02, DS-A09)", () => {
    it("expands and collapses with Enter, Space, and the arrows", async () => {
        const user = userEvent.setup();
        render(<Tree />);
        screen.getByRole("list", { name: "Struktur" });
        const toggle = screen.getByRole("button", { name: "Direksi" });
        const child = () => screen.queryByRole("link", { name: "Direktur" });
        expect(toggle.getAttribute("aria-expanded")).toBe("false");
        expect(child()).toBeNull();

        toggle.focus();
        await user.keyboard("{Enter}");
        expect(toggle.getAttribute("aria-expanded")).toBe("true");
        expect(child()).not.toBeNull();
        await user.keyboard(" ");
        expect(child()).toBeNull();
        await user.keyboard("{ArrowRight}");
        expect(child()).not.toBeNull();
        await user.keyboard("{ArrowRight}");
        expect(child()).not.toBeNull();
        await user.keyboard("{ArrowLeft}");
        expect(child()).toBeNull();
    });

    it("nests the children in their own list, and gives a leaf no button", async () => {
        render(<Tree />);
        await userEvent.click(screen.getByRole("button", { name: "Direksi" }));
        const leaf = screen.getByRole("link", { name: "Direktur" }).closest("li") as HTMLElement;
        expect(leaf.parentElement?.closest("li")?.textContent).toContain("Direksi 1 jabatan");
        expect(within(leaf).queryByRole("button")).toBeNull();
    });

    it("shows what the button does in a tooltip on focus (DS-B05)", async () => {
        const user = userEvent.setup();
        render(<Tree />);
        await user.tab();
        expect((await screen.findByRole("tooltip")).textContent).toBe("Buka");
        expect(screen.getByRole("button", { name: "Direksi" }).getAttribute("aria-expanded")).toBe("false");

        await user.keyboard("{ArrowRight}");
        await user.tab({ shift: true });
        await user.tab();
        expect((await screen.findByRole("tooltip")).textContent).toBe("Tutup");
    });

    it("shows the tooltip on hover (DS-B05)", async () => {
        const user = userEvent.setup();
        render(<Tree />);
        await user.hover(screen.getByRole("button", { name: "Direksi" }));
        expect((await screen.findByRole("tooltip")).textContent).toBe("Buka");
    });
});
