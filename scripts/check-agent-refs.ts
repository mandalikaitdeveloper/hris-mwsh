// Checks that the agent docs and skills name only things that exist: paths, package scripts, and
// skills. It also finds leftovers of another project. Run: bun run check:refs
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, resolve, sep } from "node:path";

export interface Problem {
  file: string;
  line: number;
  message: string;
}

const SKILL_COUNT = 41;
const ENTRY_FILES = ["AGENTS.md", "CLAUDE.md", "GEMINI.md", "POLICY.md", "README.md"];
const ENTRY_DIRS = ["docs", ".agents", "scripts", ".github"];
const PLANNED = "scripts/planned-paths.json";
/** History: the setup of the flow. */
const SKIPPED = ["docs/superpowers/"];
/** Upstream text of a vendored skill. Its SOURCE.md and its project adapter stay checked. */
const VENDORED = [".agents/skills/sap-fiori/", ".agents/skills/lessons-learned/", "docs/lessons/lessons.mjs"];
const LOCAL = /\/(SOURCE|references\/project-adapter)\.md$/;
/** Words of another product or stack. Built from parts, so this file does not match its own rule. */
const FORBIDDEN = new RegExp(
  [
    ...[["aks", "ara"], ["sirku", "lasi"], ["flam", "boyan"], ["manda", "lika"], ["klin", "ik"], ["vet", "erin"]],
    ...[["sve", "lte"], ["car", "go "], ["sq", "lx"], ["uto", "ipa"], ["ap", "alis"], ["super", "forms"], ["pri", "sma"], ["jo", "tai"], ["bull", "mq"]],
  ]
    .map((p) => p.join(""))
    .join("|"),
  "gi",
);
/** A rule id with a two-digit number, for example S09 or FA02. */
const RULE = /(?<!-)\b((?:F[ATDFUSQ]|[GCAEDHSTJ])\d{2})\b/g;
const CATALOGS = [".agents/skills/backend-dev-flow/references/rules.md", ".agents/skills/frontend-dev-flow/references/rules.md"];
/** A design rule id, for example DS-L01. docs/DESIGN.md defines it. */
const DESIGN_RULE = /\b(DS-[A-Z]+\d+)\b/g;
const ADR = /\bADR (\d{4}|X+)\b/g;
const BINARY = /\.(png|jpe?g|webp|gif|ico|woff2?|pdf)$/;
const PATH = /`((?:apps|packages|docs|scripts|\.agents|\.github|\.claude|\.gemini)\/[^`\s]*)`/g;
const SCRIPT_FILE = /\bbun (?:test )?((?:\.\/)?(?:scripts|\.agents)\/[^\s`'"),;]+)/g;
const PACKAGE_SCRIPT = /\bbun run (?:--cwd (\S+) )?([a-z][\w:-]*)/g;
const SKILL = /`((?:backend|frontend|feature)-[a-z-]+)`/g;
/** An order to load a skill, with any prefix. Skills of the harness, not of this repo, are in OUTSIDE. */
const LOAD = /\b(?:[Ll]oad|[Ii]nvoke)(?: the)?(?: project)?(?: skill)? `([a-z]+(?:-[a-z]+)+)`/g;
const OUTSIDE = ["orca-cli"];
const EXAMPLE = /[<>*{}…$[\]]|\.\.\./;

function walk(dir: string): string[] {
  if (!existsSync(dir)) return [];
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    const path = join(dir, e.name);
    if (e.name === "vendor" || e.name === "node_modules") return [];
    if (e.isDirectory()) return walk(path);
    return e.isFile() ? [path] : [];
  });
}

function packageScripts(root: string, cwd = "."): Set<string> {
  const file = join(root, cwd, "package.json");
  if (!existsSync(file)) return new Set();
  return new Set(Object.keys(JSON.parse(readFileSync(file, "utf8")).scripts ?? {}));
}

