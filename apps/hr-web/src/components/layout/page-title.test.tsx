import { render, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it } from "vitest";
import { PageTitle } from "./page-title";

describe("PageTitle (DS-T09, DS-F06, DS-A07)", () => {
    it("is one h1 in title case that takes the focus", () => {
        const ref = createRef<HTMLHeadingElement>();
        render(<PageTitle title="Struktur Organisasi" titleRef={ref} />);
        const heading = screen.getByRole("heading", { level: 1, name: "Struktur Organisasi" });
        expect(heading.textContent).toBe("Struktur Organisasi");
        expect(screen.getAllByRole("heading")).toHaveLength(1);
        ref.current?.focus();
        expect(document.activeElement).toBe(heading);
    });

    it("shows the badge beside the title, not in it, and the help line", () => {
        render(<PageTitle title="Pengguna" badge={<span>Grup</span>} hint="Orang yang memakai aplikasi." />);
        screen.getByRole("heading", { level: 1, name: "Pengguna" });
        screen.getByText("Grup");
        screen.getByText("Orang yang memakai aplikasi.");
    });
});
