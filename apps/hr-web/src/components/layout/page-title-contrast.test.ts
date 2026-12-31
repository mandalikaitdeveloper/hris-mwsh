import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { colorOf, contrast, over } from "../../../../../packages/ui/test/contrast";

const read = (path: string) => readFileSync(new URL(path, import.meta.url), "utf8");
const shared = read("../../../../../packages/ui/src/styles.css");
const source = read("./page-title.tsx");

// Each end of the gradient is a token with an opacity in percent, `from-primary` or `to-primary/80`.
const end = (side: "from" | "to") => new RegExp(`(?<![\\w-])${side}-([a-z-]+?)(?:/(\\d+))?(?=[\\s"])`).exec(source);

describe("gradient of the page title (DS-T09)", () => {
    it.each(["from", "to"] as const)("keeps 3:1 on the canvas at its %s end, as large text", (side) => {
        const [, name = "", percent = "100"] = end(side) ?? [];
        const canvas = colorOf(shared, "background");
        const color = over(colorOf(shared, name), Number(percent) / 100, canvas);
        expect(contrast(color, canvas)).toBeGreaterThanOrEqual(3);
    });
});
