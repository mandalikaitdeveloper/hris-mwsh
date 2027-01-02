import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { SearchChoice } from "./search-choice";

const onBlur = vi.fn();
beforeEach(() => vi.resetAllMocks());

const field = () =>
    render(
        <>
            <SearchChoice
                label="Wilayah"
                searchLabel="Cari wilayah"
                placeholder="Pilih"
                emptyText="Tidak ada hasil."
                value=""
                onChange={() => {}}
                options={[{ value: "a", label: "Gambir" }]}
                trigger={{ onBlur }}
            />
            <button type="button">Berikutnya</button>
        </>,
    );
const trigger = () => screen.getByRole("combobox", { name: "Wilayah: Pilih" });

describe("SearchChoice as a form field", () => {
    it.each(["{ArrowDown}", "{Enter}"])("is not left when %s opens the list", async (key) => {
        field();
        const user = userEvent.setup();
        await user.tab();
        await user.keyboard(key);
        await waitFor(() =>
            expect(document.activeElement).toBe(screen.getByRole("combobox", { name: "Cari wilayah" })),
        );
        expect(onBlur).not.toHaveBeenCalled();
    });

    it("is left when the person moves on after the list closed", async () => {
        field();
        const user = userEvent.setup();
        await user.click(trigger());
        await user.keyboard("{Escape}");
        await waitFor(() => expect(document.activeElement).toBe(trigger()));
        expect(onBlur).not.toHaveBeenCalled();
        await user.tab();
        expect(onBlur).toHaveBeenCalledOnce();
    });
});

it("names the value of the caller while `value` names no option", () => {
    render(
        <SearchChoice
            label="Wilayah"
            searchLabel="Cari wilayah"
            placeholder="Pilih"
            valueText="Gambir"
            emptyText="Tidak ada hasil."
            value=""
            onChange={() => {}}
            options={[]}
            trigger={{}}
        />,
    );
    const shown = screen.getByText("Gambir");
    expect(shown.closest("button")?.getAttribute("aria-label")).toBe("Wilayah: Gambir");
    // A value does not look like a hint.
    expect(shown.className).not.toContain("muted");
});
