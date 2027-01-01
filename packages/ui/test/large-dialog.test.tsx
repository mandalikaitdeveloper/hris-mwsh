import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ShieldCheck } from "lucide-react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { Button } from "../src/components/button";
import { DiscardDialog } from "../src/components/discard-dialog";
import { Input } from "../src/components/input";
import { LargeDialog } from "../src/components/large-dialog";

// A caller that keeps unsaved text: a close asks first (DS-O05).
function Example({ busy = false, onSubmit = () => {} }) {
    const [open, setOpen] = useState(false);
    const [asking, setAsking] = useState(false);
    const [text, setText] = useState("");
    const close = () => (text ? setAsking(true) : setOpen(false));
    return (
        <>
            <Button onClick={() => setOpen(true)}>Buka</Button>
            {open && (
                <LargeDialog
                    title="Hak Akses · HR Manager"
                    icon={ShieldCheck}
                    description="Berlaku untuk 2 orang."
                    busy={busy}
                    onClose={close}
                    onSubmit={(event) => {
                        event.preventDefault();
                        onSubmit();
                    }}
                    footer={
                        <>
                            <Button onClick={close}>Batal</Button>
                            <Button type="submit">Simpan Hak Akses</Button>
                        </>
                    }
                >
                    <Input aria-label="Cari" value={text} onChange={(event) => setText(event.target.value)} />
                </LargeDialog>
            )}
            <DiscardDialog
                open={asking}
                onCancel={() => setAsking(false)}
                onDiscard={() => {
                    setAsking(false);
                    setText("");
                    setOpen(false);
                }}
            />
        </>
    );
}

async function open(props: Parameters<typeof Example>[0] = {}) {
    const user = userEvent.setup();
    render(<Example {...props} />);
    const opener = screen.getByRole("button", { name: "Buka" });
    await user.click(opener);
    const dialog = screen.getByRole("dialog", { name: "Hak Akses · HR Manager" });
    const field = screen.getByRole("textbox", { name: "Cari" });
    await waitFor(() => expect(document.activeElement).toBe(field));
    return { user, opener, dialog, field };
}

describe("LargeDialog (DS-F09, DS-A04, DS-A07)", () => {
    it("has a name, its help, and the focus inside", async () => {
        const { dialog } = await open();
        const described = document.getElementById(dialog.getAttribute("aria-describedby") ?? "");
        expect(described?.textContent).toBe("Berlaku untuk 2 orang.");
    });

    it("keeps the footer outside the body that scrolls", async () => {
        const { dialog, field } = await open();
        const body = field.parentElement;
        const footer = screen.getByRole("button", { name: "Simpan Hak Akses" }).closest("footer");
        expect(footer && dialog.contains(footer)).toBe(true);
        expect(body?.contains(footer)).toBe(false);
    });

    // happy-dom lays nothing out, so the classes of a window that is low and narrow are the evidence.
    it("scrolls header, body, and footer as one in a low and narrow window (WCAG 1.4.10, 2.4.11)", async () => {
        const { dialog, field } = await open();
        const low = (name: string) => `max-md:[@media(max-height:40rem)]:${name}`;
        const classes = (part: Element | null | undefined) => part?.className.split(" ") ?? [];
        expect(classes(dialog)).toContain(low("overflow-y-auto"));
        expect(classes(dialog.querySelector("form"))).toContain(low("flex-none"));
        expect(classes(field.parentElement)).toEqual(
            expect.arrayContaining([low("flex-none"), low("overflow-visible")]),
        );
    });

    it("closes on Escape and returns the focus to the opener", async () => {
        const { user, opener } = await open();
        await user.keyboard("{Escape}");
        expect(screen.queryByRole("dialog")).toBeNull();
        await waitFor(() => expect(document.activeElement).toBe(opener));
    });

    it("does not close while the request runs", async () => {
        const { user } = await open({ busy: true });
        await user.keyboard("{Escape}");
        screen.getByRole("dialog");
    });

    it("submits from a field", async () => {
        const onSubmit = vi.fn();
        const { user, field } = await open({ onSubmit });
        await user.type(field, "a{Enter}");
        expect(onSubmit).toHaveBeenCalledOnce();
    });

    it("asks about unsaved text above itself, and Batal and Escape keep the text and the focus", async () => {
        const { user, field } = await open();
        await user.type(field, "abc");
        for (const leave of ["click", "escape"]) {
            await user.keyboard("{Escape}");
            screen.getByRole("alertdialog", { name: "Buang perubahan?" });
            if (leave === "click") await user.click(screen.getByRole("button", { name: "Batal" }));
            else await user.keyboard("{Escape}");
            await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
            expect(screen.getByRole<HTMLInputElement>("textbox", { name: "Cari" }).value).toBe("abc");
            await waitFor(() => expect(document.activeElement).toBe(field));
        }
    });

    it("Buang closes both and returns the focus to the opener", async () => {
        const { user, opener, field } = await open();
        await user.type(field, "abc");
        await user.keyboard("{Escape}");
        await user.click(screen.getByRole("button", { name: "Buang" }));
        await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
        expect(screen.queryByRole("alertdialog")).toBeNull();
        await waitFor(() => expect(document.activeElement).toBe(opener));
    });
});
