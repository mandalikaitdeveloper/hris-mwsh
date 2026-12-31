import { render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";
import { BrandFrame } from "../src/components/brand-frame";

describe("BrandFrame (DESIGN.md → Layout)", () => {
    it("has one title that can take the focus, the line below it, the logo, and the content", () => {
        const title = createRef<HTMLHeadingElement>();
        const { container } = render(
            <BrandFrame logo="/logo.png" title="Selamat datang" text="Masuk ke HRIS" titleRef={title}>
                <p>isi</p>
            </BrandFrame>,
        );
        const heading = screen.getByRole("heading", { level: 1, name: "Selamat datang" });
        expect(heading.tabIndex).toBe(-1);
        expect(title.current).toBe(heading);
        screen.getByText("Masuk ke HRIS");
        screen.getByText("isi");
        const logo = container.querySelector("img");
        expect(logo?.getAttribute("src")).toBe("/logo.png");
        expect(logo?.getAttribute("alt")).toBe("");
        expect(screen.getByRole("main").textContent).toBe("isi");
    });

    it("puts the action in the band, not in the content", () => {
        render(
            <BrandFrame logo="/logo.png" title="Judul" text="HRIS" action={<button type="button">Keluar</button>}>
                <p>isi</p>
            </BrandFrame>,
        );
        expect(screen.getByRole("main").contains(screen.getByRole("button", { name: "Keluar" }))).toBe(false);
    });

    it("splits into two panels from lg only when asked", () => {
        const frame = (split?: boolean) => (
            <BrandFrame logo="/logo.png" title="Judul" text="HRIS" split={split}>
                isi
            </BrandFrame>
        );
        const { container, rerender } = render(frame());
        expect(container.innerHTML).not.toContain("lg:sticky");
        rerender(frame(true));
        expect(container.innerHTML).toContain("lg:sticky");
    });

    it.each([true, false])("has one h1 at every width, split with welcome=%s", (welcome) => {
        render(
            <BrandFrame logo="/logo.png" title="Judul" text="HRIS" appName="HRIS" split welcome={welcome}>
                isi
            </BrandFrame>,
        );
        expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
    });

    it("keeps the title in the panel with welcome", () => {
        render(
            <BrandFrame logo="/logo.png" title="Judul" text="HRIS" appName="HRIS" split welcome>
                isi
            </BrandFrame>,
        );
        expect(screen.getByRole("banner").contains(screen.getByRole("heading"))).toBe(true);
    });

    it("without welcome puts the title above the content and the name of the app in the panel", () => {
        const { container } = render(
            <BrandFrame logo="/logo.png" title="Halaman tidak ditemukan" text="HRIS" appName="HRIS" split>
                isi
            </BrandFrame>,
        );
        const panel = screen.getByRole("banner");
        expect(panel.contains(screen.getByRole("heading"))).toBe(false);
        // It repeats the line below the title, so a screen reader reads it once.
        expect(panel.querySelector('[aria-hidden="true"]')?.textContent).toBe("HRIS");
        expect(container.querySelector("img")?.parentElement?.className).not.toContain("bg-card");
    });
});
