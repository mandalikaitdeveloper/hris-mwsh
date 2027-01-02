import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Button } from "./button";
import { SearchChoice } from "./search-choice";

const onChange = vi.fn();
const onRetry = vi.fn();
beforeEach(() => vi.resetAllMocks());

const choice = (status?: ReactNode, options: { value: string; label: string }[] = []) => (
    <SearchChoice
        label="Wilayah"
        searchLabel="Cari wilayah"
        placeholder="Pilih"
        emptyText="Tidak ada hasil."
        value=""
        onChange={onChange}
        onSearch={() => {}}
        options={options}
        status={status}
    />
);
const note = (text: string) => (
    <div>
        <p role="status">{text}</p>
        {text === "Gagal" && (
            <Button variant="outline" onClick={onRetry}>
                Coba Lagi
            </Button>
        )}
    </div>
);
const open = async () => {
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Wilayah: Pilih" }));
    return user;
};

describe("SearchChoice with a status below its list", () => {
    it("shows the empty text without a status", async () => {
        render(choice());
        await open();
        expect(screen.getByRole("status").textContent).toBe("Tidak ada hasil.");
    });

    it("shows the status in place of the empty text, in one live region that stays", async () => {
        const view = render(choice(note("")));
        await open();
        const region = screen.getByRole("status");
        expect(region.textContent).toBe("");
        expect(screen.queryByText("Tidak ada hasil.")).toBeNull();
        view.rerender(choice(note("Mencari...")));
        view.rerender(choice(note("Hanya 20 hasil pertama."), [{ value: "a", label: "Gambir" }]));
        // The same node, so a screen reader hears the change of its text.
        expect(screen.getByRole("status")).toBe(region);
        expect(region.textContent).toBe("Hanya 20 hasil pertama.");
    });

    it.each(["{Enter}", " "])("reaches its button with Tab, and %j neither closes nor chooses", async (key) => {
        render(choice(note("Gagal"), [{ value: "a", label: "Gambir" }]));
        const user = await open();
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("button", { name: "Coba Lagi" }));
        await user.keyboard(key);
        expect(onRetry).toHaveBeenCalledOnce();
        expect(onChange).not.toHaveBeenCalled();
        screen.getByRole("dialog", { name: "Wilayah" });
    });
});
