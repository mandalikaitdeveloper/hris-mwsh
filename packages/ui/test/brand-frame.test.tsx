import { fireEvent, render, screen } from "@testing-library/react";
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

    it("keeps a line below the title from lg when it says more than the name", () => {
        render(
            <BrandFrame logo="/logo.png" title="Judul" text="PT Contoh" appName="HRIS" split>
                isi
            </BrandFrame>,
        );
        expect(screen.getByRole("heading").nextElementSibling?.className).not.toContain("lg:hidden");
    });

    it("puts the end of the title on its own line, with one name and a normal space", () => {
        render(
            <BrandFrame logo="/logo.png" title="Selamat datang, Budi Santoso" titleEnd="Budi Santoso" text="PT">
                isi
            </BrandFrame>,
        );
        const heading = screen.getByRole("heading", { level: 1 });
        expect(heading.textContent).toBe("Selamat datang, Budi Santoso");
        expect(heading.querySelector("span.block")?.textContent).toBe("Budi Santoso");
    });

    it("shows nothing in place of a picture that cannot load", () => {
        const { container } = render(
            <BrandFrame logo="/logo.png" title="Judul" text="HRIS">
                isi
            </BrandFrame>,
        );
        fireEvent.error(container.querySelector("img") as HTMLImageElement);
        expect(container.querySelector("img")).toBeNull();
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
        expect(panel.textContent).toContain("HRIS");
        // From lg the panel holds the name, so the line below the title goes when it only repeats it.
        expect(screen.getByRole("heading").nextElementSibling?.className).toContain("lg:hidden");
        expect(container.querySelector("img")?.parentElement?.className).not.toContain("bg-card");
    });
});
