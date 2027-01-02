#!/usr/bin/env bun
// Deterministic backend rule checks for the Go sources, shared by backend-verify, backend-code-review, and CI.
// Prints every hit with its rule id and `path:line`, and exits 1 when any check has a violation.
//
//   bun .agents/skills/backend-verify/scripts/check-backend-rules.ts [--candidates] [--root <dir>]
//
// Checks (backend-dev-flow/references/rules.md, ADR 0006):
//   A01  a module folder without module.go; a utils.go, helpers.go, common.go, or misc.go
//   A02  an import of another module's internal package
//   A03  platform (except testkit) that imports a module or internal/app; a module that imports internal/app or testkit
//   A04  SQL or a pgx call outside repository*.go in a module; net/http or Huma in service*.go
//   A02  a table that two modules write (queries.sql and repository*.go)
//   A06  a package variable that holds state (lock, atomic, pool, client)
//   C03  a `go` statement: a candidate for the reviewer, never a violation
//   C08  time.Sleep
//   D03  a transaction opened outside platform/db
//   D07  an ENUM, a time without a zone, or a float in a migration
//   D10  OFFSET    S09  a named query on a Company table without company_id
//   D16  a view without security_invoker; SECURITY DEFINER is a candidate
//   D17  a change of an existing table without lock_timeout; CONCURRENTLY inside a transaction or with a lock_timeout
//   D18  a zone in the code, or a day taken from the server clock
//   D20  LIKE, ILIKE, @>, or && in a query: a candidate, because the policy keeps them out of an index
//   D04  fmt.Sprintf in repository*.go: a candidate, because a scan cannot tell SQL from a value
//   G01  panic, log.Fatal, or os.Exit outside cmd/    G03  fmt.Print* or println    G10  func init()
//   G16  a source file above 500 lines
//   H05  an error code as text instead of a constant of apierror/codes.go
//   H01  an operation outside routes.go, a short form (huma.Get), a missing OperationID or Errors
//   S01  an /hr operation without x-permission or x-reference
//   H08  a handler whose Require or RequireAny differs from the documented key or list of keys; a public operation without "public"
// Migrations are read up to "+goose Down". The tables of River have their own types, so D07 skips their file.
// Tests (_test.go), internal/platform/testkit, and generated files are not checked, except where a line above says so.
// Comments and the text of string literals are blanked before a check reads code.
//
// --root <dir> scans <dir>/apps/api: use it for probes in a scratch folder, never create probe files under apps/.

import { existsSync, lstatSync, readdirSync, readFileSync } from "node:fs";
import { basename, dirname, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const MODULE = "hris/api";
const MAX_LINES = 500;
const FORBIDDEN_NAMES = /^(utils?|helpers?|common|misc)(_test)?\.go$/;
const SQL_TEXT = /\b(select\s[\s\S]*\sfrom\s|insert\s+into\s|update\s+\w+\s+set\s|delete\s+from\s)/i;
const PGX_CALL = /\b(?:tx|pool|conn)\.(?:Query|QueryRow|Exec|SendBatch|CopyFrom)\(/;
const STATE = /\b(?:sync\.(?:Mutex|RWMutex|Map|Pool|WaitGroup)|atomic\.\w+|\*?pgxpool\.Pool|\*?redis\.Client|\*?http\.Client)\b/;

type Source = {
    path: string; // relative to the scanned root, with /
    lines: string[];
    code: string[]; // comments blanked, string literals emptied
    text: string[]; // comments blanked, string literals kept
    imports: Array<{ line: number; target: string }>;
};

export type Hit = { id: string; where: string; message: string; candidate?: boolean };

const walk = (dir: string, extension = ".go"): string[] =>
    existsSync(dir)
        ? readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
              const path = join(dir, e.name);
              return e.isDirectory() ? walk(path, extension) : e.isFile() && e.name.endsWith(extension) ? [path] : [];
          })
        : [];

/** `walk` follows no symbolic link, so a link would hide its code from every rule. Each one is a hit. */
const symlinks = (dir: string): string[] =>
    !existsSync(dir)
        ? []
        : lstatSync(dir).isSymbolicLink()
          ? [dir]
          : readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
                const path = join(dir, e.name);
                return e.isSymbolicLink() ? [path] : e.isDirectory() ? symlinks(path) : [];
            });

