#!/usr/bin/env bun
// Decide which heavy jobs of .github/workflows/ci.yml a change needs (docs/testing/ci.md).
//   CI_BASE=<sha> CI_HEAD=<sha> bun scripts/ci-changes.ts   appends api=… and web=… to $GITHUB_OUTPUT
// A path that no rule names runs every job, so a new folder never skips CI by mistake.

import { appendFileSync } from "node:fs";

export interface Jobs {
    api: boolean;
    web: boolean;
}

/** The first rule that matches a path decides. */
const RULES: [RegExp, Jobs][] = [
    // The contract and the workspace entry of the API reach the web apps too.
    [/^apps\/api\/(?:openapi|package)\.json$/, { api: true, web: true }],
    [/^apps\/api\//, { api: true, web: false }],
    [/^(?:apps\/(?:hr|employee)-web|packages)\//, { api: false, web: true }],
    // Files that a gate reads. The job `repo` checks all other docs, skills, and scripts.
    [/^docs\/DESIGN\.md$/, { api: false, web: true }],
    [/^\.agents\/skills\/backend-verify\/scripts\//, { api: true, web: false }],
    [/^\.agents\/skills\/frontend-verify\/scripts\//, { api: false, web: true }],
    [/^scripts\/ci-changes\.ts$/, { api: true, web: true }],
    [/^(?:docs|scripts|\.agents|\.claude|\.gemini)\/|^[^/]+\.md$/, { api: false, web: false }],
];

const ALL: Jobs = { api: true, web: true };

/** `null` means that the list of changes is not known. */
export function neededJobs(paths: string[] | null): Jobs {
    if (paths === null || paths.length === 0) return ALL;
    const needed = paths.map((path) => RULES.find(([pattern]) => pattern.test(path))?.[1] ?? ALL);
    return { api: needed.some((jobs) => jobs.api), web: needed.some((jobs) => jobs.web) };
}

/** The changed paths, or `null` when the base does not exist (a new branch, or rewritten history). */
function changedPaths(base: string, head: string): string[] | null {
    const run = Bun.spawnSync(["git", "diff", "--name-only", "--no-renames", "-z", "--end-of-options", `${base}...${head}`], {
        stdout: "pipe",
        stderr: "inherit",
    });
    return run.exitCode === 0 ? run.stdout.toString().split("\0").filter(Boolean) : null;
}

if (import.meta.main) {
    const { CI_BASE: base = "", CI_HEAD: head = "", GITHUB_OUTPUT: output } = process.env;
    const paths = changedPaths(base, head);
    const jobs = neededJobs(paths);
    console.log(`${paths?.length ?? "unknown"} changed path(s): api=${jobs.api} web=${jobs.web}`);
    if (output) appendFileSync(output, `api=${jobs.api}\nweb=${jobs.web}\n`);
}
