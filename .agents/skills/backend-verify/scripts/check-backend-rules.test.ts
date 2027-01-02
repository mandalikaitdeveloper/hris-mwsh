import { afterAll, describe, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { blank, checkBackend } from "./check-backend-rules.ts";

// Fixtures live in a scratch folder under the OS temp dir, never under apps/ (flow §8.1).
const scratch = mkdtempSync(join(tmpdir(), "check-backend-rules-"));
afterAll(() => rmSync(scratch, { recursive: true, force: true }));
const script = join(import.meta.dir, "check-backend-rules.ts");

// Paths are relative to apps/api. Each module folder gets a module.go, so a case tests one rule.
function write(files: Record<string, string>): string {
    const root = mkdtempSync(join(scratch, "case-"));
    const all = { ...files };
    for (const path of Object.keys(files)) {
        const module = path.match(/^internal\/modules\/([^/]+)\//)?.[1];
        const file = `internal/modules/${module}/module.go`;
        if (module && !(file in all)) all[file] = `package ${module}\n`;
    }
    for (const [path, content] of Object.entries(all)) {
        const full = join(root, "apps/api", path);
        mkdirSync(dirname(full), { recursive: true });
        writeFileSync(full, content);
    }
    return root;
}
const ids = (files: Record<string, string>, candidates = false): string[] =>
    (checkBackend(write(files)) ?? []).filter((h) => candidates || !h.candidate).map((h) => `${h.id} ${h.where.replace("apps/api/internal/", "")}`);

const imports = (pkg: string, ...targets: string[]) => `package ${pkg}\n\nimport (\n${targets.map((t) => `\t"${t}"\n`).join("")})\n`;

describe("layers and direction", () => {
    test("a symbolic link is a hit: a file and a folder cannot hide from the rules", () => {
        const root = write({ "internal/modules/leave/service.go": "package leave\n" });
        const outside = mkdtempSync(join(scratch, "outside-"));
        writeFileSync(join(outside, "bad.go"), 'package leave\n\nfunc f() { panic("x") }\n');
        symlinkSync(outside, join(root, "apps/api/internal/modules/leave/linked"));
        symlinkSync(join(outside, "bad.go"), join(root, "apps/api/internal/modules/leave/bad.go"));
        const hits = (checkBackend(root) ?? []).map((h) => `${h.id} ${h.where}`);
        expect(hits.sort()).toEqual([
            "A01 apps/api/internal/modules/leave/bad.go",
            "A01 apps/api/internal/modules/leave/linked",
        ]);
    });

    test("a clean module passes", () => {
        expect(
            ids({
                "internal/modules/leave/service.go": imports("leave", "context", "hris/api/internal/modules/division"),
                "internal/modules/leave/repository.go": "package leave\n\nconst q = `SELECT id FROM leaves`\n",
            }),
        ).toEqual([]);
    });

    test("A01 finds a grab-bag file and a module without module.go", () => {
        expect(ids({ "internal/modules/leave/utils.go": "package leave\n" })).toEqual(["A01 modules/leave/utils.go:1"]);
        const root = write({ "internal/app/app.go": "package app\n" });
        mkdirSync(join(root, "apps/api/internal/modules/empty"), { recursive: true });
        expect(checkBackend(root)?.map((h) => h.id)).toEqual(["A01"]);
    });

    test("A02 finds the store of another module and allows the own one", () => {
        const file = (module: string) => imports("leave", `hris/api/internal/modules/${module}/internal/store`);
        expect(ids({ "internal/modules/leave/service.go": file("division") })).toEqual(["A02 modules/leave/service.go:4"]);
        expect(ids({ "internal/modules/leave/service.go": file("leave") })).toEqual([]);
    });

    test("A03 finds platform that knows a module or the app, but not the test kit", () => {
        const file = imports("x", "hris/api/internal/modules/leave", "hris/api/internal/app");
        expect(ids({ "internal/platform/db/db.go": file })).toEqual(["A03 platform/db/db.go:4", "A03 platform/db/db.go:5"]);
        expect(ids({ "internal/platform/testkit/app.go": file })).toEqual([]);
        expect(ids({ "internal/modules/leave/service.go": imports("leave", "hris/api/internal/platform/testkit") })).toEqual(["A03 modules/leave/service.go:4"]);
    });

    test("A04 finds HTTP in a service, and SQL and queries outside the repository", () => {
        expect(ids({ "internal/modules/leave/service_report.go": imports("leave", "net/http") })).toEqual(["A04 modules/leave/service_report.go:4"]);
        expect(ids({ "internal/modules/leave/service.go": "package leave\n\nconst q = `\n\tSELECT id\n\tFROM leaves`\n" })).toEqual(["A04 modules/leave/service.go:3"]);
        expect(ids({ "internal/modules/leave/service.go": "package leave\n\nfunc f() { tx.Exec(ctx, q) }\n" })).toEqual(["A04 modules/leave/service.go:3"]);
        const sql = 'package leave\n\nfunc f() { tx.Exec(ctx, "DELETE FROM leaves") }\n';
        expect(ids({ "internal/modules/leave/repository_list.go": sql, "internal/modules/leave/service_test.go": sql })).toEqual([]);
    });

    test("A04 ignores a normal sentence and a comment", () => {
        const file = 'package leave\n\n// SELECT id FROM leaves\nvar err = errors.New("select a division from the list")\n';
        // A sentence with "select … from " looks like SQL. Error texts of this repo are short, so the check stays strict.
        expect(ids({ "internal/modules/leave/errors.go": file })).toEqual(["A04 modules/leave/errors.go:4"]);
        expect(ids({ "internal/modules/leave/errors.go": 'package leave\n\n// SELECT id FROM leaves\nvar err = errors.New("no update possible")\n' })).toEqual([]);
    });

    test("A06 finds state in a package variable and allows a constant table", () => {
        expect(ids({ "internal/modules/leave/service.go": "package leave\n\nvar mu sync.Mutex\n" })).toEqual(["A06 modules/leave/service.go:3"]);
        expect(ids({ "internal/modules/leave/service.go": "package leave\n\nvar columns = []string{}\n" })).toEqual([]);
    });
});

describe("Go code", () => {
    test("G01, G03, and G10 in modules and platform", () => {
        const file = 'package db\n\nfunc init() {}\n\nfunc f() {\n\tpanic("x")\n\tos.Exit(1)\n\tfmt.Println("x")\n}\n';
        expect(ids({ "internal/platform/db/db.go": file })).toEqual(["G10 platform/db/db.go:3", "G01 platform/db/db.go:6", "G01 platform/db/db.go:7", "G03 platform/db/db.go:8"]);
        expect(ids({ "internal/platform/db/db_test.go": file })).toEqual([]);
    });

    test("main may end the process, but not print", () => {
        const hits = checkBackend(write({ "cmd/api/main.go": 'package main\n\nfunc main() {\n\tlog.Fatal("x")\n\tfmt.Println("x")\n}\n' }));
        expect(hits?.map((h) => `${h.id} ${h.where}`)).toEqual(["G03 apps/api/cmd/api/main.go:5"]);
    });

    test("text in a string, a raw string, and a comment is no code", () => {
        const file = 'package db\n\n/* panic("x")\n*/\nvar a = "panic(1) \\" fmt.Println(2)"\nvar b = `\nos.Exit(1)`\n// panic(1)\n';
        expect(ids({ "internal/platform/db/db.go": file })).toEqual([]);
        expect(blank('a := \'"\' // x\nb := "/*"\n').code).toEqual(["a := '' ", 'b := ""', ""]);
    });

    test("a method with the name of a builtin is no hit", () => {
        expect(ids({ "internal/platform/db/db.go": "package db\n\nfunc f() { w.panic(1); recoverPanic(2) }\n" })).toEqual([]);
    });

    test("G16 counts lines, but not of tests and generated files", () => {
        const long = `package db\n${"// line\n".repeat(500)}`;
        expect(ids({ "internal/platform/db/db.go": long })).toEqual(["G16 platform/db/db.go:1"]);
        expect(ids({ "internal/platform/db/db.go": `package db\n${"// line\n".repeat(499)}` })).toEqual([]);
        expect(ids({ "internal/platform/db/db_test.go": long, "internal/platform/db/gen.go": `// Code generated by sqlc. DO NOT EDIT.\n${long}` })).toEqual([]);
    });

    test("C03 and D04 are candidates for the reviewer", () => {
        const files = { "internal/modules/leave/repository.go": 'package leave\n\nfunc f() {\n\tgo func() {}()\n\t_ = fmt.Sprintf("%d", 1)\n}\n' };
        expect(ids(files)).toEqual([]);
        expect(ids(files, true)).toEqual(["C03 modules/leave/repository.go:4", "D04 modules/leave/repository.go:5"]);
    });
});

describe("migrations and queries", () => {
    const migration = (sql: string, header = "") => ({ "migrations/1_x.sql": `${header}-- +goose Up\n${sql}\n-- +goose Down\nALTER TABLE old DROP COLUMN x;\n` });
    const leaves = "CREATE TABLE leaves (\n    id UUID PRIMARY KEY,\n    company_id UUID NOT NULL\n);\n";
    const on = (sql: string, header = "", candidates = false) => ids(migration(sql, header), candidates).map((h) => h.replace("apps/api/migrations/1_x.sql", "m"));

    test("D07 finds an ENUM, a time without a zone, and a float, but not in the tables of River", () => {
        expect(on("CREATE TYPE s AS ENUM ('a');\nCREATE TABLE t (\n    a TIMESTAMP NOT NULL,\n    b REAL,\n    c TIMESTAMPTZ, -- a timestamp\n    d timestamp with time zone\n);")).toEqual(["D07 m:2", "D07 m:4", "D07 m:5"]);
        // A coordinate is a measurement, so only these two names pass, with this type and their own range.
        const point = "latitude DOUBLE PRECISION CONSTRAINT a CHECK (latitude BETWEEN -90 AND 90),\n    longitude  DOUBLE PRECISION CHECK (longitude BETWEEN -180 AND 180)";
        expect(on(`CREATE TABLE t (\n    ${point}\n);`)).toEqual([]);
        for (const column of [
            "latitude DOUBLE PRECISION",
            "latitude DOUBLE PRECISION CHECK (longitude BETWEEN -180 AND 180)",
            "latitude DOUBLE PRECISION CHECK (latitude BETWEEN -180 AND 180)",
            "latitude REAL CHECK (latitude BETWEEN -90 AND 90)",
            "longitude_fee DOUBLE PRECISION",
            "amount DOUBLE PRECISION",
        ]) {
            expect(on(`CREATE TABLE t (\n    ${column}\n);`)).toEqual(["D07 m:3"]);
        }
        expect(on("CREATE TYPE river_job_state AS ENUM ('a');\nCREATE TABLE river_job (\n    id bigint\n);")).toEqual([]);
    });

    test("D17 finds a change of an existing table without a lock limit", () => {
        expect(on("ALTER TABLE leaves ADD COLUMN note TEXT;")).toEqual(["D17 m:2"]);
        expect(on("CREATE INDEX a_idx ON leaves (company_id);")).toEqual(["D17 m:2"]);
        expect(on("SET LOCAL lock_timeout = '5s';\nALTER TABLE leaves ADD COLUMN note TEXT;")).toEqual([]);
        expect(on(`${leaves}CREATE INDEX a_idx ON leaves (company_id);\nALTER TABLE leaves ENABLE ROW LEVEL SECURITY;`)).toEqual([]);
    });

    test("D17 finds a concurrent index in a transaction, or with a lock limit", () => {
        const index = "CREATE INDEX CONCURRENTLY a_idx ON leaves (company_id);";
        expect(on(index, "-- +goose NO TRANSACTION\n")).toEqual([]);
        expect(on(index)).toEqual(["D17 m:2"]);
        expect(on(`SET lock_timeout = '5s';\n${index}`, "-- +goose NO TRANSACTION\n")).toEqual(["D17 m:4"]);
    });

    test("D16 finds a view that passes the policies, and shows a definer function to the reviewer", () => {
        expect(on("CREATE VIEW v AS SELECT 1;")).toEqual(["D16 m:2"]);
        expect(on("CREATE VIEW v WITH (security_invoker = true) AS SELECT 1;")).toEqual([]);
        expect(on("CREATE FUNCTION f() RETURNS int LANGUAGE sql SECURITY DEFINER AS 'SELECT 1';", "", true)).toEqual(["D16 m:2"]);
    });

    const queries = (sql: string, candidates = false) =>
        ids({ ...migration(leaves), "internal/modules/leave/queries.sql": sql }, candidates).map((h) => h.replace("modules/leave/queries.sql", "q"));

    test("S09 finds a query on a Company table without the Company", () => {
        expect(queries("-- name: Get :one\nSELECT * FROM leaves WHERE id = @id;\n")).toEqual(["S09 q:2"]);
        expect(queries("-- name: Get :one\nSELECT * FROM leaves WHERE company_id = @company_id AND id = @id;\n-- company_id\nSELECT * FROM kinds;\n")).toEqual([]);
    });

    test("D10 and D18 are violations, D20 is a candidate", () => {
        expect(queries("SELECT 1 FROM kinds WHERE day = CURRENT_DATE LIMIT 5 OFFSET @n;")).toEqual(["D10 q:1", "D18 q:1"]);
        expect(queries("SELECT 1 FROM kinds WHERE name ILIKE @q;")).toEqual([]);
        expect(queries("SELECT 1 FROM kinds WHERE name ILIKE @q;", true)).toEqual(["D20 q:1"]);
    });

    test("A02 finds a table that two modules write", () => {
        const write = { "internal/modules/leave/queries.sql": "UPDATE leaves SET a = 1 WHERE company_id = @c;" };
        expect(ids(write)).toEqual([]);
        expect(ids({ ...write, "internal/modules/payroll/repository.go": "package payroll\n\nconst q = `DELETE FROM leaves WHERE company_id = @c`\n" })).toEqual(["A02 modules/payroll/repository.go:3"]);
        expect(ids({ ...write, "internal/modules/payroll/queries.sql": "SELECT id FROM leaves WHERE company_id = @c FOR UPDATE;" })).toEqual([]);
    });
});

describe("time and transactions", () => {
    const service = (line: string) => ids({ "internal/modules/leave/service.go": `package leave\n\nfunc f() {\n\t${line}\n}\n` });

    test("D18 finds a zone in the code and a day in UTC, but not in localtime", () => {
        for (const line of ['z := "Asia/Jakarta"', "z := time.Local", "z, _ := time.LoadLocation(name)", "d := t.Truncate(24 * time.Hour)"]) {
            expect(service(line)).toEqual(["D18 modules/leave/service.go:4"]);
        }
        expect(ids({ "internal/platform/localtime/localtime.go": "package localtime\n\nvar z = time.LoadLocation(name)\n" })).toEqual([]);
        // geozone holds the closed list of ADR 0014, so only the names are free there, not a clock.
        const geozone = (line: string) => ids({ "internal/platform/geozone/geozone.go": `package geozone\n\n${line}\n` });
        expect(geozone('const WIB = "Asia/Jakarta"')).toEqual([]);
        expect(geozone("var z = time.FixedZone(name, 0)")).toEqual(["D18 platform/geozone/geozone.go:3"]);
        expect(service("t := now.In(zone).Truncate(time.Minute)")).toEqual([]);
    });

    test("H05 finds an error code as text", () => {
        expect(service('return apierror.New(http.StatusConflict, "period_closed", "Periode sudah ditutup.")')).toEqual(["H05 modules/leave/service.go:4"]);
        expect(service('return apierror.New(409, apierror.CodePeriodClosed, "Periode sudah ditutup.")')).toEqual([]);
    });

    test("C08 finds a sleep, D03 a transaction of a module", () => {
        expect(service("time.Sleep(time.Second)")).toEqual(["C08 modules/leave/service.go:4"]);
        expect(service("tx, err := s.pool.Begin(ctx)")).toEqual(["D03 modules/leave/service.go:4"]);
    });
});

describe("operations", () => {
    const operation = (group: string, extensions: string, path = "/leaves") =>
        `\thuma.Register(${group}, huma.Operation{\n\t\tOperationID: "list-leaves", Method: http.MethodGet, Path: "${path}",\n${extensions}\t\tErrors: []int{401, 403},\n\t}, h.list)\n`;
    const routes = (...operations: string[]) => `package leave\n\nfunc Register(r actor.Routes, svc *Service) {\n${operations.join("")}}\n`;
    const handler = (check: string) => `package leave\n\nfunc (h *handlers) list(ctx context.Context, in *listInput) (*listOutput, error) {\n\tact := actor.From(ctx)\n${check}\treturn nil, nil\n}\n`;
    const require = (key: string) => `\tif err := act.Require(permission.${key}); err != nil {\n\t\treturn nil, err\n\t}\n`;
    const key = (value: string) => `\t\tExtensions: map[string]any{"x-permission": ${value}},\n`;
    const run = (route: string, check: string) =>
        ids({ "internal/modules/leave/routes.go": routes(route), "internal/modules/leave/handlers_hr.go": handler(check) });

    test("an operation with the same key in the document and the handler passes", () => {
        expect(run(operation("r.HR", key("permission.LeaveRead")), require("LeaveRead"))).toEqual([]);
        expect(run(operation("r.Group", key("permission.LeaveSetup")), require("LeaveSetup"))).toEqual([]);
    });

    test("S01 finds an /hr operation without an access, also by its path", () => {
        expect(run(operation("r.HR", ""), "")).toEqual(["S01 modules/leave/routes.go:4"]);
        expect(run(operation("api", "", "/hr/leaves"), "")).toEqual(["S01 modules/leave/routes.go:4"]);
        expect(run(operation("api", ""), "")).toEqual(["S01 modules/leave/routes.go:4"]);
    });

    test("S01 reads the key of its own operation, not of the next one", () => {
        const second = operation("r.HR", key("permission.LeaveRead"));
        const files = { "internal/modules/leave/routes.go": routes(operation("r.HR", ""), second), "internal/modules/leave/handlers_hr.go": handler(require("LeaveRead")) };
        expect(ids(files)).toEqual(["S01 modules/leave/routes.go:4"]);
    });

    test("H08 finds a handler with another check, no check, or a key as text", () => {
        expect(run(operation("r.HR", key("permission.LeaveWrite")), require("LeaveRead"))).toEqual(["H08 modules/leave/routes.go:4"]);
        expect(run(operation("r.HR", key("permission.LeaveWrite")), "")).toEqual(["H08 modules/leave/routes.go:4"]);
        expect(run(operation("r.HR", key('"leave:write"')), require("LeaveWrite"))).toEqual(["H08 modules/leave/routes.go:4"]);
        expect(run(operation("r.HR", key("permission.LeaveWrite")), `\t// ${require("LeaveWrite").trim().replaceAll("\n", " ")}\n`)).toEqual(["H08 modules/leave/routes.go:4"]);
    });

    describe("an operation with several keys", () => {
        const list = (...names: string[]) => key(`[]permission.Key{${names.map((n) => `permission.${n}`).join(", ")}}`);
        const requireAny = (...names: string[]) =>
            `\theld, err := act.RequireAny(${names.map((n) => `permission.${n}`).join(", ")})\n\tif err != nil {\n\t\treturn nil, err\n\t}\n`;
        const hit = ["H08 modules/leave/routes.go:4"];

        test("passes when the handler asks for the same keys, in any order and over several lines", () => {
            const both = operation("r.HR", list("LeaveWrite", "LeaveWriteOwn"));
            expect(run(both, requireAny("LeaveWrite", "LeaveWriteOwn"))).toEqual([]);
            expect(run(both, requireAny("LeaveWriteOwn", "LeaveWrite"))).toEqual([]);
            const lines = key("[]permission.Key{\n\t\t\tpermission.LeaveWrite,\n\t\t\tpermission.LeaveWriteOwn,\n\t\t}");
            expect(run(operation("r.HR", lines), "\theld, err := act.RequireAny(\n\t\tpermission.LeaveWrite,\n\t\tpermission.LeaveWriteOwn,\n\t)\n")).toEqual([]);
        });

        test("H08 finds a handler with fewer, more, or other keys, or no check", () => {
            const both = operation("r.HR", list("LeaveWrite", "LeaveWriteOwn"));
            for (const check of [require("LeaveWrite"), requireAny("LeaveWrite"), requireAny("LeaveWrite", "LeaveRead"), requireAny("LeaveWrite", "LeaveWriteOwn", "LeaveRead"), ""]) {
                expect(run(both, check)).toEqual(hit);
            }
            expect(run(operation("r.HR", key("permission.LeaveWrite")), requireAny("LeaveWrite", "LeaveWriteOwn"))).toEqual(hit);
        });

        test("H08 reads the first check of the handler", () => {
            const both = operation("r.HR", list("LeaveWrite", "LeaveWriteOwn"));
            expect(run(both, require("LeaveRead") + requireAny("LeaveWrite", "LeaveWriteOwn"))).toEqual(hit);
        });

        test("H08 finds a key as text in the list", () => {
            expect(run(operation("r.HR", key('[]permission.Key{permission.LeaveWrite, "leave:write_own"}')), requireAny("LeaveWrite", "LeaveWriteOwn"))).toEqual(hit);
            expect(run(operation("r.HR", key('[]permission.Key{permission.LeaveWrite, "leave:write_own"}')), requireAny("LeaveWrite"))).toEqual(hit);
        });

        test("is closed in the groups without a key", () => {
            const both = list("LeaveWrite", "LeaveWriteOwn");
            for (const group of ["r.Me", "r.Account", "r.Public"]) {
                expect(run(operation(group, both), requireAny("LeaveWrite", "LeaveWriteOwn"))).toEqual(hit);
            }
        });
    });

    test("H08 reads the handler, not another function with its name in the module", () => {
        const route = routes(operation("r.HR", key("permission.LeaveRead")));
        // The order of readdir differs between machines. 20 such files make it unlikely that handlers_hr.go comes last.
        const module = (handlerCheck: string, otherCheck: string) => ({
            "internal/modules/leave/routes.go": route,
            "internal/modules/leave/handlers_hr.go": handler(handlerCheck),
            ...Object.fromEntries(
                Array.from({ length: 20 }, (_, i) => [
                    `internal/modules/leave/${String.fromCharCode(97 + i)}_store.go`,
                    `package leave\n\nfunc (s *store${i}) list(act actor.Actor) error {\n${otherCheck}\treturn nil\n}\n`,
                ]),
            ),
        });
        expect(ids(module(require("LeaveRead"), ""))).toEqual([]);
        expect(ids(module("", require("LeaveRead")))).toEqual(["H08 modules/leave/routes.go:4"]);
    });

    test("H08 checks a reference", () => {
        const reference = '\t\tExtensions: map[string]any{"x-reference": permission.RefLeave},\n';
        const check = "\tif err := act.RequireReference(permission.RefLeave); err != nil {\n\t\treturn nil, err\n\t}\n";
        expect(run(operation("r.HR", reference), check)).toEqual([]);
        expect(run(operation("r.HR", reference), "")).toEqual(["H08 modules/leave/routes.go:4"]);
    });

    test("a /me operation has no key, and a public one says so", () => {
        expect(run(operation("r.Me", ""), "")).toEqual([]);
        expect(run(operation("r.Me", key("permission.LeaveRead")), "")).toEqual(["H08 modules/leave/routes.go:4"]);
        expect(run(operation("r.Public", key('"public"')), "")).toEqual([]);
        expect(run(operation("r.Public", ""), "")).toEqual(["H08 modules/leave/routes.go:4"]);
    });

    test("the own-account group needs a session only, and a key there is a hit: its guard checks none (ADR 0022)", () => {
        expect(run(operation("r.Account", "", "/session"), "")).toEqual([]);
        expect(run(operation("r.Account", key('"session"'), "/session"), "")).toEqual([]);
        expect(run(operation("r.Account", key("permission.LeaveRead"), "/account/leaves"), require("LeaveRead"))).toEqual(["H08 modules/leave/routes.go:4"]);
        expect(run(operation("r.HR", key('"session"')), "")).toEqual(["H08 modules/leave/routes.go:4"]);
    });

    test("H01 finds a short form, a missing id or Errors, and a registration in another file", () => {
        expect(run('\thuma.Get(r.HR, "/leaves", h.list)\n', "")).toEqual(["H01 modules/leave/routes.go:4"]);
        expect(run('\thuma.Register(r.Me, huma.Operation{Path: "/leaves"}, h.list)\n', "")).toEqual(["H01 modules/leave/routes.go:4", "H01 modules/leave/routes.go:4"]);
        expect(ids({ "internal/modules/leave/module.go": routes(operation("r.Me", "")) })).toEqual(["H01 modules/leave/module.go:4"]);
    });
});

describe("command line", () => {
    const cli = (...args: string[]) => {
        const r = Bun.spawnSync(["bun", script, ...args]);
        return { code: r.exitCode, out: r.stdout.toString() + r.stderr.toString() };
    };

    test("a violation exits 1, a clean tree 0, and a wrong root 2", () => {
        expect(cli("--root", write({ "internal/modules/leave/utils.go": "package leave\n" })).code).toBe(1);
        expect(cli("--root", write({ "internal/modules/leave/service.go": "package leave\n" })).out).toContain("no violation");
        expect(cli("--root", mkdtempSync(join(scratch, "empty-"))).code).toBe(2);
        expect(cli("--root").code).toBe(2);
    });

    test("a repo without apps/api has nothing to check", () => {
        expect(checkBackend(mkdtempSync(join(scratch, "none-")))).toBeNull();
        const { code } = cli();
        expect([0, 1]).toContain(code); // the real repo: 0 while apps/api is missing
    });
});
