import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { Tabs } from "../src/components/tabs";

const tabs = [
    { value: "chart", label: "Bagan" },
    { value: "positions", label: "Posisi & Urutan" },
];

function Example({ onChange = () => {} }: { onChange?: (value: string) => void }) {
    const [value, setValue] = useState("chart");
    return (
        <Tabs
            label="Tampilan"
            tabs={tabs}
            value={value}
            onChange={(next) => {
                onChange(next);
                setValue(next);
            }}
        >
            <p>Isi {value}</p>
        </Tabs>
    );
}

describe("Tabs (DS-A02, DS-F07)", () => {
    it("has a named list, one selected tab, and a panel named by its tab", () => {
        render(<Example />);
        screen.getByRole("tablist", { name: "Tampilan" });
        expect(screen.getByRole("tab", { name: "Bagan" }).getAttribute("aria-selected")).toBe("true");
        expect(screen.getByRole("tab", { name: "Posisi & Urutan" }).getAttribute("aria-selected")).toBe("false");
        expect(screen.getByRole("tabpanel", { name: "Bagan" }).textContent).toBe("Isi chart");
    });

    it("chooses with the arrows and keeps one Tab stop", async () => {
        const user = userEvent.setup();
        const onChange = vi.fn();
        render(<Example onChange={onChange} />);
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("tab", { name: "Bagan" }));
        // happy-dom also tabs into a hidden panel, so the step to the panel runs on the first one.
        await user.tab();
        expect(document.activeElement).toBe(screen.getByRole("tabpanel"));
        await user.tab({ shift: true });
        await user.keyboard("{ArrowRight}");
        expect(onChange).toHaveBeenLastCalledWith("positions");
        expect(screen.getByRole("tabpanel", { name: "Posisi & Urutan" }).textContent).toBe("Isi positions");
    });
});
