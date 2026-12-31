import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { KeyRound, User, WifiOff } from "lucide-react";
import { useForm } from "react-hook-form";
import { describe, expect, it } from "vitest";
import { Alert } from "../src/components/alert";
import { AlertDialog } from "../src/components/alert-dialog";
import { Button } from "../src/components/button";
import { CodeField } from "../src/components/code-field";
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "../src/components/dropdown-menu";
import { FormAlert } from "../src/components/form-alert";
import { IconTitle } from "../src/components/icon-title";
import { offlineIcon } from "../src/components/offline-icon";
import { PasswordField } from "../src/components/password-field";
import { SearchChoice } from "../src/components/search-choice";
import { TextField } from "../src/components/text-field";

/** Every icon of an element: each one is beside a text or a name, so each one is hidden (DS-N06). */
const icons = (root: Element) =>
    [...root.querySelectorAll("svg")].map((svg) => {
        expect(svg.getAttribute("aria-hidden")).toBe("true");
        return /lucide-([a-z-]+)/.exec(svg.getAttribute("class") ?? "")?.[1];
    });

function Fields() {
    const { control } = useForm({ defaultValues: { name: "", password: "", code: "" } });
    return (
        <>
            <TextField control={control} name="name" label="Nama" icon={User} />
            <PasswordField control={control} name="password" label="Kata Sandi" autoComplete="current-password" />
            <CodeField control={control} name="code" label="Kode" icon={KeyRound} />
        </>
    );
}

describe("field icons (DS-N06)", () => {
    it("is hidden, takes no click, and leaves the name of the field alone", () => {
        render(<Fields />);
        for (const [label, name] of [
            ["Nama", "user"],
            ["Kode", "key-round"],
        ] as const) {
            const box = screen.getByLabelText(label).parentElement as HTMLElement;
            expect(icons(box)).toEqual([name]);
            expect(box.querySelector("svg")?.getAttribute("class")).toContain("pointer-events-none");
        }
    });

    it("gives the password an eye button with a tooltip, and another eye when shown", async () => {
        const user = userEvent.setup();
        render(<Fields />);
        const show = screen.getByRole("button", { name: "Tampilkan kata sandi" });
        expect(show.textContent).toBe("");
        expect(icons(show)).toEqual(["eye"]);
        show.focus();
        expect((await screen.findByRole("tooltip")).textContent).toBe("Tampilkan kata sandi");
        await user.keyboard("{Enter}");
        expect(icons(screen.getByRole("button", { name: "Sembunyikan kata sandi" }))).toEqual(["eye-off"]);
    });
});

describe("Alert icons", () => {
    it.each([
        ["error", "alert", "circle-exclamation-point"],
        ["info", "status", "info"],
        ["success", "status", "circle-check"],
    ] as const)("the tone %s has the role %s and its icon", (tone, role, name) => {
        render(<Alert tone={tone}>Pesan</Alert>);
        expect(icons(screen.getByRole(role))).toEqual([name]);
        expect(screen.getByRole(role).textContent).toBe("Pesan");
    });

    it("takes another icon, and FormAlert has one too", () => {
        render(
            <>
                <Alert tone="info" icon={WifiOff}>
                    Tidak ada koneksi
                </Alert>
                <FormAlert>Gagal</FormAlert>
            </>,
        );
        expect(icons(screen.getByRole("status"))).toEqual(["wifi-off"]);
        expect(icons(screen.getByRole("alert"))).toEqual(["circle-exclamation-point"]);
    });

    it("shows the icon of a lost network in a form, from the error or from the form error", () => {
        render(<FormAlert icon={offlineIcon({ type: "no_connection" })}>Gagal</FormAlert>);
        expect(icons(screen.getByRole("alert"))).toEqual(["wifi-off"]);
        expect(offlineIcon({ code: "no_connection" })).toBe(WifiOff);
        expect(offlineIcon({ type: "no_connection" })).toBe(WifiOff);
        expect(offlineIcon({ code: "internal" })).toBeUndefined();
        expect(offlineIcon(undefined)).toBeUndefined();
    });
});

describe("icons of titles, menus, and choices", () => {
    it("IconTitle keeps the heading of the caller", () => {
        render(
            <IconTitle icon={KeyRound}>
                <h2>Kode Cadangan</h2>
            </IconTitle>,
        );
        const heading = screen.getByRole("heading", { level: 2, name: "Kode Cadangan" });
        expect(icons(heading.closest("div.flex") as HTMLElement)).toEqual(["key-round"]);
    });

    it("AlertDialog takes an icon beside its title", () => {
        render(
            <AlertDialog
                open
                onOpenChange={() => {}}
                icon={KeyRound}
                title="Judul"
                description="Isi"
                secondary={<Button>Batal</Button>}
                primary={<Button>Ya</Button>}
            />,
        );
        expect(icons(screen.getByRole("alertdialog", { name: "Judul" }))).toEqual(["key-round"]);
    });

    it("a menu item puts the icon before its text, also as a link", () => {
        render(
            <DropdownMenu open>
                <DropdownMenuTrigger>Akun</DropdownMenuTrigger>
                <DropdownMenuContent>
                    <DropdownMenuItem icon={KeyRound}>Kode Cadangan</DropdownMenuItem>
                    <DropdownMenuItem icon={User} asChild>
                        <a href="/profil">Profil</a>
                    </DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>,
        );
        expect(icons(screen.getByRole("menuitem", { name: "Kode Cadangan" }))).toEqual(["key-round"]);
        const link = screen.getByRole("menuitem", { name: "Profil" });
        expect(link.getAttribute("href")).toBe("/profil");
        expect(icons(link)).toEqual(["user"]);
    });

    it("a choice shows the icon of an option, and its name stays the label", async () => {
        const user = userEvent.setup();
        render(
            <SearchChoice
                label="Perusahaan"
                searchLabel="Cari perusahaan"
                emptyText="Perusahaan tidak ditemukan"
                value="a"
                onChange={() => {}}
                options={[
                    { value: "a", label: "PT Contoh Satu", icon: User },
                    { value: "b", label: "PT Contoh Dua" },
                ]}
                pinned={{ value: "group", label: "Grup", icon: KeyRound }}
            />,
        );
        await user.click(screen.getByRole("button", { name: "Perusahaan: PT Contoh Satu" }));
        expect(icons(screen.getByRole("option", { name: "Grup" }))).toEqual(["key-round"]);
        expect(icons(screen.getByRole("option", { name: "PT Contoh Satu" }))).toEqual(["user", "check"]);
        expect(icons(screen.getByRole("option", { name: "PT Contoh Dua" }))).toEqual([]);
    });
});
