import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { PasswordMeter } from "../src/components/password-meter";

const rules = [
    { text: "Angka", met: true },
    { text: "Simbol atau spasi", met: false },
];

const segments = (container: HTMLElement) => [...container.querySelectorAll("[data-segment]")];

it("says the level in a polite live region, with the level alone", () => {
    render(<PasswordMeter level={3} label="Kuat" rules={rules} />);
    expect(screen.getByRole("status").textContent).toBe("Kekuatan: Kuat");
});

it("says in text whether each rule is met, never by color alone", () => {
    render(<PasswordMeter id="rules" level={1} label="Lemah" rules={rules} />);
    expect(screen.getAllByRole("listitem").map((item) => item.textContent)).toEqual([
        "Angka: terpenuhi",
        "Simbol atau spasi: belum",
    ]);
    expect(screen.getByRole("list").id).toBe("rules");
});

it("has four segments and no level for an empty field, with the live region in place", () => {
    const { container } = render(<PasswordMeter level={0} label="" rules={rules} />);
    expect(segments(container)).toHaveLength(4);
    expect(segments(container).filter((segment) => segment.getAttribute("data-segment") === "on")).toEqual([]);
    expect(screen.getByRole("status").textContent).toBe("");
});

it("fills as many segments as the level", () => {
    const { container } = render(<PasswordMeter level={2} label="Cukup" rules={rules} />);
    expect(segments(container).map((segment) => segment.getAttribute("data-segment"))).toEqual([
        "on",
        "on",
        "off",
        "off",
    ]);
});
