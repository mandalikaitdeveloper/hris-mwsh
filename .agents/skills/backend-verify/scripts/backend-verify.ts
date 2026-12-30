#!/usr/bin/env bun
// Backend quality gate (backend-verify). Runs the steps of AGENTS.md → Definition of done (backend) in order and stops
// at the first failure. Prints each command before it runs and a summary at the end.
//
//   bun .agents/skills/backend-verify/scripts/backend-verify.ts [--skip a,b | --only a,b]
//
// Exit codes: 0 = all selected steps passed, 1 = a step failed, 2 = bad arguments or no apps/api.

import { spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, "..", "..", "..", "..");

type Step = { id: string; rules: string; cwd: string; commands: string[][] };

const api = "apps/api";
export const STEPS: Step[] = [
    { id: "lint", rules: "G01–G15", cwd: api, commands: [["golangci-lint", "run", "./..."], ["golangci-lint", "fmt", "--diff"]] },
    // Before the tests: old generated code gives confusing test failures.
    { id: "sqlc", rules: "D06", cwd: api, commands: [["go", "tool", "sqlc", "diff"]] },
    { id: "test", rules: "T01–T11", cwd: api, commands: [["go", "test", "-race", "./..."]] },
    { id: "vuln", rules: "S08", cwd: api, commands: [["govulncheck", "./..."]] },
    {
        id: "openapi",
        rules: "H07",
        cwd: ".",
        commands: [
            ["bun", "turbo", "run", "openapi", "--filter=@hris/api"],
            ["git", "diff", "--stat", "--", "apps/api/openapi.json"],
        ],
    },
    { id: "web", rules: "H06", cwd: ".", commands: [["bun", "turbo", "run", "check", "--filter=...@hris/api"]] },
    { id: "rules", rules: "A01–A04, H08, S01", cwd: ".", commands: [["bun", join(here, "check-backend-rules.ts")]] },
];

/** Returns the selected step ids, or an error text. */
export const select = (argv: string[]): string[] | string => {
    const all = STEPS.map((s) => s.id);
    const lists: Record<string, string[]> = {};
    for (let i = 0; i < argv.length; i += 2) {
        const flag = argv[i] ?? "";
        const value = argv[i + 1];
        if ((flag !== "--skip" && flag !== "--only") || !value || value.startsWith("--")) return `unknown argument ${flag}`;
        lists[flag] = value.split(",").map((s) => s.trim());
    }
    if (lists["--skip"] && lists["--only"]) return "use --only or --skip, not both";
    const wrong = Object.values(lists).flat().find((id) => !all.includes(id));
    if (wrong !== undefined) return `unknown step ${wrong}; steps: ${all.join(", ")}`;
    return all.filter((id) => (lists["--only"] ? lists["--only"].includes(id) : !lists["--skip"]?.includes(id)));
};

const main = (): void => {
    const selected = select(process.argv.slice(2));
    if (typeof selected === "string") {
        console.error(`backend-verify: ${selected}`);
        process.exit(2);
    }
    if (!existsSync(join(root, api))) {
        console.error("backend-verify: apps/api does not exist yet; nothing to verify");
        process.exit(2);
    }
    const results: string[] = [];
    const finish = (code: number): never => {
        console.log(`\nBackend verification:\n${results.map((r) => `- ${r}`).join("\n")}`);
        process.exit(code);
    };
    for (const step of STEPS) {
        if (!selected.includes(step.id)) {
            results.push(`${step.id} ⏭️ skipped`);
            continue;
        }
        for (const [program = "", ...args] of step.commands) {
            console.log(`\n$ ${[program, ...args].join(" ")}   (${step.cwd})`);
            const r = spawnSync(program, args, { cwd: join(root, step.cwd), stdio: "inherit" });
            if (r.error || r.status !== 0) {
                results.push(`${step.id} ❌ ${r.error ? `${program} could not start: ${r.error.message}` : "failed"} (${step.rules})`);
                finish(1);
            }
        }
        results.push(`${step.id} ✅`);
    }
    finish(0);
};

if (import.meta.main) main();
