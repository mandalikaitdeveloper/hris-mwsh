import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { colorOf, contrast } from "../../../../../packages/ui/test/contrast";

const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");
const shared = read("../../../../../packages/ui/src/styles.css");
const own = read("../../styles.css");
const employee = read("../../../../employee-web/src/styles.css");

const rule = (selector: string) => new RegExp(`^\\.${selector} \\{([^}]*)\\}`, "m").exec(own)?.[1] ?? "";
const token = (selector: string) => /(?<![\w-])color: var\(--([a-z-]+)\);/.exec(rule(selector))?.[1] ?? "";

describe("field label of hr-web (DS-T09)", () => {
    it("is 11px, extra bold, and uppercase by CSS", () => {
        expect(rule("field-label")).toContain("font-size: 0.6875rem;");
        expect(rule("field-label")).toContain("font-weight: 800;");
        expect(rule("field-label")).toContain("text-transform: uppercase;");
    });

    it.each(["card", "background"])("reaches 4.5:1 on %s", (surface) => {
        expect(contrast(colorOf(shared, token("field-label")), colorOf(shared, surface))).toBeGreaterThanOrEqual(4.5);
    });

    it("has a red required mark that reaches 4.5:1", () => {
        expect(token("field-required")).toBe("destructive");
        expect(contrast(colorOf(shared, "destructive"), colorOf(shared, "card"))).toBeGreaterThanOrEqual(4.5);
    });

    it("stays out of employee-web and of the shared styles, so employee-web keeps its labels", () => {
        for (const css of [employee, shared]) expect(css).not.toMatch(/field-(label|required)/);
    });
});
