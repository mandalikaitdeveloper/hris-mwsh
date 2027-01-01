import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useForm } from "react-hook-form";
import { describe, expect, it, vi } from "vitest";
import { ComboboxField } from "../src/components/combobox-field";
import { RadioGroup } from "../src/components/radio-group";
import { RadioGroupField } from "../src/components/radio-group-field";
import { SearchChoice } from "../src/components/search-choice";
import { Select } from "../src/components/select";
import { SelectField } from "../src/components/select-field";
import { TextareaField } from "../src/components/textarea-field";

const reasons = [
    { value: "stopped", label: "Kegiatan berhenti" },
    { value: "other", label: "Lainnya" },
];
const roles = [
    { value: "r1", label: "HR · Manager", hint: "PTA" },
    { value: "r2", label: "HR · Staff", hint: "PTB" },
];
const levels = [
    { value: "none", label: "Tidak Ada" },
    { value: "read", label: "Lihat" },
    { value: "manage", label: "Kelola", disabled: true },
];

type Values = { reason: string; role: string; level: string; address: string };

function Form({ onSubmit = () => {}, error = false, only = false }) {
    const { control, handleSubmit } = useForm<Values>({
        defaultValues: { reason: "", role: "", level: "none", address: "" },
        errors: error
            ? {
                  reason: { type: "custom", message: "Pilih alasan." },
                  role: { type: "custom", message: "Pilih jabatan." },
                  level: { type: "custom", message: "Pilih tingkat." },
                  address: { type: "custom", message: "Isi alamat." },
              }
            : undefined,
    });
    return (
        <form onSubmit={handleSubmit(onSubmit)} noValidate>
            <SelectField
                control={control}
                name="reason"
                label="Alasan"
                placeholder="Pilih alasan"
                options={reasons}
                required
            />
            <ComboboxField
                control={control}
                name="role"
                label="Jabatan"
                searchLabel="Cari jabatan"
                placeholder="Pilih jabatan"
                emptyText="Jabatan tidak ditemukan"
                options={only ? roles.slice(0, 1) : roles}
                required
            />
            <RadioGroupField control={control} name="level" label="Tingkat" options={levels} />
            <TextareaField control={control} name="address" label="Alamat" help="Bantuan." />
            <button type="submit">Simpan</button>
        </form>
    );
}

const description = (element: HTMLElement) =>
    (element.getAttribute("aria-describedby") ?? "")
        .split(" ")
        .map((id) => document.getElementById(id)?.textContent ?? "")
        .join(" ");

describe("Select (DS-A02, DS-A09)", () => {
    it("has its label as the name, chooses with the keyboard, and returns the focus", async () => {
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(<Select label="Status" value="stopped" onChange={onChange} options={reasons} />);
        const trigger = screen.getByRole("combobox", { name: "Status" });
        expect(trigger.textContent).toBe("Kegiatan berhenti");
        trigger.focus();
        await user.keyboard("{Enter}");
        screen.getByRole("listbox");
        await user.keyboard("{ArrowDown}{Enter}");
        expect(onChange).toHaveBeenCalledExactlyOnceWith("other");
        await waitFor(() => expect(document.activeElement).toBe(trigger));
    });
});

