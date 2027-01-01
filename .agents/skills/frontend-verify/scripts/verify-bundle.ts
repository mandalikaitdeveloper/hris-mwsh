#!/usr/bin/env bun
// Checks the production build of each web app (frontend-verify step 3b). Exits 1 on a finding. Run it after the build.
//
//   bun .agents/skills/frontend-verify/scripts/verify-bundle.ts [--root <dir>]
//
// 1. FA16: the JavaScript that one route loads at its start, gzip, stays below the budget of its app.
// 2. FS05: no name of a server variable (src/server/env.ts) and no source map is in a public file.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { gzipSync } from "node:zlib";

/** KB, gzip. Measured start on 2026-12-31: 201 KB for the sign-in page and 216 KB for a list with a form. */
const BUDGET_KB: Record<string, number> = { "hr-web": 300, "employee-web": 240 };

const rootFlag = process.argv.indexOf("--root");
const rootArg = rootFlag === -1 ? undefined : process.argv[rootFlag + 1];
if (rootFlag !== -1 && (!rootArg || rootArg.startsWith("--"))) {
    console.error("--root needs a directory");
    process.exit(2);
}
const root = rootArg ? resolve(rootArg) : resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");

type Route = { children?: string[]; preloads?: string[] };
const list = (dir: string) => (existsSync(dir) ? readdirSync(dir, { recursive: true, encoding: "utf8" }) : []);

/** Every route with a page of its own, and the files from the root down to it. */
function pages(routes: Record<string, Route>, id = "__root__", above: string[] = []): [string, string[]][] {
    const route = routes[id];
    if (!route) return [];
    const files = [...new Set([...above, ...(route.preloads ?? [])])];
    if (!route.children?.length) return [[id, files]];
    return route.children.flatMap((child) => pages(routes, child, files));
}

async function checkApp(app: string): Promise<string[]> {
    const dir = join(root, "apps", app);
    const publicDir = join(dir, ".output/public");
    const server = join(dir, ".output/server");
    const manifest = list(server).find((name) => /_tanstack-start-manifest[^/]*\.mjs$/.test(name));
    if (!manifest) return [`${app}: no production build found. Run the build first`];
    const { tsrStartManifest } = await import(pathToFileURL(join(server, manifest)).href);

    const size = (file: string) => gzipSync(readFileSync(join(publicDir, file))).length;
    const budget = BUDGET_KB[app] ?? 300;
    const problems: string[] = [];
    const routes: Record<string, Route> = tsrStartManifest().routes;
    // The manifest leaves out a layout without a component, so the walk from the root misses the pages below it.
    const named = new Set(Object.values(routes).flatMap((route) => route.children ?? []));
    const rootFiles = routes.__root__?.preloads ?? [];
    const lost = Object.keys(routes).filter((id) => id !== "__root__" && !named.has(id));
    for (const [route, files] of [...pages(routes), ...lost.flatMap((id) => pages(routes, id, rootFiles))]) {
        const kb = Math.round(files.filter((file) => file.endsWith(".js")).reduce((sum, file) => sum + size(file), 0) / 1024);
        console.log(`${app} ${route}: ${kb} KB of ${budget} KB`);
        if (kb > budget) problems.push(`${app} ${route}: ${kb} KB of JavaScript, budget ${budget} KB (FA16)`);
    }

    const envFile = join(dir, "src/server/env.ts");
    const names = existsSync(envFile) ? (readFileSync(envFile, "utf8").match(/\b[A-Z][A-Z0-9]*_[A-Z0-9_]+\b(?=\s*:)/g) ?? []) : [];
    for (const file of list(publicDir)) {
        if (file.endsWith(".map")) problems.push(`${app}: public source map ${file} (FS05)`);
        if (!/\.(js|css|html|json|webmanifest)$/.test(file)) continue;
        const text = readFileSync(join(publicDir, file), "utf8");
        for (const name of names) if (text.includes(name)) problems.push(`${app}: ${file} holds the server variable ${name} (FS05)`);
    }
    return problems;
}

const appsDir = join(root, "apps");
const apps = (existsSync(appsDir) ? readdirSync(appsDir) : []).filter((name) => existsSync(join(appsDir, name, "vite.config.ts")));
if (apps.length === 0) {
    console.log("verify-bundle: SKIPPED, nothing to check: no web app exists yet");
    process.exit(0);
}
const problems = (await Promise.all(apps.sort().map(checkApp))).flat();
for (const problem of problems) console.log(`  ${problem}`);
console.log(problems.length ? `verify-bundle: ${problems.length} finding(s)` : `verify-bundle: ok (${apps.join(", ")})`);
process.exit(problems.length ? 1 : 0);
