#!/usr/bin/env bun
// Canonical frontend greps (frontend-verify step 3). Exits 1 on any hit.
//
//   bun .agents/skills/frontend-verify/scripts/verify-greps.ts [--root <dir>]
//
// Scans every web app (a folder under apps/ with a vite.config.ts), packages/ui, and packages/web-core. It finds the
// repo from its own location, so it runs from any folder. --root <dir> scans <dir> instead: use it for a probe in a
// scratch folder. It is a flag, not an environment variable, so the environment cannot redirect a gate.

import { existsSync, lstatSync, readdirSync, readFileSync, statSync } from "node:fs";
import { basename, dirname, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const rootFlag = process.argv.indexOf("--root");
const rootArg = rootFlag === -1 ? undefined : process.argv[rootFlag + 1];
if (rootFlag !== -1 && (!rootArg || rootArg.startsWith("--"))) {
    console.error("--root needs a directory");
    process.exit(2);
}
const here = dirname(fileURLToPath(import.meta.url));
const root = rootArg ? resolve(rootArg) : resolve(here, "..", "..", "..", "..");

type Source = { path: string; text: string; target: Target };
type Target = { kind: "app" | "ui" | "web-core"; dir: string };

const isDir = (path: string) => existsSync(path) && statSync(path).isDirectory();
const posix = (path: string) => path.split(sep).join("/");
const show = (path: string) => posix(relative(root, path));

function findTargets(): Target[] {
    const apps = join(root, "apps");
    const found: Target[] = (isDir(apps) ? readdirSync(apps).sort() : [])
        .map((name) => join(apps, name))
        .filter((dir) => isDir(dir) && existsSync(join(dir, "vite.config.ts")))
        .map((dir) => ({ kind: "app", dir }));
    for (const kind of ["ui", "web-core"] as const) {
        const dir = join(root, "packages", kind);
        if (isDir(dir)) found.push({ kind, dir });
    }
    return found;
}

function walk(dir: string): string[] {
    if (!isDir(dir)) return [];
    // An entry type does not follow a symlink, so a link out of the app is never read. `symlinks` reports it.
    return readdirSync(dir, { withFileTypes: true })
        .sort((a, b) => (a.name < b.name ? -1 : 1))
        .flatMap((entry) => {
            const path = join(dir, entry.name);
            if (entry.isDirectory()) return walk(path);
            return entry.isFile() ? [path] : [];
        });
}

/** A link hides its code from every check below, so each one is a hit. */
function symlinks(dir: string): string[] {
    if (!existsSync(dir)) return [];
    if (lstatSync(dir).isSymbolicLink()) return [dir];
    return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
        const path = join(dir, entry.name);
        if (entry.isSymbolicLink()) return [path];
        return entry.isDirectory() ? symlinks(path) : [];
    });
}

const GENERATED = /\.gen\.ts$/;
const CODE = /\.(tsx?|css|js|svg)$/;
const readSources = (targets: Target[]): Source[] =>
    targets.flatMap((target) =>
        walk(join(target.dir, "src"))
            .filter((path) => CODE.test(path) && !GENERATED.test(path))
            .map((path) => ({ path: posix(relative(target.dir, path)), text: readFileSync(path, "utf8"), target })),
    );

// ---------------------------------------------------------------- where a rule applies

const isScript = ({ path }: Source) => /\.tsx?$/.test(path);
/** `.vitest.ts` is the name in the example, so that `bun test` does not pick it up. */
const isTest = ({ path }: Source) => /\.(?:vi)?test\.tsx?$/.test(path);
/** Server code: `src/server/**`, `*.server.ts`, and the server routes of FA10. */
const isServer = (source: Source) => /^src\/server\/|\.server\.ts$/.test(source.path) || isServerRoute(source);
const isServerRoute = ({ path, text }: Source) => path.startsWith("src/app/") && /\bhandlers\s*:/.test(text);
const isPrint = ({ path }: Source) => /(^|\/)print\//.test(path);
const isScreen = (source: Source) => /\.(tsx?|svg)$/.test(source.path) && !isPrint(source) && !isTest(source);
const outsideUi = (source: Source) => source.target.kind !== "ui" && isScreen(source);

// ---------------------------------------------------------------- line and text checks

type Check = {
    id: string;
    rule: string;
    where: (source: Source) => boolean;
    /** A global pattern over the whole text, or a function that gives the index of each hit. */
    find: RegExp | ((source: Source) => number[]);
};

const PALETTES =
    "slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose";
const COLOR_PREFIXES =
    "bg|text|border(?:-[xytrblse])?|ring(?:-offset)?|fill|stroke|outline|divide|from|via|to|decoration|shadow|accent|caret|placeholder";