/** Splits Go text into code without comments, once with and once without the text of string literals. */
export const blank = (source: string): { code: string[]; text: string[] } => {
    let code = "";
    let text = "";
    let i = 0;
    const both = (part: string) => {
        code += part;
        text += part;
    };
    while (i < source.length) {
        const ch = source[i] ?? "";
        const two = source.slice(i, i + 2);
        if (two === "//") {
            while (i < source.length && source[i] !== "\n") i += 1;
        } else if (two === "/*") {
            const end = source.indexOf("*/", i + 2);
            const stop = end === -1 ? source.length : end + 2;
            both(source.slice(i, stop).replace(/[^\n]/g, " "));
            i = stop;
        } else if (ch === '"' || ch === "'" || ch === "`") {
            let end = i + 1;
            while (end < source.length && source[end] !== ch) {
                if (ch !== "`" && source[end] === "\\") end += 1;
                else if (ch !== "`" && source[end] === "\n") break; // broken literal: do not eat the file
                end += 1;
            }
            const literal = source.slice(i, end + 1);
            text += literal;
            code += ch + literal.slice(1, -1).replace(/[^\n]/g, "") + ch;
            i = end + 1;
        } else {
            both(ch);
            i += 1;
        }
    }
    return { code: code.split("\n"), text: text.split("\n") };
};

const importsOf = (text: string[]): Source["imports"] => {
    const found: Source["imports"] = [];
    let block = false;
    text.forEach((line, index) => {
        if (/^import\s*\(/.test(line)) block = true;
        else if (block && /^\)/.test(line)) block = false;
        else if (block || /^import\s/.test(line)) {
            const target = line.match(/"([^"]+)"/)?.[1];
            if (target) found.push({ line: index + 1, target });
        }
    });
    return found;
};

/** The text from an opening bracket at `start` to its partner. `code` has no string text, so brackets in it are real. */
const balanced = (code: string, start: number): number => {
    let depth = 0;
    for (let i = start; i < code.length; i += 1) {
        if ("({[".includes(code[i] ?? "")) depth += 1;
        else if (")}]".includes(code[i] ?? "")) {
            depth -= 1;
            if (depth === 0) return i;
        }
    }
    return code.length - 1;
};

/** Splits the arguments of a call at the commas of its own level. */
const splitArgs = (code: string): string[] => {
    const args: string[] = [];
    let depth = 0;
    let from = 0;
    for (let i = 0; i < code.length; i += 1) {
        if ("({[".includes(code[i] ?? "")) depth += 1;
        else if (")}]".includes(code[i] ?? "")) depth -= 1;
        else if (code[i] === "," && depth === 0) {
            args.push(code.slice(from, i));
            from = i + 1;
        }
    }
    args.push(code.slice(from));
    return args.map((a) => a.trim()).filter((a) => a !== "");
};

/**
 * Bodies of the methods of `*handlers` in a file by name. A Service method or a query function may have the same name, so
 * only the receiver tells the handler. gofmt puts the closing brace at the start of a line.
 */
const handlersOf = (file: Source): Map<string, string> => {
    const bodies = new Map<string, string>();
    const all = file.text.join("\n");
    for (const m of all.matchAll(/^func \(\w+ \*handlers\) (\w+)[\s\S]*?^}/gm)) if (m[1]) bodies.set(m[1], m[0]);
    return bodies;
};

/** The names of the constants in "permission.A, permission.B", sorted, or null when one part is no constant. */
const keyNames = (list: string): string | null => {
    const names = splitArgs(list).map((part) => part.match(/^permission\.(\w+)$/)?.[1]);
    return names.length === 0 || names.includes(undefined) ? null : names.sort().join(" or ");
};

/** Group of an operation from the receiver (r.HR) or from its full path. */
const groupOf = (receiver: string, path: string): "hr" | "account" | "me" | "public" | null => {
    const field = receiver.split(".").pop() ?? "";
    if (field === "Account") return "account"; // /hr/session and /hr/account/*: a session and no key (ADR 0022)
    if (field === "HR" || field === "Group" || path.startsWith("/hr/")) return "hr";
    if (field === "Me" || path.startsWith("/me/")) return "me";
    return field === "Public" ? "public" : null;
};

