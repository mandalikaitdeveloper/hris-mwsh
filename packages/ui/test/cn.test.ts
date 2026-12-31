import { describe, expect, it } from "vitest";
import { cn } from "../src/cn";

describe("cn with the text sizes of DESIGN.md → Typography", () => {
    it.each(["title", "body", "field", "label", "help"])("keeps a color beside text-%s", (size) => {
        expect(cn("text-muted-foreground", `text-${size}`)).toBe(`text-muted-foreground text-${size}`);
        expect(cn(`text-${size}`, "text-destructive")).toBe(`text-${size} text-destructive`);
    });

    it("lets the later size win", () => {
        expect(cn("text-sm", "text-body")).toBe("text-body");
        expect(cn("text-body", "text-xs")).toBe("text-xs");
    });
});
