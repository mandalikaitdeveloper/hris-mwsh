import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useForm } from "react-hook-form";
import { describe, expect, it, vi } from "vitest";
import { CheckboxField } from "../src/components/checkbox-field";
import { CodeField } from "../src/components/code-field";
import { FormAlert } from "../src/components/form-alert";
import { PasswordField } from "../src/components/password-field";
import { TextField } from "../src/components/text-field";

type Values = { name: string; password: string; code: string; saved: boolean };
type Props = { onSubmit?: (values: Values) => void; mode?: "totp" | "recovery"; error?: boolean; touch?: boolean };

function Form({ onSubmit = () => {}, mode, error = false, touch = false }: Props) {
    const { control, handleSubmit } = useForm<Values>({
        defaultValues: { name: "", password: "", code: "", saved: false },
        errors: error
            ? {
                  name: { type: "custom", message: "Isi email atau nama pengguna Anda." },
                  saved: { type: "custom", message: "Simpan kodenya, lalu centang kotak ini." },
              }
            : undefined,
    });
    const size = touch ? "touch" : "default";
    return (
        <form onSubmit={handleSubmit(onSubmit)} noValidate>
            <TextField control={control} name="name" label="Email atau Nama Pengguna" size={size} />
            <PasswordField
                control={control}
                name="password"
                label="Kata Sandi"
                autoComplete="current-password"
                size={size}
            />
            <CodeField control={control} name="code" label="Kode Verifikasi" mode={mode} />
            <CheckboxField control={control} name="saved" label="Saya sudah menyimpan kode ini" />
            <button type="submit">Masuk</button>
        </form>
    );
}

describe("PasswordField (DS-A02, FU05)", () => {
    it("shows and hides the password; the name follows the action and the value stays", async () => {
        const user = userEvent.setup();
        render(<Form />);
        const input = screen.getByLabelText<HTMLInputElement>("Kata Sandi");
        expect(input.type).toBe("password");
        expect(input.getAttribute("autocomplete")).toBe("current-password");
        await user.type(input, "rahasia panjang");

        const show = screen.getByRole("button", { name: "Tampilkan kata sandi" });
        await user.click(show);
        expect(input.type).toBe("text");
        expect(input.value).toBe("rahasia panjang");

        await user.click(screen.getByRole("button", { name: "Sembunyikan kata sandi" }));
        expect(input.type).toBe("password");
        expect(input.value).toBe("rahasia panjang");
    });

    it("never submits the form, by pointer or keyboard", async () => {
        const user = userEvent.setup();
        const onSubmit = vi.fn();
        render(<Form onSubmit={onSubmit} />);
        await user.click(screen.getByRole("button", { name: "Tampilkan kata sandi" }));
        screen.getByRole("button", { name: "Sembunyikan kata sandi" }).focus();
        await user.keyboard("{Enter}");
        await user.keyboard(" ");
        expect(onSubmit).not.toHaveBeenCalled();
    });
});

describe("CodeField", () => {
    it("takes a pasted code with a space, in one numeric one-time-code field", async () => {
        const user = userEvent.setup();
        const onSubmit = vi.fn();
        render(<Form onSubmit={onSubmit} />);
        const input = screen.getByLabelText<HTMLInputElement>("Kode Verifikasi");
        expect(input.getAttribute("inputmode")).toBe("numeric");
        expect(input.getAttribute("autocomplete")).toBe("one-time-code");

        await user.click(input);
        await user.paste(" 123 456 ");
        expect(input.value).toBe("123456");
        await user.click(screen.getByRole("button", { name: "Masuk" }));
        expect(onSubmit.mock.calls[0]?.[0]).toMatchObject({ code: "123456" });
    });

    it("takes digits only, six at most", async () => {
        const user = userEvent.setup();
        render(<Form />);
        const input = screen.getByLabelText<HTMLInputElement>("Kode Verifikasi");
        await user.type(input, "12a34-5678");
        expect(input.value).toBe("123456");
    });

    it("takes a recovery code in capitals, 17 characters at most", async () => {
        const user = userEvent.setup();
        render(<Form mode="recovery" />);
        const input = screen.getByLabelText<HTMLInputElement>("Kode Verifikasi");
        expect(input.getAttribute("inputmode")).toBe("text");
        expect(input.getAttribute("autocomplete")).toBe("off");
        await user.click(input);
        await user.paste("abcde-fghjk-mnpqr-zz");
        expect(input.value).toBe("ABCDE-FGHJK-MNPQR");
    });
});