describe("form wrappers (FU05, DS-O01, DS-M06)", () => {
    it("names each control by its label and ties its message to it", () => {
        render(<Form error />);
        const select = screen.getByRole("combobox", { name: /^Alasan/ });
        const combobox = screen.getByRole("combobox", { name: "Jabatan: Pilih jabatan" });
        const group = screen.getByRole("radiogroup", { name: "Tingkat" });
        const textarea = screen.getByRole("textbox", { name: "Alamat" });
        for (const [element, message] of [
            [select, "Pilih alasan."],
            [combobox, "Pilih jabatan."],
            [group, "Pilih tingkat."],
            [textarea, "Isi alamat."],
        ] as const) {
            expect(element.getAttribute("aria-invalid")).toBe("true");
            expect(description(element)).toContain(message);
        }
        expect(select.getAttribute("aria-required")).toBe("true");
        expect(combobox.getAttribute("aria-required")).toBe("true");
        expect(description(textarea)).toContain("Bantuan.");
    });

    it("sends the values that the keyboard chose", async () => {
        const user = userEvent.setup();
        const onSubmit = vi.fn();
        render(<Form onSubmit={onSubmit} />);

        screen.getByRole("combobox", { name: /^Alasan/ }).focus();
        await user.keyboard("{Enter}{ArrowDown}{Enter}");

        screen.getByRole("combobox", { name: "Jabatan: Pilih jabatan" }).focus();
        await user.keyboard("{Enter}");
        await user.keyboard("staff{Enter}");
        const chosen = screen.getByRole("combobox", { name: "Jabatan: HR · Staff" });
        await waitFor(() => expect(document.activeElement).toBe(chosen));

        screen.getByRole("radio", { name: "Tidak Ada" }).focus();
        await user.keyboard("{ArrowRight>}");
        await user.keyboard("{/ArrowRight}");

        await user.type(screen.getByRole("textbox", { name: "Alamat" }), "Jalan Satu");
        await user.click(screen.getByRole("button", { name: "Simpan" }));
        expect(onSubmit.mock.calls[0]?.[0]).toEqual({
            reason: expect.any(String),
            role: "r2",
            level: "read",
            address: "Jalan Satu",
        });
        expect(onSubmit.mock.calls[0]?.[0].reason).not.toBe("");
    });

    it.each(["ArrowDown", "ArrowUp"])("opens a searchable choice with %s and does not scroll the page", async (key) => {
        const user = userEvent.setup();
        const onKeyDown = vi.fn((event: KeyboardEvent) => event.defaultPrevented);
        render(<Form />);
        document.addEventListener("keydown", onKeyDown);
        screen.getByRole("combobox", { name: "Jabatan: Pilih jabatan" }).focus();
        await user.keyboard(`{${key}}`);
        document.removeEventListener("keydown", onKeyDown);

        expect(screen.getAllByRole("option")).toHaveLength(2);
        expect(document.activeElement).toBe(screen.getByRole("combobox", { name: "Cari jabatan" }));
        expect(onKeyDown).toHaveReturnedWith(true);
    });

    it("gives the focus to the first wrong choice", async () => {
        const user = userEvent.setup();
        function Required() {
            const { control, handleSubmit } = useForm({ defaultValues: { role: "" } });
            return (
                <form onSubmit={handleSubmit(() => {})} noValidate>
                    <ComboboxField
                        control={control}
                        name="role"
                        label="Jabatan"
                        searchLabel="Cari jabatan"
                        placeholder="Pilih jabatan"
                        emptyText="Tidak ada"
                        options={roles}
                        rules={{ required: "Pilih jabatan." }}
                    />
                    <button type="submit">Simpan</button>
                </form>
            );
        }
        render(<Required />);
        await user.click(screen.getByRole("button", { name: "Simpan" }));
        await waitFor(() =>
            expect(document.activeElement).toBe(screen.getByRole("combobox", { name: "Jabatan: Pilih jabatan" })),
        );
    });

    it.each([
        ["reason", "combobox", /^Alasan/],
        ["level", "radio", "Tidak Ada"],
    ] as const)("gives the focus to a refused %s", async (name, role, label) => {
        function Refused() {
            const { control, setFocus } = useForm({ defaultValues: { reason: "", level: "" } });
            return (
                <>
                    <SelectField control={control} name="reason" label="Alasan" options={reasons} />
                    <RadioGroupField control={control} name="level" label="Tingkat" options={levels} />
                    <button type="button" onClick={() => setFocus(name)}>
                        Fokus
                    </button>
                </>
            );
        }
        render(<Refused />);
        await userEvent.click(screen.getByRole("button", { name: "Fokus" }));
        expect(document.activeElement).toBe(screen.getByRole(role, { name: label }));
    });

    it("still offers the choice when a field has one option only", () => {
        render(<Form only />);
        screen.getByRole("combobox", { name: "Jabatan: Pilih jabatan" });
    });
});

describe("SearchChoice hint (BR7)", () => {
    it("shows the hint of an option and finds by it", async () => {
        const user = userEvent.setup();
        render(
            <SearchChoice
                label="Perusahaan"
                searchLabel="Cari Perusahaan"
                emptyText="Tidak ada"
                value="r1"
                onChange={() => {}}
                options={roles}
            />,
        );
        await user.click(screen.getByRole("button", { name: "Perusahaan: HR · Manager" }));
        expect(screen.getAllByRole("option")[0]?.textContent).toContain("PTA");
        await user.keyboard("ptb");
        expect(screen.getAllByRole("option")).toHaveLength(1);
    });
});

describe("RadioGroup (DS-A02)", () => {
    it("moves with the arrows and skips a disabled option", async () => {
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(<RadioGroup label="Struktur Organisasi" value="read" onChange={onChange} options={levels} />);
        screen.getByRole("radiogroup", { name: "Struktur Organisasi" });
        expect(screen.getByRole<HTMLButtonElement>("radio", { name: "Kelola" }).disabled).toBe(true);
        screen.getByRole("radio", { name: "Lihat" }).focus();
        await user.keyboard("{ArrowRight>}");
        await user.keyboard("{/ArrowRight}");
        expect(onChange).toHaveBeenLastCalledWith("none");
    });
});

it("a picture shows in the button, the list, and the plain text, and never changes a name", async () => {
    const user = userEvent.setup();
    const picture = <span>PA</span>;
    const a = { value: "a", label: "PT A", picture };
    const texts = { label: "Perusahaan", searchLabel: "Cari perusahaan", emptyText: "Perusahaan tidak ditemukan" };
    const choice = (options: (typeof a | { value: string; label: string })[]) => (
        <SearchChoice {...texts} value="a" onChange={() => {}} options={options} />
    );
    const hidden = () => screen.getAllByText("PA").map((node) => node.closest("[aria-hidden]") !== null);
    const view = render(choice([a, { value: "b", label: "PT B" }]));
    await user.click(screen.getByRole("button", { name: "Perusahaan: PT A" }));
    screen.getByRole("option", { name: "PT A" });
    expect(hidden()).toEqual([true, true]);
    view.rerender(choice([a]));
    expect(hidden()).toEqual([true]);
    screen.getByText("PT A");
});
