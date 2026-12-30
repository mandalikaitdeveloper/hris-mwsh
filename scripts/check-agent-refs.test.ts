import { describe, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { checkAgentRefs } from "./check-agent-refs";

function repo(files: Record<string, string>): string {
  const root = mkdtempSync(join(tmpdir(), "agent-refs-"));
  const base = {
    "package.json": JSON.stringify({ scripts: { check: "turbo run check" } }),
    ".agents/skills/backend-verify/SKILL.md": "---\nname: backend-verify\n---\n",
    "AGENTS.md": "`backend-verify`",
  };
  for (const [path, text] of Object.entries({ ...base, ...files })) {
    mkdirSync(dirname(join(root, path)), { recursive: true });
    writeFileSync(join(root, path), text);
  }
  return root;
}
const check = (files: Record<string, string>, skills = 1) =>
  checkAgentRefs(repo(files), { skills }).map((p) => `${p.file}:${p.line} ${p.message}`);

describe("check-agent-refs", () => {
  test("a clean repo has no problem", () => {
    expect(check({ "docs/a.md": "Read `AGENTS.md` and run `bun run check`." })).toEqual([]);
  });
  test("a path that does not exist is a problem", () => {
    expect(check({ "docs/a.md": "x\nSee `docs/missing.md`." })).toEqual([
      "docs/a.md:2 path not found: docs/missing.md",
    ]);
  });
  test("the bytes of an image are not text", () => {
    const word = ["klin", "ik"].join("");
    expect(check({ "docs/a.png": `PNG ${word}` })).toEqual([]);
    expect(check({ "docs/a.md": word })).toHaveLength(1);
  });
  test("a docs branch name is not a path, the same text elsewhere is", () => {
    expect(check({ "docs/a.md": "Job: docs · Branch: `docs/new-rules`" })).toEqual([]);
    expect(check({ "docs/a.md": "See `docs/new-rules`" })).toEqual(["docs/a.md:1 path not found: docs/new-rules"]);
  });
  test("a line suffix, a section, and a trailing slash still name the path", () => {
    expect(check({ "docs/a.md": "`docs/a.md:12` `docs/a.md` `docs/`" })).toEqual([]);
  });
  test("placeholders and globs are examples, not paths", () => {
    expect(check({ "docs/a.md": "`docs/modules/<module>/` `apps/*/x` `docs/{a,b}.md`" })).toEqual([]);
  });
  test("a planned path passes until it exists", () => {
    const planned = JSON.stringify({ paths: ["apps/web/src/lib/"] });
    const doc = { "docs/a.md": "`apps/web/src/lib/x/`", "scripts/planned-paths.json": planned };
    expect(check(doc)).toEqual([]);
    expect(check({ ...doc, "apps/web/src/lib/x/x.ts": "" })).toEqual([
      "scripts/planned-paths.json:1 planned path exists now, remove it: apps/web/src/lib/",
    ]);
  });
  test("the parent folder of a planned path passes, a sibling does not", () => {
    const planned = JSON.stringify({ paths: ["apps/api"] });
    const file = { "scripts/planned-paths.json": planned };
    expect(check({ ...file, "docs/a.md": "`apps/` `apps/api/cmd/`" })).toEqual([]);
    expect(check({ ...file, "docs/a.md": "`apps/apix/`" })).toEqual(["docs/a.md:1 path not found: apps/apix/"]);
  });
  test("a planned script passes until it exists", () => {
    const file = (name: string) => ({ "scripts/planned-paths.json": JSON.stringify({ scripts: [name] }) });
    expect(check({ ...file("lint:web"), "docs/a.md": "bun run lint:web" })).toEqual([]);
    expect(check(file("check"))).toEqual(["scripts/planned-paths.json:1 planned script exists now, remove it: check"]);
  });
  test("an unknown package script is a problem", () => {
    expect(check({ "docs/a.md": "```bash\nbun run nope\n```" })).toEqual([
      "docs/a.md:2 package script not found: nope",
    ]);
  });
  test("--cwd reads the scripts of that package", () => {
    const pkg = { "apps/api/package.json": JSON.stringify({ scripts: { migrate: "x" } }) };
    expect(check({ ...pkg, "docs/a.md": "bun run --cwd apps/api migrate" })).toEqual([]);
    expect(check({ ...pkg, "docs/a.md": "bun run --cwd apps/api nope" })).toEqual([
      "docs/a.md:1 package script not found: nope",
    ]);
  });
  test("a script file that does not exist is a problem", () => {
    expect(check({ "docs/a.md": "bun scripts/nope.ts --x" })).toEqual([
      "docs/a.md:1 path not found: scripts/nope.ts",
    ]);
  });
  test("a path that leaves the repo is a problem, also when it exists", () => {
    expect(check({ "docs/a.md": "`docs/../../`" })).toEqual(["docs/a.md:1 path leaves the repo: docs/../../"]);
    expect(check({ "docs/a.md": "`docs/../AGENTS.md`" })).toEqual([]);
  });
  test("an order to load a skill is checked for every prefix", () => {
    expect(check({ "docs/a.md": "Load `design-bord`." })).toEqual(["docs/a.md:1 skill not found: design-bord"]);
    expect(check({ "docs/a.md": "Load the `orca-cli` skill. A `well-known` word is no skill." })).toEqual([]);
  });
  test("an unknown skill name is a problem", () => {
    expect(check({ "docs/a.md": "Load `frontend-nope`." })).toEqual(["docs/a.md:1 skill not found: frontend-nope"]);
  });
  test("a skill that AGENTS.md does not list, and a wrong count, are problems", () => {
    const files = { ".agents/skills/bug-fix/SKILL.md": "" };
    expect(check(files, 3)).toEqual([
      "AGENTS.md:1 skill not listed: bug-fix",
      "AGENTS.md:1 expected 3 skills, found 2",
    ]);
  });
  test("leftovers of another project are problems, lesson ids are not", () => {
    const word = ["klin", "ik"].join("");
    expect(check({ "docs/a.md": `x ${word}\nrule (L012)` })).toEqual([`docs/a.md:1 forbidden word: ${word}`]);
  });
  test("the upstream text of a vendored skill is not checked, its SOURCE.md is", () => {
    const files = {
      "AGENTS.md": "`backend-verify` `lessons-learned`",
      ".agents/skills/lessons-learned/SKILL.md": "`docs/missing.md`",
      ".agents/skills/lessons-learned/SOURCE.md": "`docs/missing.md`",
      "docs/lessons/lessons.mjs": ["klin", "ik"].join(""),
      "docs/lessons/L001-x.md": "`docs/missing.md`",
    };
    expect(check(files, 2).sort()).toEqual([
      ".agents/skills/lessons-learned/SOURCE.md:1 path not found: docs/missing.md",
      "docs/lessons/L001-x.md:1 path not found: docs/missing.md",
    ]);
  });
  test("a rule id that no catalog defines is a problem", () => {
    const catalogs = {
      ".agents/skills/backend-dev-flow/references/rules.md": "| S09 | x |",
      ".agents/skills/frontend-dev-flow/references/rules.md": "| FA02 | x |",
      "AGENTS.md": "`backend-verify` `backend-dev-flow` `frontend-dev-flow`",
    };
    expect(check({ ...catalogs, "docs/a.md": "S09 and FA02, DS-C08" }, 3)).toEqual([]);
    expect(check({ ...catalogs, "docs/a.md": "S99 and FA77" }, 3)).toEqual([
      "docs/a.md:1 rule not defined: S99",
      "docs/a.md:1 rule not defined: FA77",
    ]);
    expect(check({ "docs/a.md": "S99" })).toEqual([]);
  });
  test("a task number of a plan is no rule of the T group, elsewhere it is", () => {
    const files = {
      ".agents/skills/backend-dev-flow/references/rules.md": "| T01 | x |\n| S09 | x |",
      ".agents/skills/frontend-dev-flow/references/rules.md": "| FA02 | x |",
      "AGENTS.md": "`backend-verify` `backend-dev-flow` `frontend-dev-flow`",
    };
    expect(check({ ...files, "docs/plans/a.md": "| T16 | be | T15 |" }, 3)).toEqual([]);
    expect(check({ ...files, "docs/plans/a.md": "| T16 | S99 |" }, 3)).toEqual(["docs/plans/a.md:1 rule not defined: S99"]);
    expect(check({ ...files, "docs/a.md": "see T16" }, 3)).toEqual(["docs/a.md:1 rule not defined: T16"]);
  });
  test("a design rule and an ADR that do not exist are problems", () => {
    const docs = { "docs/DESIGN.md": "DS-L01", "docs/architecture/0001-stack.md": "" };
    expect(check({ ...docs, "docs/a.md": "DS-L01, ADR 0001" })).toEqual([]);
    expect(check({ ...docs, "docs/a.md": "DS-L99, ADR 0099" })).toEqual([
      "docs/a.md:1 design rule not defined: DS-L99",
      "docs/a.md:1 ADR not found: 0099",
    ]);
  });
  test("a review record may quote a broken name, not a forbidden word", () => {
    expect(check({ "docs/reviews/a.md": "`docs/missing.md`" })).toEqual([]);
    expect(check({ "docs/reviews/a.md": ["klin", "ik"].join("") })).toHaveLength(1);
  });
  test("docs/superpowers is history and is not checked", () => {
    expect(check({ "docs/superpowers/a.md": "`docs/missing.md`" })).toEqual([]);
  });
});
