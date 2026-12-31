import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, test } from "vitest";
import bodyFont from "../src/components/body-font";

const styles = readFileSync(join(import.meta.dirname, "../src/styles.css"), "utf8");
const faces = styles.match(/@font-face\s*{[^}]*}/g) ?? [];

test("the preload address is the file of the body text in styles.css: Poppins 400, latin", () => {
    const body = faces.find((face) => face.includes('"Poppins"') && face.includes("poppins-latin-400-normal.woff2"));
    expect(body).toContain("font-weight: 400");
    const file = /url\("\.\.\/([^"]+)"\)/.exec(body ?? "")?.[1];
    expect(file).toBeDefined();
    expect(bodyFont.endsWith(file ?? "missing")).toBe(true);
});
