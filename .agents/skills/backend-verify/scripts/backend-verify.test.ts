import { expect, test } from "bun:test";
import { select, STEPS } from "./backend-verify.ts";

test("without arguments every step runs, in order", () => {
    expect(select([])).toEqual(STEPS.map((s) => s.id));
});

test("--only and --skip select steps and keep the order", () => {
    expect(select(["--only", "test,lint"])).toEqual(["lint", "test"]);
    expect(select(["--skip", "vuln, web"])).toEqual(["lint", "sqlc", "test", "openapi", "rules"]);
});

test("a wrong argument is refused, not ignored", () => {
    expect(select(["--only", "tests"])).toContain("unknown step tests");
    expect(select(["--fast"])).toContain("unknown argument");
    expect(select(["--only"])).toContain("unknown argument");
    expect(select(["--only", "lint", "--skip", "web"])).toContain("not both");
});