const indexes = (text: string, pattern: RegExp, accept: (match: RegExpExecArray) => boolean = () => true) =>
    [...text.matchAll(pattern)].filter(accept).map((match) => match.index);

/** DS-T04: a text size below 11px, on a phone below 12px. An `em` size depends on its parent, so it is always a hit. */
const PX_PER: Record<string, number> = { px: 1, rem: 16, pt: 4 / 3 };
const smallText = ({ text, target }: Source) => {
    const least = basename(target.dir) === "employee-web" ? 12 : 11;
    return indexes(text, /text-\[(?:length:)?([0-9.]+)(px|rem|em|pt)\]/g, ([, size, unit]) => {
        const factor = PX_PER[unit ?? ""];
        return factor === undefined || Number(size) * factor < least;
    });
};

/** The text of a call from its opening to its closing parenthesis. */
function callText(text: string, start: number): string {
    let depth = 0;
    for (let i = text.indexOf("(", start); i !== -1 && i < text.length; i += 1) {
        if (text[i] === "(") depth += 1;
        if (text[i] === ")" && --depth === 0) return text.slice(start, i + 1);
    }
    return text.slice(start);
}

/** Native controls. A hidden file input is allowed (DS-N03). */
const nativeControls = ({ text }: Source) => [
    ...indexes(text, /<(?:select|dialog|button|table|textarea|details|progress|meter|datalist)(?![.\w-])/g),
    ...indexes(text, /<input(?![.\w-])/g, ({ index }) => {
        const tag = text.slice(index, text.indexOf("/>", index));
        return !(/type="file"/.test(tag) && /className="(?:[^"]*\s)?(?:hidden|sr-only)\b/.test(tag));
    }),
    ...indexes(text, /(?<![\w.$])(?:window\.)?(?:alert|confirm|prompt)\(/g),
    ...indexes(text, /<[a-z][a-z0-9]*\b[^<>]*\stitle=/g),
];

