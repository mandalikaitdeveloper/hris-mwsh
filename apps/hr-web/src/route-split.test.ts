import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, test } from "vitest";

const APP = join(import.meta.dirname, "app");

/** Each route file with a `pendingComponent`, and the file that it comes from. */
const pendingParts = readdirSync(APP, { recursive: true, encoding: "utf8" }).flatMap((file) => {
    if (!file.endsWith(".tsx")) return [];
    const text = readFileSync(join(APP, file), "utf8");
    const name = text.match(/pendingComponent: (\w+)/)?.[1];
    if (!name) return [];
    const source = text.match(new RegExp(`import \\{[^}]*\\b${name}\\b[^}]*\\} from "([^"]+)"`))?.[1];
    return [{ file, source }];
});

// The router splits `component` from the route file, but not `pendingComponent`: its file loads with every page.
test("FA16: a pending page comes from a file of its own, not from the page that it stands for", () => {
    expect(pendingParts.length).toBeGreaterThan(0);
    expect(pendingParts.filter(({ source }) => !source?.endsWith("-skeleton"))).toEqual([]);
});