describe("field messages (DS-N05)", () => {
    it("ties the message to the box and to a text field", () => {
        render(<Form error />);
        const box = screen.getByRole("checkbox", { name: "Saya sudah menyimpan kode ini" });
        expect(box.getAttribute("aria-invalid")).toBe("true");
        const message = document.getElementById(box.getAttribute("aria-describedby") ?? "");
        expect(message?.textContent).toBe("Simpan kodenya, lalu centang kotak ini.");

        const name = screen.getByRole("textbox", { name: "Email atau Nama Pengguna" });
        expect(document.getElementById(name.getAttribute("aria-describedby") ?? "")?.textContent).toBe(
            "Isi email atau nama pengguna Anda.",
        );
    });

    it("ticks the box with the keyboard and with its label", async () => {
        const user = userEvent.setup();
        render(<Form />);
        const box = screen.getByRole("checkbox", { name: "Saya sudah menyimpan kode ini" });
        box.focus();
        await user.keyboard(" ");
        expect(box.getAttribute("aria-checked")).toBe("true");
        await user.click(screen.getByText("Saya sudah menyimpan kode ini"));
        expect(box.getAttribute("aria-checked")).toBe("false");
    });

    it("uses 16px text on a phone and 44px for the touch size", () => {
        render(<Form touch />);
        const input = screen.getByRole("textbox", { name: "Email atau Nama Pengguna" });
        expect(input.className).toContain("min-h-(--control-touch)");
        expect(input.className).toContain("text-field");
    });
});

const described = (element: HTMLElement) =>
    (element.getAttribute("aria-describedby") ?? "").split(" ").map((id) => document.getElementById(id)?.textContent);

function Refused() {
    const { control } = useForm<Values>({
        defaultValues: { name: "", password: "", code: "", saved: false },
        errors: { name: { type: "custom", message: "Isian salah." } },
    });
    return (
        <>
            <TextField control={control} name="name" label="Nama" help="Bantuan." describedBy="why" />
            <PasswordField
                control={control}
                name="password"
                label="Kata Sandi"
                autoComplete="current-password"
                describedBy="why"
            />
            <FormAlert id="why">Ditolak.</FormAlert>
        </>
    );
}

describe("a text outside a field that describes it (DS-A01)", () => {
    it("comes after the own help and message of the field", () => {
        render(<Refused />);
        expect(described(screen.getByLabelText("Nama"))).toEqual(["Bantuan.", "Isian salah.", "Ditolak."]);
        expect(described(screen.getByLabelText("Kata Sandi"))).toEqual(["Ditolak."]);
    });
});

describe("FormAlert (DS-M01)", () => {
    it("takes the focus, and renders nothing without a message", () => {
        const view = render(<FormAlert />);
        expect(screen.queryByRole("alert")).toBeNull();
        view.rerender(<FormAlert>Isian tidak sesuai.</FormAlert>);
        expect(document.activeElement).toBe(screen.getByRole("alert"));
    });

    it("is an icon and a line below the fields, without a box", () => {
        render(<FormAlert>Isian tidak sesuai.</FormAlert>);
        const alert = screen.getByRole("alert");
        expect(alert.className).toContain("text-destructive");
        expect(alert.className).toContain("text-help");
        expect(alert.className).not.toMatch(/(^| )(border|bg-)/);
        expect(alert.querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
    });
});
