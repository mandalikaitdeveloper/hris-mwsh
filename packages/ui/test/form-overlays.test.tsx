import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Building2, CirclePause } from "lucide-react";
import { type FormEvent, useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { Button } from "../src/components/button";
import { DiscardDialog } from "../src/components/discard-dialog";
import { FormDialog } from "../src/components/form-dialog";
import { FormSheet } from "../src/components/form-sheet";
import { Input } from "../src/components/input";
import { SubmitButton } from "../src/components/submit-button";

type Props = { busy?: boolean; onClose?: () => void; onSubmit?: (event: FormEvent) => void };

const PARTS = {
    sheet: { Part: FormSheet, role: "dialog", icon: Building2 },
    dialog: { Part: FormDialog, role: "alertdialog", icon: CirclePause },
} as const;

describe.each(["sheet", "dialog"] as const)("the form %s (DS-F04, DS-O06, DS-A07)", (kind) => {
    const { Part, role, icon } = PARTS[kind];

    function Opener({ busy = false, onClose = () => {}, onSubmit = (event) => event.preventDefault() }: Props) {
        const [open, setOpen] = useState(false);
        const close = () => {
            onClose();
            setOpen(false);
        };
        return (
            <>
                <Button onClick={() => setOpen(true)}>Buka</Button>
                {open && (
                    <Part
                        title="Tambah Contoh"
                        icon={icon}
                        description="Satu baris bantuan."
                        busy={busy}
                        onClose={close}
                        onSubmit={onSubmit}
                        footer={
                            <>
                                <Button onClick={close}>Batal</Button>
                                <Button type="submit">Simpan</Button>
                            </>
                        }
                    >
                        <Input aria-label="Nama" />
                    </Part>
                )}
            </>
        );
    }

    async function open(props: Props = {}) {
        const user = userEvent.setup();
        render(<Opener {...props} />);
        const opener = screen.getByRole("button", { name: "Buka" });
        await user.click(opener);
        return { user, opener, panel: screen.getByRole(role, { name: "Tambah Contoh" }) };
    }

    it("has a name and a description, and the focus starts on the first field", async () => {
        const { panel } = await open();
        const described = document.getElementById(panel.getAttribute("aria-describedby") ?? "");
        expect(described?.textContent).toBe("Satu baris bantuan.");
        await waitFor(() => expect(document.activeElement).toBe(screen.getByRole("textbox", { name: "Nama" })));
    });

    it("keeps the focus inside, and Escape closes it and returns the focus", async () => {
        const { user, opener, panel } = await open();
        for (let step = 0; step < 4; step++) {
            await user.tab();
            expect(panel.contains(document.activeElement)).toBe(true);
        }
        await user.keyboard("{Escape}");
        expect(screen.queryByRole(role)).toBeNull();
        await waitFor(() => expect(document.activeElement).toBe(opener));
    });

    it("does not close while the request runs", async () => {
        const onClose = vi.fn();
        const { user } = await open({ busy: true, onClose });
        await user.keyboard("{Escape}");
        expect(onClose).not.toHaveBeenCalled();
        expect(screen.getByRole(role)).toBeTruthy();
    });

    it("submits with Enter and stays open: the caller closes it after the answer", async () => {
        const onSubmit = vi.fn((event: FormEvent) => event.preventDefault());
        const { user } = await open({ onSubmit });
        await user.type(screen.getByRole("textbox", { name: "Nama" }), "PT A{Enter}");
        expect(onSubmit).toHaveBeenCalledOnce();
        expect(screen.getByRole(role)).toBeTruthy();
    });

    it("never writes a value into the address before the scripts run", async () => {
        const { panel } = await open();
        const form = panel.querySelector("form");
        expect(form?.getAttribute("method")).toBe("post");
        expect(form?.noValidate).toBe(true);
    });
});

describe("DiscardDialog (DS-O05)", () => {
    function setup() {
        const onCancel = vi.fn();
        const onDiscard = vi.fn();
        render(<DiscardDialog open onCancel={onCancel} onDiscard={onDiscard} />);
        screen.getByRole("alertdialog", { name: "Buang perubahan?" });
        screen.getByText("Perubahan yang belum disimpan akan hilang.");
        return { onCancel, onDiscard, user: userEvent.setup() };
    }

    it("starts on Batal, and Batal and Escape keep the draft", async () => {
        const { user, onCancel, onDiscard } = setup();
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "Batal" }));
        await user.click(screen.getByRole("button", { name: "Batal" }));
        await user.keyboard("{Escape}");
        expect(onCancel).toHaveBeenCalledTimes(2);
        expect(onDiscard).not.toHaveBeenCalled();
    });

    it("Buang discards, and never cancels too", async () => {
        const { user, onCancel, onDiscard } = setup();
        await user.click(screen.getByRole("button", { name: "Buang" }));
        expect(onDiscard).toHaveBeenCalledOnce();
        expect(onCancel).not.toHaveBeenCalled();
    });
});

it("the submit button of an action that ends access is destructive, else it is the save color (DS-B03)", () => {
    const state = { blocked: false, busy: false, unchanged: false, empty: [], wrong: [] };
    const texts = { busy: "Memproses...", empty: "Lengkapi", wrong: "Perbaiki", unchanged: "" };
    render(
        <>
            <SubmitButton {...state} texts={texts} variant="destructive">
                Nonaktifkan
            </SubmitButton>
            <SubmitButton {...state} texts={texts}>
                Simpan
            </SubmitButton>
        </>,
    );
    expect(screen.getByRole("button", { name: "Nonaktifkan" }).className).toContain("bg-destructive");
    expect(screen.getByRole("button", { name: "Simpan" }).className).toContain("bg-success");
});
