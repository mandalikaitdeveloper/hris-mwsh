import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { LevelButtons } from "../src/components/level-buttons";

const levels = [
    { value: "none", label: "Tidak Ada" },
    { value: "read", label: "Lihat" },
    { value: "manage", label: "Kelola" },
];

type Props = { onChange?: (value: string) => void; disabled?: string; initial?: string };

function Example({ onChange = () => {}, disabled, initial = "read" }: Props) {
    const [value, setValue] = useState(initial);
    return (
        <>
            <LevelButtons
                label="Struktur Organisasi"
                value={value}
                onChange={(next) => {
                    onChange(next);
                    setValue(next);
                }}
                options={levels.map((level) => ({ ...level, disabled: level.value === disabled }))}
            />
            <button type="button">Sesudah</button>
        </>
    );
}

const radio = (name: string) => screen.getByRole<HTMLButtonElement>("radio", { name });
const press = async (user: ReturnType<typeof userEvent.setup>, key: string) => {
    // Radix checks a radio on the focus that a held arrow causes.
    await user.keyboard(`{${key}>}`);
    await user.keyboard(`{/${key}}`);
};

describe("LevelButtons (DS-F09, DS-A02)", () => {
    it("is a named radiogroup with one checked button", () => {
        render(<Example />);
        screen.getByRole("radiogroup", { name: "Struktur Organisasi" });
        expect(radio("Lihat").getAttribute("aria-checked")).toBe("true");
        expect(radio("Tidak Ada").getAttribute("aria-checked")).toBe("false");
        expect(radio("Kelola").getAttribute("aria-checked")).toBe("false");
    });

    it("has one Tab stop, on the checked button", async () => {
        const user = userEvent.setup();
        render(<Example />);
        await user.tab();
        expect(document.activeElement).toBe(radio("Lihat"));
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "Sesudah" }));
    });

    it("chooses with the arrows in both directions", async () => {
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(<Example onChange={onChange} />);
        await user.tab();
        await press(user, "ArrowRight");
        expect(onChange).toHaveBeenLastCalledWith("manage");
        await press(user, "ArrowLeft");
        await press(user, "ArrowLeft");
        expect(onChange).toHaveBeenLastCalledWith("none");
        expect(radio("Tidak Ada").getAttribute("aria-checked")).toBe("true");
    });

    it("cannot choose a disabled option, by pointer or by arrow", async () => {
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(<Example onChange={onChange} disabled="manage" />);
        expect(radio("Kelola").disabled).toBe(true);
        await user.tab();
        await press(user, "ArrowRight");
        expect(onChange).toHaveBeenLastCalledWith("none");
        onChange.mockClear();
        await user.click(radio("Kelola"));
        expect(onChange).not.toHaveBeenCalled();
    });

    it("names the text that explains it", () => {
        render(<LevelButtons label="Modul" aria-describedby="why" value="none" onChange={() => {}} options={levels} />);
        expect(screen.getByRole("radiogroup", { name: "Modul" }).getAttribute("aria-describedby")).toBe("why");
    });
});
