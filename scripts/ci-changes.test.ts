import { expect, test } from "bun:test";
import { neededJobs } from "./ci-changes";

const both = { api: true, web: true };
const none = { api: false, web: false };

test.each<[string, { api: boolean; web: boolean }]>([
    ["apps/api/internal/app/config.go", { api: true, web: false }],
    ["apps/api/migrations/20270101000000_x.sql", { api: true, web: false }],
    ["apps/api/openapi.json", both],
    ["apps/api/package.json", both],
    ["apps/hr-web/src/app/index.tsx", { api: false, web: true }],
    ["apps/employee-web/package.json", { api: false, web: true }],
    ["packages/ui/src/index.ts", { api: false, web: true }],
    ["docs/testing/ci.md", none],
    ["AGENTS.md", none],
    ["scripts/release.ts", none],
    [".agents/skills/rbac/SKILL.md", none],
    // These files look like docs, but a gate reads them.
    ["docs/DESIGN.md", { api: false, web: true }],
    [".agents/skills/backend-verify/scripts/check-backend-rules.ts", { api: true, web: false }],
    [".agents/skills/frontend-verify/scripts/verify-greps.ts", { api: false, web: true }],
    ["scripts/ci-changes.ts", both],
    [".github/workflows/ci.yml", both],
    ["bun.lock", both],
    ["turbo.json", both],
    ["apps/new-app/main.ts", both],
    ["new-folder/file.txt", both],
])("%s", (path, jobs) => {
    expect(neededJobs([path])).toEqual(jobs);
});

test("one path that needs a job is enough", () => {
    expect(neededJobs(["docs/a.md", "apps/api/go.mod", "packages/ui/a.ts"])).toEqual(both);
});

test("an unknown or an empty list of changes runs every job", () => {
    expect(neededJobs(null)).toEqual(both);
    expect(neededJobs([])).toEqual(both);
});
