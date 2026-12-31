import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { AlertDialog } from "../src/components/alert-dialog";
import { Button } from "../src/components/button";
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "../src/components/dropdown-menu";
import { SearchChoice } from "../src/components/search-choice";
import { Sheet } from "../src/components/sheet";
import { Toaster } from "../src/components/toaster";

function Dialog({ initialFocus, onPrimary = () => {} }: { initialFocus?: "primary"; onPrimary?: () => void }) {
    const [open, setOpen] = useState(false);
    return (
        <>
            <Button onClick={() => setOpen(true)}>Buka</Button>
            <AlertDialog
                open={open}
                onOpenChange={setOpen}
                title="Anda akan keluar dalam 2 menit"
                description="Pilih Tetap Masuk agar isian Anda tidak hilang."
                secondary={<Button variant="outline">Keluar</Button>}
                primary={<Button onClick={onPrimary}>Tetap Masuk</Button>}
                initialFocus={initialFocus}
            />
        </>
    );
}

describe("AlertDialog (DS-A02, DS-A07)", () => {
    it("has a name and a description, keeps the focus inside, and Escape returns it", async () => {
        const user = userEvent.setup();
        render(<Dialog />);
        const opener = screen.getByRole("button", { name: "Buka" });
        opener.focus();
        await user.keyboard("{Enter}");

        const dialog = screen.getByRole("alertdialog", { name: "Anda akan keluar dalam 2 menit" });
        expect(document.getElementById(dialog.getAttribute("aria-describedby") ?? "")?.textContent).toBe(
            "Pilih Tetap Masuk agar isian Anda tidak hilang.",
        );
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "Keluar" }));
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "Tetap Masuk" }));
        await user.tab();
        expect(dialog.contains(document.activeElement)).toBe(true);

        await user.keyboard("{Escape}");
        expect(screen.queryByRole("alertdialog")).toBeNull();
        await waitFor(() => expect(document.activeElement).toBe(opener));
    });

    it("can start on the primary action, and Enter runs it and closes", async () => {
        const user = userEvent.setup();
        const onPrimary = vi.fn();
        render(<Dialog initialFocus="primary" onPrimary={onPrimary} />);
        await user.click(screen.getByRole("button", { name: "Buka" }));
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "Tetap Masuk" }));
        await user.keyboard("{Enter}");
        expect(onPrimary).toHaveBeenCalledOnce();
        expect(screen.queryByRole("alertdialog")).toBeNull();
    });
});

function Side() {
    const [open, setOpen] = useState(false);
    return (
        <>
            <Button onClick={() => setOpen(true)}>Menu</Button>
            <Sheet open={open} onOpenChange={setOpen} title="Navigasi" titleSrOnly>
                <a href="/">Beranda</a>
            </Sheet>
        </>
    );
}

describe("Sheet (DS-L03, DS-A04)", () => {
    it("has a title, closes with Escape and with Tutup, and returns the focus", async () => {
        const user = userEvent.setup();
        render(<Side />);
        const opener = screen.getByRole("button", { name: "Menu" });
        await user.click(opener);
        expect(screen.getByRole("dialog", { name: "Navigasi" })).toBeTruthy();
        await user.keyboard("{Escape}");
        expect(screen.queryByRole("dialog")).toBeNull();
        await waitFor(() => expect(document.activeElement).toBe(opener));

        await user.click(opener);
        await user.click(screen.getByRole("button", { name: "Tutup" }));
        expect(screen.queryByRole("dialog")).toBeNull();
    });
});

const companies = [
    { value: "c1", label: "PT Contoh Satu" },
    { value: "c2", label: "PT Contoh Dua" },
];

function Switcher({
    onChange,
    options = companies,
    group = true,
}: Partial<Parameters<typeof SearchChoice>[0]> & { group?: boolean }) {
    return (
        <SearchChoice
            label="Perusahaan"
            searchLabel="Cari Perusahaan"
            emptyText="Tidak ada yang cocok"
            value="c1"
            onChange={onChange ?? (() => {})}
            options={options}
            pinned={group ? { value: "group", label: "Grup" } : undefined}
        />
    );
}

const active = () => {
    const input = screen.getByRole("combobox", { name: "Cari Perusahaan" });
    return document.getElementById(input.getAttribute("aria-activedescendant") ?? "")?.textContent;
};

