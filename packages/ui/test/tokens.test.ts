// @vitest-environment node
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");
const css = read("../src/styles.css");
const design = read("../../../docs/DESIGN.md");

const tokens = new Map(
    [...css.matchAll(/^\s*--([a-z-]+):\s*(#[0-9a-f]{6});/gim)].map(([, name = "", value = ""]) => [name, value]),
);
const documented = [...(design.split("typography:")[0] ?? "").matchAll(/^\s{2}([a-z-]+): "(#[0-9a-f]{6})"/gim)];

type Rgb = number[];

const rgb = (name: string): Rgb => {
    // A token may take the value of another one: `--band: var(--accent-foreground);`.
    const alias = new RegExp(`--${name}: var\\(--([a-z-]+)\\);`).exec(css)?.[1];
    const hex = tokens.get(alias ?? name);
    if (!hex) throw new Error(`styles.css has no token --${name}`);
    return [1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16));
};

const luminance = (color: Rgb) => {
    const [r = 0, g = 0, b = 0] = color.map((channel) => {
        const share = channel / 255;
        return share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};

const contrast = (first: Rgb, second: Rgb) => {
    const [low = 0, high = 0] = [luminance(first), luminance(second)].sort((a, b) => a - b);
    return (high + 0.05) / (low + 0.05);
};

const tint = (name: string, over: string): Rgb => rgb(name).map((c, i) => c * 0.1 + (rgb(over)[i] ?? 0) * 0.9);

describe("tokens (DS-C01, DS-A01)", () => {
    it("holds each color of docs/DESIGN.md with the same value, and no other", () => {
        expect(Object.fromEntries(tokens)).toEqual(
            Object.fromEntries(documented.map(([, name, value = ""]) => [name, value.toLowerCase()])),
        );
        expect(documented).toHaveLength(29);
    });

    it("gives each color a utility", () => {
        for (const name of tokens.keys()) expect(css).toContain(`--color-${name}: var(--${name});`);
    });

    it.each([
        ["foreground", "background"],
        ["card-foreground", "card"],
        ["popover-foreground", "popover"],
        ["primary-foreground", "primary"],
        ["secondary-foreground", "secondary"],
        ["accent-foreground", "accent"],
        ["muted-foreground", "muted"],
        ["muted-foreground", "card"],
        ["muted-foreground", "background"],
        ["primary", "card"],
        ["sidebar-foreground", "sidebar"],
        ["sidebar-muted", "sidebar"],
        ["success-foreground", "success"],
        ["warning-foreground", "warning"],
        ["info-foreground", "info"],
        ["destructive-foreground", "destructive"],
    ])("text %s on %s reaches 4.5:1", (text, surface) => {
        expect(contrast(rgb(text), rgb(surface))).toBeGreaterThanOrEqual(4.5);
    });

    it.each(["success", "warning", "info", "destructive"])("status text %s on its own tint reaches 4.5:1", (name) => {
        expect(contrast(rgb(name), tint(name, "card"))).toBeGreaterThanOrEqual(4.5);
    });

    it.each(["card", "background", "muted"])("the border of a control reaches 3:1 on %s", (surface) => {
        expect(contrast(rgb("input"), rgb(surface))).toBeGreaterThanOrEqual(3);
    });

    it.each(["band-foreground", "band-muted"])("text %s on the band reaches 4.5:1", (text) => {
        expect(contrast(rgb(text), rgb("band"))).toBeGreaterThanOrEqual(4.5);
    });

    it.each(["card", "background", "muted", "sidebar", "band"])(
        "shows the focus ring at 3:1 on %s (DS-A02)",
        (surface) => {
            expect(contrast(rgb("ring"), rgb(surface))).toBeGreaterThanOrEqual(3);
        },
    );

    it("has the sheet radius, the touch height, and a label as written", () => {
        for (const name of ["band", "band-foreground", "band-muted"])
            expect(css).toContain(`--color-${name}: var(--${name});`);
        expect(css).toContain("--radius-sheet: 1.75rem;");
        expect(css).toContain("--control-touch: 2.75rem;");
        expect(css).toContain("--text-label: 0.8125rem;");
        expect(css).not.toContain("--label-case");
    });

    it("shows the active mark of the sidebar at 3:1", () => {
        expect(contrast(rgb("sidebar-accent"), rgb("sidebar"))).toBeGreaterThanOrEqual(3);
    });

    it("has a light theme only, with the radius and both shadows", () => {
        expect(css).toContain("color-scheme: light;");
        expect(css).toContain("--radius: 0.375rem;");
        expect(css).toContain("--shadow-card: var(--shadow-card-value);");
        expect(css).toContain("--shadow-elevated: var(--shadow-elevated-value);");
        expect(css).not.toContain(".dark");
    });
});

describe("fonts (DS-T01, ADR 0021)", () => {
    const faces = [...css.matchAll(/@font-face\s*\{[^}]*\}/g)].map(([face]) => face);
    const files = faces.map((face) => /url\("([^"]+)"\)/.exec(face)?.[1] ?? "");

    it("ships Poppins in the weights of the type table and Inter for the digits, from the installed files", () => {
        expect([...new Set(files.map((file) => file.split("/").pop()))].sort()).toEqual(
            [
                ...[400, 600, 700].map((weight) => `inter-latin-${weight}-normal.woff2`),
                ...[400, 600, 700, 800, 900].flatMap((weight) => [
                    `poppins-latin-${weight}-normal.woff2`,
                    `poppins-latin-ext-${weight}-normal.woff2`,
                ]),
            ].sort(),
        );
        for (const file of files)
            expect(() => readFileSync(new URL(file, new URL("../src/", import.meta.url)))).not.toThrow();
    });

    it("swaps each font, and limits Inter to the ten digits", () => {
        for (const face of faces) expect(face).toContain("font-display: swap;");
        for (const face of faces.filter((f) => f.includes("inter-"))) expect(face).toContain("unicode-range: U+30-39;");
        expect(css).toMatch(/--font-mono: "HRIS Digits", "Poppins"/);
        expect(css).toMatch(/--font-sans: "Poppins"/);
    });
});