/** An effect that reads data: `fetch`, `refetch`, or a server function (FT05). */
const effectWithFetch = ({ text }: Source) =>
    indexes(text, /\buse(?:Layout)?Effect\(/g, ({ index }) =>
        /\b(?:fetch|refetch|\w+Fn)\(/.test(callText(text, index)),
    );

/** The comment lines directly above a position. */
function commentAbove(text: string, index: number): string {
    const lines = text.slice(0, index).split("\n").slice(0, -1);
    const comment: string[] = [];
    for (let line = lines.pop(); line !== undefined && /^\s*(\/\/|\/?\*)/.test(line); line = lines.pop()) {
        comment.unshift(line);
    }
    return comment.join("\n");
}
const isPublic = (comment: string) => /(?:\/\/|\*)\s*public: \S/.test(comment);

const GUARD = /\.middleware\(\s*\[[^\]]*\b(?:operation\(|sessionOnly\b)/;
const unguardedFunctions = ({ text }: Source) =>
    indexes(text, /\bcreateServerFn\(/g, ({ index }) => {
        const end = text.indexOf(".handler(", index);
        return !GUARD.test(text.slice(index, end === -1 ? undefined : end)) && !isPublic(commentAbove(text, index));
    });

/** Each handler of a server route calls the guard, or says why it is public (FA10). */
const unguardedRoutes = ({ text }: Source) => {
    const handlers = indexes(text, /\b(?:GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|ANY)\s*:/g);
    return handlers.filter((start, i) => {
        const body = text.slice(start, handlers[i + 1]);
        return !/\brequire(?:Operation|Session)\(/.test(body) && !isPublic(commentAbove(text, start));
    });
};

/** The keys of the API registry, so a new action word is known at once. */
const registry = join(root, "apps", "api", "internal", "platform", "permission");
const registryKeys = walk(registry)
    .filter((path) => path.endsWith(".go") && !path.endsWith("_test.go"))
    .flatMap((path) => [...readFileSync(path, "utf8").matchAll(/"([a-z_]+:[a-z_]+)"/g)].map((match) => match[1]));
const ACTIONS = "read|write|import|export|print|publish|approve|reject|void|reset|manage";
const keyByHand = new RegExp(`(["'\`])(?:${[`[a-z]+(?:_[a-z]+)*:(?:${ACTIONS})`, ...registryKeys].join("|")})\\1`, "g");

// ---------------------------------------------------------------- UI text (DS-W01 to DS-W10)

const ENGLISH = "Submit|Save|Cancel|Delete|Edit|Close|Back|Next|Search|Yes|No|Retry|Loading(?:\\.{3}|…)?|Sign (?:in|out)|Log ?(?:in|out)";
const STOCK =
    "Are you sure|Something went wrong|An error occurred|Please (?:enter|select|try|wait|fill)|Try again|No (?:data|results?|records?) ?(?:found|available)?(?=[.\"'`<])|Invalid \\w+|is required|(?:[Tt]idak|[Tt]ak) valid|Apakah Anda yakin|Terjadi (?:error|kesalahan) server";
const line = (text: string, index: number) => text.slice(text.lastIndexOf("\n", index) + 1).split("\n", 1)[0] ?? "";
/** A text for developers is English on purpose. */
const forUser = (text: string, index: number) => !/\bnew \w*Error\(|\bconsole\.|\blog\(/.test(line(text, index));

const badWording = ({ text }: Source) => [
    // "Ya" and "Tidak" are fine as a value in a table, never as a button.
    ...indexes(text, new RegExp(`>\\s*(?:OK|Ok|Oke|Ya|Tidak|${ENGLISH})\\s*</(?:Button|\\w*(?:Action|Cancel|Trigger))>`, "g")),
    ...indexes(text, new RegExp(`(?<!=)>\\s*(?:${ENGLISH})\\s*</(?!Button|\\w*(?:Action|Cancel|Trigger)>)`, "g")),
    ...indexes(text, new RegExp(`\\b(?:label|title|placeholder|aria-label|header|confirm)(?:=|:\\s*)["'](?:${ENGLISH}|Submit)["']`, "g")),
    ...indexes(text, new RegExp(`["'\`>][^"'\`<>\n]*\\b(?:${STOCK})`, "g"), ({ index }) => forUser(text, index)),
    ...indexes(text, /\btoast\.success\([^)\n]*\bberhasil\b/gi),
];

/** The message of an exception: English, technical, and sometimes with data (FS06). `fieldState.error` is a Zod text. */
const rawMessage = ({ text }: Source) =>
    indexes(text, /(?:\{\s*|\btoast\.\w+\(\s*|\?\s*)(?:\w+\??\.)*(?:error|err|cause|reason)\??\.message\b/g, ([match]) =>
        !/fieldState/.test(match),
    );

/** A sentence has three words or more and ends with a mark. A JSX text may stand alone on its line. */
const inlineSentence = ({ text }: Source) => [
    ...indexes(text, /(["'`])[A-Z][^"'`\n]*\s[^"'`\n]*\s[^"'`\n]*[.?]\1/g, ({ index }) => forUser(text, index)),
    ...indexes(text, /(?<!=)>[ \t]*[A-Z][^<>{}\n;]*\s[^<>{}\n;]*\s[^<>{}\n;]*[.?]\s*(?:<|$)/gm),
    ...indexes(text, /^\s+[A-Z][\w,-]*(?: [\w,-]+){2,}[.?]$/gm),
    ...indexes(text, /\btoast\.\w+\(\s*["'`]/g),
];

const CHECKS: Check[] = [
    {
        id: "6a",
        rule: "FU02 / DS-C01 a named Tailwind palette",
        where: isScreen,
        find: new RegExp(`(?<![\\w-])(?:${COLOR_PREFIXES})-(?:${PALETTES})-[0-9]{2,3}\\b`, "g"),
    },
    {
        id: "6b",
        rule: "FU02 / DS-C02 a color literal in a component",
        // 3 and 4 digits count only in a quoted or arbitrary value, so "Nomor #123" in a text passes.
        where: isScreen,
        find: /#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6})\b|\[#[0-9a-fA-F]{3,4}\]|['"`]#[0-9a-fA-F]{3,4}['"`]|\b(?:rgba?|hsla?|oklch|oklab|lch|lab)\(/g,
    },
    { id: "6c", rule: "FU01 / DS-N01, DS-N02 a native control outside packages/ui", where: outsideUi, find: nativeControls },
    {
        id: "6d",
        rule: "FD05 a deprecated TanStack Query method",
        where: isScript,
        find: /\b(?:ensureQueryData|prefetchQuery|fetchQuery|prefetchInfiniteQuery|fetchInfiniteQuery|ensureInfiniteQueryData)\b/g,
    },
    {
        id: "6e",
        rule: "FA02 / FS13 fetch, openapi-fetch, or process.env outside server code",
        // server-fn-fetch.ts of web-core is the one `fetch` of all server functions (FA15).
        // logo-transfer.ts sends a file to the storage, which is not the API (FA02, ADR 0024).
        where: (source) => isScript(source) && !isServer(source) && !isTest(source) && source.path !== "src/server-fn-fetch.ts" && show(join(source.target.dir, source.path)) !== "apps/hr-web/src/features/company/logo-transfer.ts",
        find: /(?<![\w.$])(?:(?:window|globalThis)\.)?fetch\(|^(?!\s*import\s+type\b).*['"]openapi-fetch['"]|\bprocess\.env\b/gm,
    },
    {
        id: "6f",
        rule: "FS02 a token or session in browser storage, or document.cookie",
        where: isScript,
        find: /\b(?:localStorage|sessionStorage|indexedDB)\b.*(?:token|session|auth|jwt|bearer)|\bdocument\.cookie\b/gi,
    },
    {
        id: "6g",
        rule: "DS-S01, DS-C06 an arbitrary radius or px size, a large radius, or bg-black",
        where: isScreen,
        find: /\brounded(?:-[a-z]{1,2})?-(?:xl|2xl|3xl|4xl)\b|\brounded(?:-[a-z]{1,2})?-\[|\bbg-black\b|\b(?:h|w|size|min-w|min-h|max-w|max-h|ring)-\[[0-9.]+px\]/g,
    },
    { id: "6h", rule: "DS-T04 a text below 11px (employee-web 12px), or an em text size", where: isScreen, find: smallText },
    {
        id: "6i",
        rule: "FA01 a feature component outside a components/ folder",
        where: ({ path }) => path.startsWith("src/features/") && path.endsWith(".tsx"),
        find: ({ path }) => (/\/components\/[^/]+$/.test(path) ? [] : [0]),
    },
    {
        id: "6k",
        rule: "DS-C10 a text color with an opacity",
        // A size with a line height (text-sm/6) passes.
        where: isScreen,
        find: /(?<![\w-])text-(?!(?:xs|sm|base|lg|[2-9]?xl)\/)[a-z][a-z-]*\/\d+/g,
    },
    { id: "6l", rule: "FT05 an effect that reads data", where: isScript, find: effectWithFetch },
    {
        id: "6m",
        rule: "FS03 raw HTML needs a sanitizer and an approved exception",
        where: isScript,
        find: /\bdangerouslySetInnerHTML\b|\.(?:inner|outer)HTML\s*=|\binsertAdjacentHTML\(/g,
    },
    {
        id: "6n",
        rule: "DS-M01 an error or a warning in a toast",
        where: isScreen,
        find: /\btoast\.(?:error|warning)\b/g,
    },
    {
        id: "6o",
        rule: "FA07 state in a module: the server shares it between all people",
        // Column 0 is module scope in a formatted file. A filled Map or Set is a constant.
        where: (source) => isScript(source) && !isTest(source),
        find: /^(?:export\s+)?let\s|^(?:export\s+)?const\s+\w+[^=\n]*=\s*new (?:QueryClient\b|(?:Weak)?(?:Map|Set)(?:<[^(\n]*>)?\(\))/gm,
    },
    {
        id: "6p",
        rule: "FS12 a permission key by hand: name the operation (rbac)",
        where: (source) => isScript(source) && !isTest(source) && !source.path.endsWith("permission-labels.ts"),
        find: keyByHand,
    },
    {
        id: "6q",
        rule: "FS01 a server function without operation(...) or sessionOnly, and without `// public: <reason>`",
        where: (source) => isScript(source) && !isTest(source),
        find: unguardedFunctions,
    },
    {
        id: "6r",
        rule: "FA10 / FS01 a server route handler without requireOperation(...) or requireSession(...)",
        where: isServerRoute,
        find: unguardedRoutes,
    },
    {
        id: "6s",
        rule: "FA05 / FA11 a ../../ import, an import of another app, or an import from a package to an app",
        where: (source) => isScript(source) && !isTest(source),
        find: /\b(?:from|import)\s*\(?["'](?:\.\.\/\.\.\/|@hris\/(?:hr|employee)-web\b|(?:\.\.\/)+apps\/)/g,
    },
    {
        id: "6t",
        rule: "FA13 / FA14 / FS14 a service worker that stores an answer at runtime, or Cache Storage outside it",
        where: ({ target }) => target.kind === "app",
        find: ({ path, text }) =>
            path === "src/sw.js"
                ? indexes(text, /\bcache\.(?:put|add)\(|["'](?:install)["'][^;]*skipWaiting\(/g)
                : indexes(text, /(?<![\w.])caches\.(?:open|match)\(/g),
    },
    {
        id: "6u",
        rule: "FS07 a start.ts without createCsrfMiddleware: an own start.ts turns the built-in check off",
        where: ({ path, target }) => target.kind === "app" && path === "src/start.ts",
        find: ({ text }) => (/\bcreateCsrfMiddleware\(/.test(text) ? [] : [0]),
    },
    {
        id: "6v",
        rule: "DS-W01 to DS-W06 an English or empty UI text: a button is a verb, a message says what to do",
        where: (source) => isScript(source) && !isTest(source) && !isServer(source),
        find: badWording,
    },
    { id: "6w", rule: "FS06 / FU12 the raw message of an error on the screen: use errorText(cause)", where: (source) => source.path.endsWith(".tsx") && isScreen(source), find: rawMessage },
    {
        id: "6x",
        rule: "FU11 a sentence or a toast text inside a component: move it to <feature>.labels.ts or UI_TEXT",
        where: (source) => source.path.endsWith(".tsx") && isScreen(source),
        find: inlineSentence,
    },
    {
        id: "6y",
        rule: "FU01 table parts in an app: use DataTable of @hris/ui, in the form list or plain",
        where: (source) => source.target.kind === "app" && isScript(source) && !isTest(source),
        find: /\b(?:from|import)\s*\(?\s*["'](?:@hris\/ui\/table|@tanstack\/react-table)["']/g,
    },
];

function runCheck({ where, find }: Check, sources: Source[]): string[] {
    return sources.filter(where).flatMap((source) => {
        const { text, target, path } = source;
        const found = find instanceof RegExp ? indexes(text, find) : find(source);
        return found.flatMap((index) => {
            const line = text.slice(text.lastIndexOf("\n", index - 1) + 1).split("\n", 1)[0] ?? "";
            if (/^\s*(\/\/|\/?\*)/.test(line) && index !== 0) return []; // a comment
            const number = text.slice(0, index).split("\n").length;
            return [`${show(join(target.dir, path))}:${number}: ${line.trim().slice(0, 140)}`];
        });
    });
}

// ---------------------------------------------------------------- 6j: import cycles between features

const FEATURE_IMPORT = /\b(?:from|import)\s+["']#\/features\/([\w-]+)/g;

function featureCycles({ dir }: Target, sources: Source[]): string[] {
    const edges = new Map<string, Set<string>>();
    for (const source of sources) {
        const from = /^src\/features\/([^/]+)\//.exec(source.path)?.[1];
        if (source.target.dir !== dir || !from || isTest(source)) continue;
        for (const [, to] of source.text.matchAll(FEATURE_IMPORT)) {
            if (to && to !== from) edges.set(from, (edges.get(from) ?? new Set()).add(to));
        }
    }
    const cycles = new Set<string>();
    const done = new Set<string>();
    const visit = (node: string, stack: string[]): void => {
        const at = stack.indexOf(node);
        if (at !== -1) {
            const cycle = stack.slice(at);
            const start = cycle.indexOf([...cycle].sort()[0] ?? node); // one report per cycle
            const ordered = [...cycle.slice(start), ...cycle.slice(0, start)];
            cycles.add([...ordered, ordered[0]].join(" -> "));
            return;
        }
        if (done.has(node)) return;
        for (const next of edges.get(node) ?? []) visit(next, [...stack, node]);
        done.add(node);
    };
    for (const node of [...edges.keys()].sort()) visit(node, []);
    return [...cycles].map((cycle) => `${show(dir)}: ${cycle}`);
}

// ---------------------------------------------------------------- run

const targets = findTargets();
if (targets.length === 0) {
    console.log("verify-greps: SKIPPED, nothing to check: no web app and no frontend package exists yet");
    process.exit(0);
}
const sources = readSources(targets);
const results = [
    ...CHECKS.map((check) => ({ id: check.id, rule: check.rule, hits: runCheck(check, sources) })),
    {
        id: "link",
        rule: "FA01 a symbolic link in src: the checks do not read it. Put the real file there",
        hits: targets.flatMap((target) => symlinks(join(target.dir, "src")).map(show)),
    },
    {
        id: "6j",
        rule: "FA03 an import cycle between features",
        hits: targets.flatMap((target) => featureCycles(target, sources)),
    },
].filter(({ hits }) => hits.length > 0);

for (const { id, rule, hits } of results) console.log(`\n[${id}] ${rule}\n${hits.map((hit) => `  ${hit}`).join("\n")}`);
const total = results.reduce((sum, { hits }) => sum + hits.length, 0);
const scope = targets.map(({ dir }) => show(dir)).join(", ");
if (total > 0) {
    console.log(`\nverify-greps: ${total} hit(s) in ${scope}. Each one is a finding with the rule above.`);
    process.exit(1);
}
console.log(`verify-greps: no hit (6a–6y) in ${scope}`);