describe("SearchChoice (DS-A09, DS-HR02)", () => {
    it("works with arrows, Enter, and Escape, and the focus returns", async () => {
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(<Switcher onChange={onChange} />);
        const trigger = screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" });
        trigger.focus();
        await user.keyboard("{Enter}");

        expect(document.activeElement).toBe(screen.getByRole("combobox", { name: "Cari Perusahaan" }));
        expect(screen.getAllByRole("option").map((o) => o.textContent)).toEqual([
            "Grup",
            "PT Contoh Satu",
            "PT Contoh Dua",
        ]);
        expect(screen.getByRole("option", { name: "PT Contoh Satu" }).getAttribute("aria-selected")).toBe("true");
        expect(active()).toBe("PT Contoh Satu");

        await user.keyboard("{ArrowDown}");
        expect(active()).toBe("PT Contoh Dua");
        await user.keyboard("{ArrowDown}");
        expect(active()).toBe("Grup");
        await user.keyboard("{ArrowUp}{Enter}");
        expect(onChange).toHaveBeenCalledExactlyOnceWith("c2");
        expect(screen.queryByRole("listbox")).toBeNull();
        await waitFor(() => expect(document.activeElement).toBe(trigger));

        await user.keyboard("{Enter}");
        await user.keyboard("{Escape}");
        expect(screen.queryByRole("listbox")).toBeNull();
        await waitFor(() => expect(document.activeElement).toBe(trigger));
        expect(onChange).toHaveBeenCalledOnce();
    });

    it("stays closed on an arrow key outside a form: the trigger is a button, not a combobox", async () => {
        const user = userEvent.setup();
        render(<Switcher />);
        screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" }).focus();
        await user.keyboard("{ArrowDown}{ArrowUp}");
        expect(screen.queryByRole("listbox")).toBeNull();
    });

    it("shows what the search field is for: the name as placeholder and an icon", async () => {
        render(<Switcher />);
        await userEvent.click(screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" }));
        const search = screen.getByRole<HTMLInputElement>("combobox", { name: "Cari Perusahaan" });
        expect(search.placeholder).toBe("Cari Perusahaan");
        expect(search.parentElement?.querySelector("svg.lucide-search")).not.toBeNull();
    });

    it("filters as the person types, keeps Grup, and says when nothing matches", async () => {
        const user = userEvent.setup();
        render(<Switcher />);
        await user.click(screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" }));
        await user.keyboard("dua");
        expect(screen.getAllByRole("option").map((o) => o.textContent)).toEqual(["Grup", "PT Contoh Dua"]);
        expect(active()).toBe("PT Contoh Dua");
        await user.keyboard("xyz");
        expect(screen.getByText("Tidak ada yang cocok")).toBeTruthy();
        expect(active()).toBe("Grup");
    });

    it("is plain text with one entry only", () => {
        render(<Switcher options={companies.slice(0, 1)} group={false} />);
        expect(screen.queryByRole("button")).toBeNull();
        expect(screen.getByText("PT Contoh Satu")).toBeTruthy();
    });
});

describe("DropdownMenu (DS-A02)", () => {
    it("opens and closes with the keyboard and returns the focus", async () => {
        const user = userEvent.setup();
        const onSelect = vi.fn();
        render(
            <DropdownMenu>
                <DropdownMenuTrigger asChild>
                    <Button>Akun</Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent>
                    <DropdownMenuItem>Kode Cadangan</DropdownMenuItem>
                    <DropdownMenuItem onSelect={onSelect}>Keluar</DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>,
        );
        const trigger = screen.getByRole("button", { name: "Akun" });
        trigger.focus();
        await user.keyboard("{Enter}{ArrowDown}{Enter}");
        expect(onSelect).toHaveBeenCalledOnce();
        await waitFor(() => expect(document.activeElement).toBe(trigger));
    });
});

describe("Toaster", () => {
    it("names its region in Indonesian (DS-A01)", async () => {
        render(<Toaster />);
        await screen.findByRole("region", { name: /^Notifikasi / });
    });
});

// Last: it stays open, and the cleanup of an open dialog moves the focus later.
describe("Sheet as a panel of a record (DS-F04, DS-F08)", () => {
    it("opens from the right with the line below its title as its description", () => {
        render(
            <Sheet open onOpenChange={() => {}} side="right" title="HR · Manager" description="PT Contoh Satu / HR">
                <Button>Hapus Jabatan</Button>
            </Sheet>,
        );
        const dialog = screen.getByRole("dialog", { name: "HR · Manager", description: "PT Contoh Satu / HR" });
        expect(dialog.getAttribute("data-side")).toBe("right");
    });
});
