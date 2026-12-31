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
        expect(container.innerHTML).not.toContain("lg:flex-row");
        rerender(frame(true));
        expect(container.innerHTML).toContain("lg:flex-row");
    });
});