const clean = (raw: string) => raw.replace(/^\.\//, "").replace(/[#:].*$/, "").replace(/[.,]$/, "");

export function checkAgentRefs(root: string, options = { skills: SKILL_COUNT }): Problem[] {
  const problems: Problem[] = [];
  const files = [...ENTRY_FILES.map((f) => join(root, f)).filter(existsSync), ...ENTRY_DIRS.flatMap((d) => walk(join(root, d)))];
  const skillsDir = join(root, ".agents/skills");
  const skills = readdirSync(skillsDir).filter((n) => statSync(join(skillsDir, n)).isDirectory()).sort();
  const plan: { paths?: string[]; scripts?: string[] } = existsSync(join(root, PLANNED)) ? JSON.parse(readFileSync(join(root, PLANNED), "utf8")) : {};
  const planned = plan.paths ?? [];
  const plannedScripts = plan.scripts ?? [];
  const bare = (path: string) => path.replace(/\/$/, "");
  /** The path is planned, sits below a planned path, or is a folder that only a planned path creates. */
  const isPlanned = (path: string) =>
    planned.some((p) => bare(path) === bare(p) || path.startsWith(`${bare(p)}/`) || bare(p).startsWith(`${bare(path)}/`));

  const text = (path: string) => (existsSync(join(root, path)) ? readFileSync(join(root, path), "utf8") : null);
  const catalogs = CATALOGS.map(text);
  const rules = catalogs.includes(null) ? null : new Set(catalogs.flatMap((c) => c?.match(RULE) ?? []));
  const design = text("docs/DESIGN.md");
  const designRules = design === null ? null : new Set(design.match(DESIGN_RULE) ?? []);
  const adrDir = join(root, "docs/architecture");
  const adrs = existsSync(adrDir) ? new Set(readdirSync(adrDir).map((n) => n.slice(0, 4))) : null;

  for (const path of files) {
    const file = relative(root, path);
    if (VENDORED.some((v) => file.startsWith(v)) && !LOCAL.test(file)) continue;
    if (SKIPPED.some((s) => file.startsWith(s)) || file === PLANNED || BINARY.test(file)) continue;
    // A review record is history and quotes broken names, so only the forbidden words are checked there.
    const isDoc = file.endsWith(".md") && !file.startsWith("docs/reviews/");
    const seen = new Set<string>();
    readFileSync(path, "utf8").split("\n").forEach((line, index) => {
      const add = (message: string) => {
        const key = `${index}:${message}`;
        if (!seen.has(key)) problems.push({ file, line: index + 1, message });
        seen.add(key);
      };
      for (const [word] of line.matchAll(FORBIDDEN)) add(`forbidden word: ${word}`);
      if (!isDoc) return;
      for (const match of [...line.matchAll(PATH), ...line.matchAll(SCRIPT_FILE)]) {
        const raw = match[1] ?? "";
        // `docs/<topic>` after `Branch:` is a job branch (flow §2.0), not a folder.
        if (/\bBranch: $/.test(line.slice(0, match.index))) continue;
        const target = clean(raw);
        if (EXAMPLE.test(raw)) continue;
        if (!`${resolve(root, target)}${sep}`.startsWith(`${resolve(root)}${sep}`)) {
          add(`path leaves the repo: ${target}`);
          continue;
        }
        if (existsSync(join(root, target))) continue;
        if (!isPlanned(target)) add(`path not found: ${target}`);
      }
      for (const [, cwd, name] of line.matchAll(PACKAGE_SCRIPT)) {
        if (cwd && (EXAMPLE.test(cwd) || (isPlanned(cwd) && !existsSync(join(root, cwd))))) continue;
        if (!cwd && name && plannedScripts.includes(name)) continue;
        if (name && !packageScripts(root, cwd).has(name)) add(`package script not found: ${name}`);
      }
      // `T15` in a plan is a task number. A rule of the T group there is checked by the reviewer.
      const isTask = (id: string) => file.startsWith("docs/plans/") && id.startsWith("T");
      if (rules) for (const [, id = ""] of line.matchAll(RULE)) if (!rules.has(id) && !isTask(id)) add(`rule not defined: ${id}`);
      if (designRules) for (const [, id = ""] of line.matchAll(DESIGN_RULE)) if (!designRules.has(id)) add(`design rule not defined: ${id}`);
      if (adrs) for (const [, id = ""] of line.matchAll(ADR)) if (!adrs.has(id)) add(`ADR not found: ${id}`);
      for (const [, name] of [...line.matchAll(SKILL), ...line.matchAll(LOAD)]) {
        if (name && !skills.includes(name) && !OUTSIDE.includes(name)) add(`skill not found: ${name}`);
      }
    });
  }
  for (const path of planned) {
    if (existsSync(join(root, path))) problems.push({ file: PLANNED, line: 1, message: `planned path exists now, remove it: ${path}` });
  }
  for (const name of plannedScripts) {
    if (packageScripts(root).has(name)) problems.push({ file: PLANNED, line: 1, message: `planned script exists now, remove it: ${name}` });
  }
  const agents = readFileSync(join(root, "AGENTS.md"), "utf8");
  for (const name of skills) if (!agents.includes(`\`${name}\``)) problems.push({ file: "AGENTS.md", line: 1, message: `skill not listed: ${name}` });
  if (skills.length !== options.skills) problems.push({ file: "AGENTS.md", line: 1, message: `expected ${options.skills} skills, found ${skills.length}` });
  return problems;
}

if (import.meta.main) {
  const problems = checkAgentRefs(join(import.meta.dir, ".."));
  for (const p of problems) console.error(`${p.file}:${p.line} ${p.message}`);
  if (problems.length > 0) {
    console.error(`check-agent-refs: ${problems.length} problem(s)`);
    process.exit(1);
  }
  console.log("check-agent-refs: ok");
}