const checkOperations = (file: Source, siblings: Source[], hits: Hit[]): void => {
    const code = file.code.join("\n");
    const lineAt = (index: number) => code.slice(0, index).split("\n").length;
    const add = (id: string, line: number, message: string) => hits.push({ id, where: `${file.path}:${line}`, message });

    for (const m of code.matchAll(/\bhuma\.(Get|Post|Put|Patch|Delete|Head)\(/g)) {
        add("H01", lineAt(m.index), `huma.${m[1]} invents the operation id; use huma.Register with an Operation`);
    }
    const handlers = new Map(siblings.flatMap((s) => [...handlersOf(s)]));
    for (const m of code.matchAll(/\bhuma\.Register\(/g)) {
        const line = lineAt(m.index);
        const open = m.index + m[0].length - 1;
        const close = balanced(code, open);
        if (basename(file.path) !== "routes.go") add("H01", line, "operation registered outside routes.go");
        const args = splitArgs(code.slice(open + 1, close));
        // The code has no string text, so read the literals from the same lines of the text.
        const raw = file.text.slice(line - 1, lineAt(close)).join("\n");
        const field = (name: string) => raw.match(new RegExp(`\\b${name}:\\s*"([^"]*)"`))?.[1];
        const name = field("OperationID") ?? "operation without an id";
        if (!field("OperationID")) add("H01", line, "operation without OperationID");
        if (!/\bErrors:/.test(raw)) add("H01", line, `${name} lists no Errors`);

        // One key, or a list of which one key is enough. `constants` stays null for a key that is written as text.
        const access = raw.match(/"x-permission":\s*(?:(permission\.\w+)|"([^"]*)"|\[\]permission\.Key\{([^}]*)\})/);
        const constants = keyNames(access?.[1] ?? access?.[3] ?? "");
        const key = constants ?? access?.[2] ?? access?.[3];
        const reference = raw.match(/"x-reference":\s*(?:permission\.(\w+)|"([^"]*)")/);
        const refName = reference?.[1] ?? reference?.[2];
        const group = groupOf(args[0] ?? "", field("Path") ?? "");
        const handler = handlers.get(args[2]?.split(".").pop() ?? "");
        const required = keyNames(handler?.match(/\.Require(?:Any)?\(((?:\s*permission\.\w+\s*,?)+\s*)\)/)?.[1] ?? "");
        const requiredRef = handler?.match(/\.RequireReference\(\s*permission\.(\w+)\s*\)/)?.[1];

        if (group === null) {
            add("S01", line, `${name} is on an unknown group; use Routes.HR, Group, Account, Me, or Public`);
        } else if (group === "hr") {
            if (!key && !refName) add("S01", line, `${name} declares no x-permission and no x-reference`);
            else if (constants && handler && required !== key) {
                add("H08", line, `${name} documents ${constants}, but its handler requires ${required ?? "nothing"}`);
            } else if (key && !constants) {
                add("H08", line, `${name} names its key as text; use the constant of the registry`);
            } else if (!key && refName && handler && !requiredRef) {
                add("H08", line, `${name} documents the reference ${refName}, but its handler calls no RequireReference`);
            }
            if (!handler) add("H08", line, `${name}: handler not found in the module; use a method of *handlers, not a function literal`);
        } else if ((group === "me" || group === "account") && key && key !== "session") {
            add("H08", line, `${name} is an operation of the own rows and declares ${key}; its group checks a session only (S20)`);
        } else if (group === "public" && key !== "public") {
            add("H08", line, `${name} is public and does not say "x-permission": "public"`);
        }
    }
};

const checkFile = (file: Source, hits: Hit[]): void => {
    const parts = file.path.split("/").slice(2); // after apps/api
    const name = basename(file.path);
    const inModule = parts[0] === "internal" && parts[1] === "modules";
    const inPlatform = parts[0] === "internal" && parts[1] === "platform";
    const inCommand = parts[0] === "cmd";
    const own = inModule ? parts[2] : undefined;
    const isRepository = /^repository(_\w+)?\.go$/.test(name);
    const isService = /^service(_\w+)?\.go$/.test(name);
    const add = (id: string, line: number, message: string, candidate = false) =>
        hits.push({ id, where: `${file.path}:${line}`, message, candidate });

    if (FORBIDDEN_NAMES.test(name)) add("A01", 1, "a grab-bag file has no owner; name it after what it does");
    const size = file.lines.length - (file.lines.at(-1) === "" ? 1 : 0);
    if (size > MAX_LINES) add("G16", 1, `${size} lines (limit ${MAX_LINES}); split it by responsibility inside its folder`);

    for (const { line, target } of file.imports) {
        const foreign = target.match(new RegExp(`^${MODULE}/internal/modules/([^/]+)/internal(?:/|$)`))?.[1];
        if (foreign && foreign !== own) add("A02", line, `imports the internal package of ${foreign}; call its Service`);
        const isApp = target === `${MODULE}/internal/app`;
        if (inPlatform && (isApp || target.startsWith(`${MODULE}/internal/modules/`))) {
            add("A03", line, `platform imports ${target}; declare a function type and let internal/app pass it`);
        }
        if (inModule && (isApp || target === `${MODULE}/internal/platform/testkit`)) {
            add("A03", line, `a module imports ${target}`);
        }
        if (isService && inModule && (target === "net/http" || target.startsWith("github.com/danielgtaylor/huma"))) {
            add("A04", line, `a service imports ${target}; the handler owns HTTP`);
        }
    }

    file.code.forEach((line, index) => {
        const n = index + 1;
        if (!inCommand && /(?<![\w.])panic\(/.test(line)) add("G01", n, "panic; return an error");
        if (!inCommand && /\b(?:log\.Fatal\w*|os\.Exit)\(/.test(line)) add("G01", n, "only main ends the process");
        if (/\bfmt\.Print\w*\(|(?<![\w.])println?\(/.test(line)) add("G03", n, "print; use log/slog");
        if (/^func init\(\)/.test(line)) add("G10", n, "init(); use a constructor");
        if (/^var\s/.test(line) && STATE.test(line)) add("A06", n, "state in a package variable; build it in internal/app");
        if (/^\s*go\s+(?:func\b|[\w.]+\()/.test(line)) add("C03", n, "goroutine: who waits for it, and how does it end?", true);
        if (/\bapierror\.New\([^,]+,\s*"/.test(line)) add("H05", n, "code as text; add a constant to apierror/codes.go, so the contract lists it");
        if (/\btime\.Sleep\(/.test(line)) add("C08", n, "Sleep ignores ctx; River owns a retry, a timer with ctx.Done() a pause");
        if (inModule && /\.(?:Begin|BeginTx|BeginFunc|BeginTxFunc)\(/.test(line)) add("D03", n, "transaction outside platform/db; use db.InCompany");
        if (!file.path.includes("/platform/localtime/")) {
            if (/\btime\.(?:Local\b|LoadLocation\(|FixedZone\()/.test(line)) add("D18", n, "zone in the code; use localtime.LoadZone with a name from data");
            if (/\.Truncate\(\s*24\s*\*\s*time\.Hour/.test(line)) add("D18", n, "this cuts at midnight UTC; use localtime.DateIn");
            // platform/geozone holds the closed list of ADR 0014: the names are a product rule there.
            const listsZones = file.path.includes("/platform/geozone/");
            if (!listsZones && /"(?:Asia|Etc|Europe|America|Australia)\/\w+"/.test(file.text[index] ?? "")) add("D18", n, "zone name in the code; it comes from data");
        }
        if (isRepository && /\bfmt\.Sprintf\(/.test(line)) add("D04", n, "Sprintf in a repository: never for SQL text", true);
        if (inModule && !isRepository && PGX_CALL.test(line)) add("A04", n, "query outside repository.go");
    });
    if (inModule && !isRepository) {
        const all = file.text.join("\n");
        for (const m of all.matchAll(/`[^`]*`|"(?:[^"\\\n]|\\.)*"/g)) {
            if (SQL_TEXT.test(m[0])) add("A04", all.slice(0, m.index).split("\n").length, "SQL outside queries.sql and repository.go");
        }
    }
};

type Sql = { path: string; text: string };

/** Blanks SQL line comments, so a line keeps its number. */
const withoutComments = (sql: string): string => sql.replace(/--[^\n]*/g, "");

/** SQL statements with the line of each one. A function body is split too; the checks below only look for keywords. */
const statementsOf = (sql: string): Array<{ line: number; text: string }> => {
    let line = 1;
    return sql.split(";").map((part) => {
        const start = line + (part.match(/^\s*/)?.[0].split("\n").length ?? 1) - 1;
        line += part.split("\n").length - 1;
        return { line: start, text: part.trim() };
    });
};

/** Checks one migration and returns the tables with a company_id that it creates. */
const checkMigration = (file: Sql, hits: Hit[]): string[] => {
    const upRaw = file.text.split(/^-- \+goose Down/m)[0] ?? "";
    const up = withoutComments(upRaw);
    const add = (id: string, line: number, message: string, candidate = false) =>
        hits.push({ id, where: `${file.path}:${line}`, message, candidate });
    const created = [...up.matchAll(/\bCREATE (?:UNLOGGED )?TABLE\s+(?:IF NOT EXISTS\s+)?(\w+)/gi)].map((m) => m[1] ?? "");
    const noTransaction = /^-- \+goose NO TRANSACTION/m.test(upRaw);
    const timeout = up.match(/\bSET\s+(?:LOCAL\s+)?lock_timeout\s*(?:=|TO)\s*'?(\w+)/i)?.[1];

    if (!created.includes("river_job")) {
        up.split("\n").forEach((line, index) => {
            if (/\bAS ENUM\b/i.test(line)) add("D07", index + 1, "ENUM; use TEXT with a named CHECK, which an index can serve under a policy (D20)");
            if (/\btimestamp\b(?!\s+with\s+time\s+zone)/i.test(line)) add("D07", index + 1, "time without a zone; use TIMESTAMPTZ or DATE");
            // A coordinate is a measurement and no amount (data.md, D07). It needs its own range on the same line.
            const isCoordinate =
                /^\s*latitude\s+double precision\b.*\bCHECK \(latitude BETWEEN -90 AND 90\)/i.test(line) ||
                /^\s*longitude\s+double precision\b.*\bCHECK \(longitude BETWEEN -180 AND 180\)/i.test(line);
            if (!isCoordinate && /^\s*\w+\s+(?:real|float\d*|double precision|money)\b/i.test(line)) add("D07", index + 1, "inexact type; use BIGINT, or for a coordinate the row of data.md with its range CHECK");
        });
    }
    for (const { line, text } of statementsOf(up)) {
        const target =
            text.match(/^ALTER TABLE\s+(?:IF EXISTS\s+)?(?:ONLY\s+)?(\w+)/i)?.[1] ??
            text.match(/^CREATE (?:UNIQUE )?INDEX\b(?!\s+CONCURRENTLY)[\s\S]*?\bON\s+(?:ONLY\s+)?(\w+)/i)?.[1];
        if (target && !created.includes(target) && !timeout) add("D17", line, `changes ${target} without SET LOCAL lock_timeout`);
        if (/\bINDEX CONCURRENTLY\b|\bDETACH PARTITION\b[\s\S]*\bCONCURRENTLY\b/i.test(text)) {
            if (!noTransaction) add("D17", line, 'CONCURRENTLY needs "-- +goose NO TRANSACTION" in a file of its own');
            if (timeout && timeout !== "0") add("D17", line, "a lock_timeout breaks CONCURRENTLY and leaves an invalid index");
        }
        if (/^CREATE (?:OR REPLACE )?VIEW\b/i.test(text) && !/security_invoker\s*=\s*(?:true|on)/i.test(text)) {
            add("D16", line, "a view passes the policies of its tables; add WITH (security_invoker = true)");
        }
        if (/\bSECURITY DEFINER\b/i.test(text)) add("D16", line, "SECURITY DEFINER: who owns it, and what can a caller read?", true);
    }
    return [...up.matchAll(/\bCREATE (?:UNLOGGED )?TABLE\s+(?:IF NOT EXISTS\s+)?(\w+)\s*\(([\s\S]*?)\n\)/gi)]
        .filter((m) => /^\s*company_id\b/m.test(m[2] ?? ""))
        .map((m) => m[1] ?? "");
};

const checkQueries = (file: Sql, companyTables: Set<string>, hits: Hit[]): void => {
    const sql = withoutComments(file.text);
    const add = (id: string, line: number, message: string, candidate = false) =>
        hits.push({ id, where: `${file.path}:${line}`, message, candidate });
    sql.split("\n").forEach((line, index) => {
        if (/\boffset\s+[@$\d]/i.test(line)) add("D10", index + 1, "OFFSET; page by keyset");
        if (/\bcurrent_date\b|\bnow\(\)\s*::\s*date\b/i.test(line)) add("D18", index + 1, "the day of the database session; pass a localtime.Date");
        if (/\bi?like\b|@>|&&/i.test(line)) add("D20", index + 1, "no index serves this operator under a policy: how many rows does it read?", true);
    });
    if (!file.path.endsWith(".sql")) return;
    for (const { line, text } of statementsOf(sql)) {
        const table = [...text.matchAll(/\b(?:from|join|update|into)\s+(\w+)/gi)].map((m) => m[1] ?? "").find((t) => companyTables.has(t));
        if (table && !/\bcompany_id\b/.test(text)) add("S09", line, `query on ${table} without company_id`);
    }
};

/** Checks the SQL of all modules and the migrations. */
const checkSql = (root: string, sources: Source[], hits: Hit[]): void => {
    const api = join(root, "apps", "api");
    const read = (path: string): Sql => ({ path: relative(root, path).split(sep).join("/"), text: readFileSync(path, "utf8") });
    const companyTables = new Set(walk(join(api, "migrations"), ".sql").sort().flatMap((path) => checkMigration(read(path), hits)));
    const files = [
        ...walk(join(api, "internal", "modules"), "queries.sql").map(read),
        ...sources
            .filter((s) => s.path.includes("/internal/modules/") && /^repository(_\w+)?\.go$/.test(basename(s.path)))
            .map((s) => ({ path: s.path, text: s.text.join("\n") })),
    ];
    const writers = new Map<string, string>(); // table → module that writes it first
    for (const file of files) {
        checkQueries(file, companyTables, hits);
        const module = file.path.split("/")[4] ?? "";
        const sql = withoutComments(file.text);
        for (const m of sql.matchAll(/\b(?:insert\s+into|update|delete\s+from)\s+(\w+)(?=\s*\(|\s+(?:\w+\s+)?(?:set|where|as|using|select|values)\b)/gi)) {
            const table = (m[1] ?? "").toLowerCase();
            const owner = writers.get(table) ?? module;
            writers.set(table, owner);
            if (owner !== module) {
                hits.push({ id: "A02", where: `${file.path}:${sql.slice(0, m.index).split("\n").length}`, message: `writes ${table}, which ${owner} writes too; one module owns a table` });
            }
        }
    }
};

/** Checks <root>/apps/api. Returns null when it does not exist. */
export const checkBackend = (root: string): Hit[] | null => {
    const api = join(root, "apps", "api");
    if (!existsSync(api)) return null;
    const sources: Source[] = [];
    for (const path of [...walk(join(api, "cmd")), ...walk(join(api, "internal"))]) {
        const rel = relative(root, path).split(sep).join("/");
        if (rel.endsWith("_test.go") || rel.includes("/internal/platform/testkit/")) continue;
        const content = readFileSync(path, "utf8");
        if (/^\/\/ Code generated .* DO NOT EDIT\.$/m.test(content)) continue;
        const { code, text } = blank(content);
        sources.push({ path: rel, lines: content.split("\n"), code, text, imports: importsOf(text) });
    }
    const hits: Hit[] = ["cmd", "internal", "migrations"]
        .flatMap((dir) => symlinks(join(api, dir)))
        .map((path) => ({ id: "A01", where: relative(root, path).split(sep).join("/"), message: "symbolic link: the rules do not read it. Put the real file there" }));
    for (const file of sources) {
        checkFile(file, hits);
        if (file.path.includes("/internal/modules/")) {
            const folder = dirname(file.path);
            checkOperations(file, sources.filter((s) => dirname(s.path) === folder), hits);
        }
    }
    checkSql(root, sources, hits);
    const modules = join(api, "internal", "modules");
    if (existsSync(modules)) {
        for (const e of readdirSync(modules, { withFileTypes: true })) {
            if (e.isDirectory() && !existsSync(join(modules, e.name, "module.go"))) {
                hits.push({ id: "A01", where: `apps/api/internal/modules/${e.name}`, message: "module without module.go" });
            }
        }
    }
    return hits;
};

const main = (): void => {
    const args = process.argv.slice(2);
    const at = args.indexOf("--root");
    const typed = at === -1 ? undefined : args[at + 1];
    if (at !== -1 && (!typed || typed.startsWith("--"))) {
        console.error("check-backend-rules: --root needs a directory");
        process.exit(2);
    }
    const here = dirname(fileURLToPath(import.meta.url));
    const hits = checkBackend(typed ? resolve(typed) : resolve(here, "..", "..", "..", ".."));
    if (hits === null) {
        if (typed) {
            // A typed root that holds nothing is a mistake, not a clean result.
            console.error(`check-backend-rules: no apps/api under ${typed}`);
            process.exit(2);
        }
        console.log("check-backend-rules: apps/api does not exist yet; nothing to check");
        return;
    }
    const shown = hits.filter((h) => !h.candidate || args.includes("--candidates"));
    for (const h of shown) console.log(`${h.id}${h.candidate ? " (review)" : ""} ${h.where}: ${h.message}`);
    const violations = hits.filter((h) => !h.candidate).length;
    if (violations > 0) {
        console.log(`\ncheck-backend-rules: ${violations} violation(s)`);
        process.exit(1);
    }
    console.log("check-backend-rules: no violation");
};

if (import.meta.main) main();
