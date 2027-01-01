import { useSubmitState } from "@hris/web-core/submit-state";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useForm } from "react-hook-form";
import { describe, expect, it, vi } from "vitest";
import { Button } from "../src/components/button";
import { SubmitButton } from "../src/components/submit-button";
import { TextField } from "../src/components/text-field";

const texts = { busy: "Menyimpan...", empty: "Lengkapi", wrong: "Perbaiki", unchanged: "Belum ada perubahan." };
// This package has no Zod: the hook only asks `safeParse` for the paths of the issues.
const schema = {
    safeParse: (values: unknown) => {
        const issues = Object.entries(values as Record<string, string>)
            .filter(([, value]) => !value)
            .map(([name]) => ({ path: [name] }));
        return { success: issues.length === 0, error: { issues } };
    },
};
const labels = { name: "Nama", code: "Kode" };

function Form({ send }: { send: () => Promise<void> }) {
    const form = useForm({ defaultValues: { name: "", code: "" } });
    const state = useSubmitState({
        form,
        // TanStack Query tells about `isPending` a moment late, so the button must not wait for it.
        mutation: { isPending: false, isSuccess: false, submittedAt: 0 },
        schema,
        labels,
        edit: false,
    });
    return (
        <form noValidate onSubmit={form.handleSubmit(send)}>
            <TextField control={form.control} name="name" label="Nama" />
            <TextField control={form.control} name="code" label="Kode" />
            <SubmitButton {...state} texts={texts} secondary={<Button variant="outline">Batal</Button>}>
                Simpan
            </SubmitButton>
        </form>
    );
}

const button = (name = "Simpan") => screen.getByRole<HTMLButtonElement>("button", { name });
const line = () => document.getElementById(button().getAttribute("aria-describedby") ?? "");

describe("SubmitButton (DS-O04)", () => {
    it("names the empty fields, tied to the button, without a live region", async () => {
        const user = userEvent.setup();
        render(<Form send={vi.fn()} />);
        expect(button().disabled).toBe(true);
        expect(line()?.textContent).toBe("Lengkapi: Nama, Kode.");
        expect(line()?.closest("[aria-live],[role=status],[role=alert]")).toBeNull();
        await user.type(screen.getByRole("textbox", { name: "Nama" }), "PT Satu");
        expect(line()?.textContent).toBe("Lengkapi: Kode.");
        await user.type(screen.getByRole("textbox", { name: "Kode" }), "PTS");
        expect(button().disabled).toBe(false);
        expect(button().getAttribute("aria-describedby")).toBeNull();
    });

    it("sends nothing on Enter in a field of an incomplete form", async () => {
        const user = userEvent.setup();
        const send = vi.fn(async () => {});
        render(<Form send={send} />);
        await user.type(screen.getByRole("textbox", { name: "Nama" }), "PT Satu{Enter}");
        expect(send).not.toHaveBeenCalled();
    });

    it("sends once on a double click and shows the busy text", async () => {
        const user = userEvent.setup();
        const send = vi.fn(() => new Promise<void>(() => {}));
        render(<Form send={send} />);
        await user.type(screen.getByRole("textbox", { name: "Nama" }), "PT Satu");
        await user.type(screen.getByRole("textbox", { name: "Kode" }), "PTS");
        await user.dblClick(button());
        await waitFor(() => expect(button("Menyimpan...").disabled).toBe(true));
        expect(send).toHaveBeenCalledOnce();
    });

    it("shows its icon before the text, or after it for a step forward (DS-N06)", () => {
        const { rerender } = render(
            <SubmitButton blocked={false} busy={false} unchanged={false} empty={[]} wrong={[]} texts={texts}>
                Lanjut
            </SubmitButton>,
        );
        expect(button("Lanjut").firstElementChild).toBe(button("Lanjut").firstChild);
        rerender(
            <SubmitButton blocked={false} busy={false} unchanged={false} empty={[]} wrong={[]} texts={texts} iconAfter>
                Lanjut
            </SubmitButton>,
        );
        expect(button("Lanjut").firstChild?.textContent).toBe("Lanjut");
        expect(button("Lanjut").lastElementChild).toBe(button("Lanjut").lastChild);
    });

    it("names the wrong fields too, in the same line", () => {
        const fields = { blocked: true, busy: false, unchanged: false, texts };
        const { rerender } = render(
            <SubmitButton {...fields} empty={["Nama", "Kode"]} wrong={["Email"]}>
                Simpan
            </SubmitButton>,
        );
        expect(line()?.textContent).toBe("Lengkapi: Nama, Kode. Perbaiki: Email.");
        rerender(
            <SubmitButton {...fields} empty={[]} wrong={["Email", "Telepon"]}>
                Simpan
            </SubmitButton>,
        );
        expect(line()?.textContent).toBe("Perbaiki: Email, Telepon.");
    });

    it("says why an unchanged form cannot be saved", () => {
        render(
            <SubmitButton blocked busy={false} unchanged empty={[]} wrong={[]} texts={texts}>
                Simpan
            </SubmitButton>,
        );
        expect(line()?.textContent).toBe("Belum ada perubahan.");
    });
});
