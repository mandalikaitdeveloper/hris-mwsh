import { afterEach, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { RELEASE_PATHS, releaseMain, releaseStaging } from "./release";

const roots: string[] = [];
afterEach(() => roots.splice(0).forEach((root) => rmSync(root, { recursive: true, force: true })));

/** A checkout on `dev` with a bare `origin`, where `staging` and `main` hold an empty first release. */
function repo() {
    const root = mkdtempSync(join(tmpdir(), "release-"));
    roots.push(root);
    const cwd = join(root, "work");
    mkdirSync(cwd);
    const git = (...args: string[]): string => {
        const run = Bun.spawnSync(["git", ...args], { cwd, stdout: "pipe", stderr: "pipe" });
        if (run.exitCode !== 0) throw new Error(run.stderr.toString());
        return run.stdout.toString().trim();
    };
    const write = (path: string, text: string) => {
        mkdirSync(dirname(join(cwd, path)), { recursive: true });
        writeFileSync(join(cwd, path), text);
    };
    const land = (message: string) => {
        git("add", "-A");
        git("commit", "-q", "-m", message);
        git("push", "-q", "origin", "dev");
    };
    git("init", "-q", "-b", "dev");
    git("config", "user.name", "t");
    git("config", "user.email", "t@example.invalid");
    git("init", "-q", "--bare", join(root, "origin.git"));
    git("remote", "add", "origin", join(root, "origin.git"));
    for (const path of RELEASE_PATHS) write(path.endsWith("/") ? `${path}a.ts` : path, "1\n");
    for (const path of ["docs/a.md", ".agents/a.md", "scripts/a.ts", "AGENTS.md", "new-internal/a.md"]) write(path, "1\n");
    write("packages/ui/test/tokens.test.ts", "1\n");
    land("chore: base");
    const empty = git("commit-tree", git("hash-object", "-t", "tree", "-w", "/dev/null"), "-m", "first release");
    git("push", "-q", "origin", `${empty}:refs/heads/staging`, `${empty}:refs/heads/main`);
    const remote = (branch: string) => git("ls-remote", "origin", `refs/heads/${branch}`).split("\t")[0] ?? "";
    return { cwd, git, write, land, remote, empty };
}

test("staging gets only the allowed paths, on top of the last staging commit", () => {
    const { cwd, git, remote, empty } = repo();
    const result = releaseStaging(cwd, true);
    expect(result.changed).toBe(true);
    expect(remote("staging")).toBe(result.commit);
    expect(git("rev-parse", `${result.commit}^`)).toBe(empty);
    const files = git("ls-tree", "-r", "--name-only", result.commit).split("\n").sort();
    expect(files).toEqual(RELEASE_PATHS.map((path) => (path.endsWith("/") ? `${path}a.ts` : path)).sort());
    expect(git("log", "-1", "--format=%B", result.commit)).toContain(git("rev-parse", "origin/dev"));
});

test("a release reads origin/dev and leaves the checkout alone", () => {
    const { cwd, git, write } = repo();
    write("apps/a.ts", "not committed\n");
    write("apps/staged.ts", "staged\n");
    git("add", "apps/staged.ts");
    const before = git("status", "--porcelain");
    const { commit } = releaseStaging(cwd, true);
    expect(git("show", `${commit}:apps/a.ts`)).toBe("1");
    expect(git("status", "--porcelain")).toBe(before);
    expect(git("branch", "--show-current")).toBe("dev");
});

test("nothing is pushed without the flag", () => {
    const { cwd, remote, empty } = repo();
    releaseStaging(cwd, false);
    expect(remote("staging")).toBe(empty);
    releaseStaging(cwd, true);
    releaseMain(cwd, false);
    expect(remote("main")).toBe(empty);
});

test("a dev change outside the allowed paths makes no release", () => {
    const { cwd, write, land, remote } = repo();
    const first = releaseStaging(cwd, true);
    write("docs/a.md", "2\n");
    land("docs: change");
    const second = releaseStaging(cwd, true);
    expect(second).toEqual({ commit: first.commit, changed: false });
    expect(remote("staging")).toBe(first.commit);
});

test("a file deleted on dev leaves the next release", () => {
    const { cwd, git, write, land } = repo();
    write("apps/b.ts", "1\n");
    land("feat: add");
    releaseStaging(cwd, true);
    git("rm", "-q", "apps/b.ts");
    land("feat: remove");
    const { commit } = releaseStaging(cwd, true);
    expect(git("ls-tree", "-r", "--name-only", commit)).not.toContain("apps/b.ts");
});

test("a missing allowed path stops the release", () => {
    const { cwd, git, land } = repo();
    git("rm", "-q", "turbo.json");
    land("chore: remove");
    expect(() => releaseStaging(cwd, true)).toThrow("turbo.json");
});

test("main moves to the staging commit", () => {
    const { cwd, remote } = repo();
    const { commit } = releaseStaging(cwd, true);
    expect(releaseMain(cwd, true)).toEqual({ commit, changed: true });
    expect(remote("main")).toBe(commit);
    expect(releaseMain(cwd, true)).toEqual({ commit, changed: false });
});

test("main refuses a staging branch that does not contain it", () => {
    const { cwd, git, remote, empty } = repo();
    const other = git("commit-tree", `${empty}^{tree}`, "-p", empty, "-m", "a commit made on main");
    git("push", "-q", "origin", `${other}:refs/heads/main`);
    releaseStaging(cwd, true);
    expect(() => releaseMain(cwd, true)).toThrow("fast-forward");
    expect(remote("main")).toBe(other);
});
