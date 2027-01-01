#!/usr/bin/env bun
// Release `dev` to `staging`, and `staging` to `main` (docs/architecture/0026-release-branches.md).
//   bun scripts/release.ts staging [--push]   commit the release tree of origin/dev on top of origin/staging
//   bun scripts/release.ts main [--push]      move main to the commit of origin/staging
// Without --push it only prints the result. It never changes the checkout and never forces a push.

import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

/** The paths that build and run the apps. Every other path stays on `dev`. A folder ends with `/`. */
export const RELEASE_PATHS = [
    ".gitignore",
    ".prettierignore",
    ".prettierrc.json",
    "apps/",
    "bun.lock",
    "eslint.config.js",
    "package.json",
    "packages/",
    "tsconfig.base.json",
    "turbo.json",
];

/** Files inside the release paths that need a file outside them. */
const EXCLUDED = new Set(["packages/ui/test/tokens.test.ts"]); // reads docs/DESIGN.md

export interface Release {
    commit: string;
    /** False when the target branch already holds this content. */
    changed: boolean;
}

interface GitOptions {
    input?: string;
    env?: Record<string, string>;
}

function git(cwd: string, args: string[], { input = "", env = {} }: GitOptions = {}): string {
    const run = Bun.spawnSync(["git", ...args], { cwd, stdin: Buffer.from(input), stdout: "pipe", stderr: "pipe", env: { ...process.env, ...env } });
    if (run.exitCode !== 0) throw new Error(`git ${args[0]} failed: ${run.stderr.toString().trim()}`);
    return run.stdout.toString().trim();
}

function isAncestor(cwd: string, older: string, newer: string): boolean {
    return Bun.spawnSync(["git", "merge-base", "--is-ancestor", older, newer], { cwd }).exitCode === 0;
}

/** Write the release tree of `commit` through a temporary index, and return its id. */
function writeReleaseTree(cwd: string, commit: string): string {
    // `<mode> <type> <oid>\t<path>`, NUL-delimited: git never quotes a name in this form.
    const entries = git(cwd, ["ls-tree", "-r", "-z", "--full-tree", commit])
        .split("\0")
        .filter((entry) => {
            const path = entry.slice(entry.indexOf("\t") + 1);
            return !EXCLUDED.has(path) && RELEASE_PATHS.some((allowed) => (allowed.endsWith("/") ? path.startsWith(allowed) : path === allowed));
        });
    for (const allowed of RELEASE_PATHS) {
        if (!entries.some((entry) => entry.slice(entry.indexOf("\t") + 1).startsWith(allowed))) throw new Error(`origin/dev has no ${allowed}`);
    }
    const scratch = mkdtempSync(join(tmpdir(), "hris-release-"));
    try {
        const env = { GIT_INDEX_FILE: join(scratch, "index") };
        git(cwd, ["update-index", "-z", "--index-info"], { input: entries.map((entry) => `${entry}\0`).join(""), env });
        return git(cwd, ["write-tree"], { env });
    } finally {
        rmSync(scratch, { recursive: true, force: true });
    }
}

export function releaseStaging(cwd: string, push: boolean): Release {
    git(cwd, ["fetch", "--quiet", "origin"]);
    const dev = git(cwd, ["rev-parse", "refs/remotes/origin/dev"]);
    const staging = git(cwd, ["rev-parse", "refs/remotes/origin/staging"]);
    const tree = writeReleaseTree(cwd, dev);
    if (tree === git(cwd, ["rev-parse", `${staging}^{tree}`])) return { commit: staging, changed: false };
    const message = `chore(release): snapshot of dev ${dev.slice(0, 7)}\n\nSource: ${dev}\n`;
    const commit = git(cwd, ["commit-tree", tree, "-p", staging], { input: message });
    if (push) git(cwd, ["push", "--quiet", "origin", `${commit}:refs/heads/staging`]);
    return { commit, changed: true };
}

export function releaseMain(cwd: string, push: boolean): Release {
    git(cwd, ["fetch", "--quiet", "origin"]);
    const staging = git(cwd, ["rev-parse", "refs/remotes/origin/staging"]);
    const main = git(cwd, ["rev-parse", "refs/remotes/origin/main"]);
    if (main === staging) return { commit: main, changed: false };
    if (!isAncestor(cwd, main, staging)) throw new Error("main is not a fast-forward of staging: main has a commit that staging does not have");
    if (push) git(cwd, ["push", "--quiet", "origin", `${staging}:refs/heads/main`]);
    return { commit: staging, changed: true };
}

if (import.meta.main) {
    const [target, flag, ...rest] = process.argv.slice(2);
    if ((target !== "staging" && target !== "main") || (flag !== undefined && flag !== "--push") || rest.length > 0) {
        console.error("Usage: bun scripts/release.ts <staging|main> [--push]");
        process.exit(1);
    }
    try {
        const push = flag === "--push";
        const cwd = process.cwd();
        git(cwd, ["fetch", "--quiet", "origin"]);
        const old = git(cwd, ["rev-parse", `refs/remotes/origin/${target}`]);
        const { commit, changed } = target === "staging" ? releaseStaging(cwd, push) : releaseMain(cwd, push);
        if (!changed) {
            console.log(`release: ${target} is up to date (${commit.slice(0, 9)})`);
        } else {
            console.log(git(cwd, ["diff", "--stat", old, commit]));
            console.log(`release: ${target} ${old.slice(0, 9)} -> ${commit.slice(0, 9)} ${push ? "pushed" : "(not pushed; add --push)"}`);
        }
    } catch (error) {
        console.error(`release: ${error instanceof Error ? error.message : String(error)}`);
        process.exit(1);
    }
}
