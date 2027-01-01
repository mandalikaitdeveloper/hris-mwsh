import { afterAll, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";

const scratch = mkdtempSync(join(tmpdir(), "verify-bundle-"));
afterAll(() => rmSync(scratch, { recursive: true, force: true }));
const script = join(import.meta.dir, "verify-bundle.ts");

const MANIFEST = `export const tsrStartManifest = () => ({ routes: {
    __root__: { children: ["/(app)"], preloads: ["/assets/index.js"] },
    "/(app)": { children: ["/(app)/a"], preloads: [] },
    "/(app)/a": { preloads: ["/assets/a.js", "/assets/index.js"] },
} });`;
/** Hex of random bytes: gzip halves it, so the size is predictable. */
const noise = (kb: number) => Array.from({ length: kb }, () => Buffer.from(crypto.getRandomValues(new Uint8Array(1024))).toString("hex")).join("");

function run(files: Record<string, string>) {
    const root = mkdtempSync(join(scratch, "case-"));
    for (const [path, content] of Object.entries(files)) {
        mkdirSync(dirname(join(root, path)), { recursive: true });
        writeFileSync(join(root, path), content);
    }
    const { exitCode, stdout } = Bun.spawnSync(["bun", script, "--root", root]);
    return { code: exitCode, out: stdout.toString() };
}
const APP = "apps/employee-web";
const app = (more: Record<string, string> = {}) => ({
    [`${APP}/vite.config.ts`]: "",
    [`${APP}/src/server/env.ts`]: "z.object({ WEB_SERVER_SECRET: z.string() })",
    [`${APP}/.output/server/_tanstack-start-manifest_v-x.mjs`]: MANIFEST,
    [`${APP}/.output/public/assets/index.js`]: noise(100),
    [`${APP}/.output/public/assets/a.js`]: "export {};",
    ...more,
});

test("skips when no web app exists, and asks for a build when one does", () => {
    expect(run({}).code).toBe(0);
    const { code, out } = run({ [`${APP}/vite.config.ts`]: "" });
    expect(out).toContain("Run the build first");
    expect(code).toBe(1);
});

test("counts a shared file once and passes below the budget", () => {
    const { code, out } = run(app());
    expect(out).toMatch(/\/\(app\)\/a: 1\d\d KB of 240 KB/);
    expect(code).toBe(0);
});

test("fails above the budget", () => {
    const { code, out } = run(app({ [`${APP}/.output/public/assets/a.js`]: noise(200) }));
    expect(out).toContain("(FA16)");
    expect(code).toBe(1);
});

test("fails for a server variable or a source map in a public file", () => {
    const { code, out } = run(
        app({
            [`${APP}/.output/public/assets/a.js`]: 'const x = "WEB_SERVER_SECRET";',
            [`${APP}/.output/public/assets/a.js.map`]: "{}",
        }),
    );
    expect(out).toContain("holds the server variable WEB_SERVER_SECRET");
    expect(out).toContain("public source map");
    expect(code).toBe(1);
});

test("measures a page below a layout that the manifest leaves out", () => {
    // A route without a component, such as `(auth)`, is named as a child and has no entry of its own.
    const manifest = MANIFEST.replace('children: ["/(app)"]', 'children: ["/(app)", "/(auth)"]').replace(
        "} });",
        '"/(auth)/login": { preloads: ["/assets/login.js"] } } });',
    );
    const { code, out } = run(
        app({
            [`${APP}/.output/server/_tanstack-start-manifest_v-x.mjs`]: manifest,
            [`${APP}/.output/public/assets/login.js`]: noise(200),
        }),
    );
    expect(out).toMatch(/\/\(auth\)\/login: 3\d\d KB of 240 KB/);
    expect(code).toBe(1);
});
