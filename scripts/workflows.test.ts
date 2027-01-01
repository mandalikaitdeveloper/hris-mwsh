import { expect, test } from "bun:test";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

interface Job {
    needs?: string | string[];
    permissions?: unknown;
    "timeout-minutes"?: number;
    steps?: { uses?: string }[];
}
interface Workflow {
    on: Record<string, unknown>;
    permissions?: unknown;
    jobs: Record<string, Job>;
}

const folder = join(import.meta.dir, "..", ".github", "workflows");
const files = readdirSync(folder).map((name) => {
    const text = readFileSync(join(folder, name), "utf8");
    return { name, text, workflow: Bun.YAML.parse(text) as Workflow };
});

// The repository is public: a pull request of a stranger runs these files.
test.each(files)("$name is safe for a pull request of a stranger", ({ text, workflow }) => {
    expect(Object.keys(workflow.on)).not.toContain("pull_request_target");
    expect(text).not.toMatch(/\bsecrets\b/);
    expect(workflow.permissions).toEqual({ contents: "read" });
    for (const job of Object.values(workflow.jobs)) expect(job.permissions).toBeUndefined();
});

test.each(files)("$name pins each action to a commit and limits each job", ({ workflow }) => {
    for (const job of Object.values(workflow.jobs)) {
        expect(job["timeout-minutes"]).toBeNumber();
        for (const step of job.steps ?? []) if (step.uses) expect(step.uses).toMatch(/^[\w.-]+\/[\w./-]+@[0-9a-f]{40}$/);
    }
});

test("ci-ok waits for every other job of ci.yml", () => {
    const ci = files.find((file) => file.name === "ci.yml");
    const { "ci-ok": last, ...others } = ci?.workflow.jobs ?? {};
    expect([last?.needs ?? []].flat().sort()).toEqual(Object.keys(others).sort());
});
