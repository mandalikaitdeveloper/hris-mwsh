import { afterAll, describe, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";

// Fixtures live in the temp folder of the system, never under apps/ (flow §8.1).
const scratch = mkdtempSync(join(tmpdir(), "verify-greps-"));
afterAll(() => rmSync(scratch, { recursive: true, force: true }));

const script = join(import.meta.dir, "verify-greps.ts");
const example = join(import.meta.dir, "../../frontend-dev-flow/templates/example");

function scan(root: string) {
    const { exitCode, stdout } = Bun.spawnSync(["bun", script, "--root", root]);
    return { code: exitCode, out: stdout.toString() };
}

/** `files` are paths from the repo root. Both web apps exist in each case. */
function run(files: Record<string, string>) {
    const root = mkdtempSync(join(scratch, "case-"));
    const all = { "apps/hr-web/vite.config.ts": "", "apps/employee-web/vite.config.ts": "", ...files };
    for (const [path, content] of Object.entries(all)) {
        mkdirSync(dirname(join(root, path)), { recursive: true });
        writeFileSync(join(root, path), content);
    }
    return scan(root);
}

const HR = "apps/hr-web/src";
const COMPONENT = `${HR}/features/x/components/x.tsx`;

test("skips with a clear text when nothing exists yet", () => {
    const { code, out } = scan(mkdtempSync(join(scratch, "empty-")));
    expect(out).toContain("nothing to check");
    expect(code).toBe(0);
});

test("a symlink in src is a hit, and its target is not read", () => {
    const outside = mkdtempSync(join(scratch, "outside-"));
    writeFileSync(join(outside, "bad.ts"), 'import createClient from "openapi-fetch";');
    const root = mkdtempSync(join(scratch, "link-"));
    mkdirSync(join(root, "apps/hr-web/src/lib"), { recursive: true });
    writeFileSync(join(root, "apps/hr-web/vite.config.ts"), "");
    writeFileSync(join(root, "apps/hr-web/src/lib/ok.ts"), "export const ok = 1;");
    symlinkSync(outside, join(root, "apps/hr-web/src/lib/linked"));
    const { code, out } = scan(root);
    expect(out).toContain("apps/hr-web/src/lib/linked");
    expect(out).not.toContain("bad.ts");
    expect(code).toBe(1);
});

test("the example of frontend-dev-flow has no hit", () => {
    const { code, out } = scan(example);
    expect(out).toContain("no hit");
    expect(out).toContain("apps/hr-web, packages/ui, packages/web-core");
    expect(code).toBe(0);
});

type Case = [id: string, path: string, content: string];

const HITS: Case[] = [
    ["6a", COMPONENT, '<p className="bg-red-500">x</p>'],
    ["6a", "packages/ui/src/components/x.tsx", '<p className="hover:text-slate-400">x</p>'],
    ["6a", "apps/employee-web/src/components/x.tsx", '<p className="border-t-sky-200">x</p>'],
    ["6b", COMPONENT, '<p style={{ color: "#19293B" }}>x</p>'],
    ["6b", COMPONENT, '<p className="bg-[#fff]">x</p>'],
    ["6b", COMPONENT, 'const c = "rgb(0 0 0)";'],
    ["6c", COMPONENT, "<select>"],
    ["6c", COMPONENT, "<button\n    onClick={save}\n>"],
    ["6c", COMPONENT, "<table>"],
    ["6c", COMPONENT, '<input type="date" />'],
    ["6c", COMPONENT, '<input type="file" className="border" />'],
    ["6c", COMPONENT, 'if (confirm("Hapus?")) remove();'],
    ["6c", COMPONENT, '<span className="x" title="Detail">x</span>'],
    ["6d", `${HR}/app/x.tsx`, "loader: () => queryClient.ensureQueryData(options)"],
    ["6e", COMPONENT, 'const r = await fetch("/api");'],
    ["6e", `${HR}/lib/api.ts`, 'import createClient from "openapi-fetch";'],
    ["6e", `${HR}/lib/env.ts`, "export const url = process.env.API_URL;"],
    ["6e", `${HR}/features/company/company.queries.ts`, 'await fetch(url, { method: "PUT" });'],
    ["6e", "apps/employee-web/src/features/company/logo-transfer.ts", 'await fetch(url, { method: "PUT" });'],
    ["6f", `${HR}/lib/x.ts`, 'localStorage.setItem("authToken", value);'],
    ["6f", `${HR}/lib/x.ts`, 'document.cookie = "a=b";'],
    ["6g", COMPONENT, '<p className="rounded-t-xl">x</p>'],
    ["6g", COMPONENT, '<p className="rounded-[4px]">x</p>'],
    ["6g", COMPONENT, '<p className="min-w-[96px] bg-black/10">x</p>'],
    ["6h", COMPONENT, '<p className="text-[9px]">x</p>'],
    ["6h", COMPONENT, '<p className="text-[10px]">x</p>'],
    ["6h", "packages/ui/src/components/x.tsx", '<p className="text-[10.5px]">x</p>'],
    ["6h", "apps/employee-web/src/components/x.tsx", '<p className="text-[11px]">x</p>'],
    ["6h", COMPONENT, '<p className="text-[0.6200rem]">x</p>'],
    ["6h", COMPONENT, '<p className="text-[1.2em]">x</p>'],
    ["6i", `${HR}/features/x/x-form.tsx`, "export const X = 1;"],
    ["6k", COMPONENT, '<p className="hover:text-foreground/60">x</p>'],
    ["6l", COMPONENT, "useEffect(() => {\n    void listDivisionsFn({ data }).then(setRows);\n}, []);"],
    ["6l", COMPONENT, "useEffect(() => { void query.refetch(); }, [open]);"],
    ["6m", COMPONENT, "<p dangerouslySetInnerHTML={{ __html: note }} />"],
    ["6m", COMPONENT, "node.innerHTML = note;"],
    ["6n", COMPONENT, 'toast.error("x");'],
    ["6o", `${HR}/lib/x.ts`, "export let actor: Actor | null = null;"],
    ["6o", `${HR}/lib/x.ts`, "const client = new QueryClient();"],
    ["6o", "packages/web-core/src/x.ts", "const cache = new Map<string, string>();"],
    ["6p", COMPONENT, 'const ok = rights.permissions.includes("employee:write");'],
    ["6q", `${HR}/features/x/x.functions.ts`, "export const a = createServerFn().handler(() => 1);"],
    [
        "6q",
        `${HR}/features/x/x.functions.ts`,
        "export const a = createServerFn()\n    .middleware([requestScope])\n    .handler(() => 1);\n" +
            'export const b = createServerFn().middleware([operation("GET /hr/x")]).handler(() => 1);',
    ],
    ["6r", `${HR}/app/bff.x.ts`, "server: { handlers: { GET: async () => new Response() } }"],
    [
        "6r",
        `${HR}/app/bff.x.ts`,
        'handlers: {\n    GET: async () => { await requireOperation("GET /hr/x", context); },\n    POST: async () => {},\n}',
    ],
    ["6s", COMPONENT, 'import { y } from "../../y/y.schema";'],
    ["6s", `${HR}/lib/x.ts`, 'import { y } from "@hris/employee-web/y";'],
    ["6s", "packages/ui/src/components/x.tsx", 'import { y } from "../../../../apps/hr-web/src/y";'],
    ["6t", "apps/employee-web/src/sw.js", "cache.put(request, response.clone());"],
    ["6t", "apps/employee-web/src/sw.js", 'self.addEventListener("install", () => self.skipWaiting());'],
    ["6t", "apps/employee-web/src/lib/x.ts", 'const cache = await caches.open("data");'],
    ["6u", `${HR}/start.ts`, "export const startInstance = createStart(() => ({}));"],
    ["6v", COMPONENT, "<Button onClick={() => save()}>OK</Button>"],
    ["6v", COMPONENT, "<Button>\n    Ya\n</Button>"],
    ["6v", COMPONENT, "<AlertDialogCancel>Tidak</AlertDialogCancel>"],
    ["6v", COMPONENT, '<Button type="submit">Submit</Button>'],
    ["6v", COMPONENT, "<h2>Loading...</h2>"],
    ["6v", COMPONENT, '<Input placeholder="Search" />'],
    ["6v", `${HR}/features/x/x.labels.ts`, 'export const X = { a: "Data tidak valid." };'],
    ["6v", `${HR}/features/x/x.schema.ts`, 'z.string().min(1, "Name is required")'],
    ["6v", `${HR}/features/x/x.labels.ts`, "export const X = { a: `Apakah Anda yakin ingin menghapus ${name}?` };"],
    ["6v", "packages/web-core/src/messages.ts", 'export const X = { a: "Something went wrong" };'],
    ["6v", COMPONENT, "toast.success(`Divisi ${name} berhasil disimpan`);"],
    ["6w", COMPONENT, "<p>{error.message}</p>"],
    ["6w", COMPONENT, "<Alert>{query.error?.message}</Alert>"],
    ["6w", COMPONENT, "toast.success(cause.message);"],
    ["6y", COMPONENT, 'import { Table } from "@hris/ui/table";'],
    ["6y", "apps/employee-web/src/app/x.tsx", 'const part = await import("@hris/ui/table");'],
    ["6y", COMPONENT, 'import { useTable } from "@tanstack/react-table";'],
    ["6x", COMPONENT, "<p>Divisi ini tidak dapat dipilih lagi.</p>"],
    ["6x", COMPONENT, "<Alert>\n    Data ini sudah berubah.\n    <Button />\n</Alert>"],
    ["6x", COMPONENT, '<Empty text="Belum ada divisi di sini." />'],
    ["6x", COMPONENT, "<Dialog title={`Hapus divisi ${name}?`} />"],
    ["6x", COMPONENT, 'toast.success("Divisi disimpan");'],
];

test.each(HITS)("%s flags %s: %s", (id, path, content) => {
    const { code, out } = run({ [path]: `${content}\n` });
    expect(out).toContain(`[${id}]`);
    expect(out).toContain(path);
    expect(code).toBe(1);
});

const PASSES: Case[] = [
    ["6b", COMPONENT, "<p>Nomor #123</p>"],
    ["6c", COMPONENT, '<Button type="submit" />\n<Sheet title="Ubah Divisi" />\n<Table.Root />'],
    ["6c", COMPONENT, '<input\n    type="file"\n    className="sr-only"\n/>'],
    ["6c", "packages/ui/src/components/button.tsx", "<button {...props} />"],
    ["6e", `${HR}/features/x/x.server.ts`, 'import createClient from "openapi-fetch";\nawait fetch(url);'],
    ["6e", `${HR}/server/env.ts`, "schema.parse(process.env);"],
    ["6e", `${HR}/features/company/logo-transfer.ts`, 'await fetch(url, { method: "PUT" });'],
    ["6e", `${HR}/lib/x.ts`, 'import type { Client } from "openapi-fetch";\nvoid query.refetch();\n// not fetch(url)'],
    ["6g", COMPONENT, '<p className="rounded-md max-w-[calc(100%-2rem)] bg-foreground/20 ring-2">x</p>'],
    ["6h", COMPONENT, '<p className="text-[11px] text-[0.6875rem] text-[8.25pt] text-xs">x</p>'],
    ["6h", "apps/employee-web/src/components/x.tsx", '<p className="text-[12px] text-xs">x</p>'],
    ["6k", COMPONENT, '<p className="bg-primary/8 text-sm/6 text-2xl/8">x</p>'],
    ["6l", COMPONENT, "useEffect(() => {\n    channel.open();\n    return () => channel.close();\n}, []);"],
    ["6n", COMPONENT, "toast.success(DIVISION_TEXT.saved);"],
    ["6o", `${HR}/lib/x.ts`, 'const known = new Set(["a"]);\nexport function f() {\n    let n = 0;\n    return new Map();\n}'],
    ["6p", COMPONENT, 'can(rights, "POST /hr/divisions");\n<p className="hover:bg-muted" />'],
    ["6q", "apps/employee-web/src/features/x/x.functions.ts", "createServerFn().middleware([sessionOnly]).handler(() => 1);"],
    ["6q", `${HR}/features/x/x.functions.ts`, "// public: before the sign-in.\nexport const a = createServerFn().handler(() => 1);"],
    ["6r", `${HR}/app/health.ts`, "handlers: {\n    // public: the proxy asks it.\n    GET: () => new Response(),\n}"],
    ["6s", COMPONENT, 'import { x } from "../x.schema";\nimport { y } from "#/features/y/y.schema";'],
    ["6t", "apps/employee-web/src/sw.js", "caches.open(CACHE).then((cache) => cache.addAll(PRECACHE));"],
    ["6u", `${HR}/start.ts`, "const sameOrigin = createCsrfMiddleware({});"],
    ["6v", COMPONENT, "<td>{active ? \"Ya\" : \"Tidak\"}</td>\n<Table.Cell>Ya</Table.Cell>\n<Button>Simpan</Button>"],
    ["6v", COMPONENT, 'if (!context) throw new Error("Invalid context: useX is required");'],
    ["6v", COMPONENT, 'const mode = "edit";\nconst kind = { search: "Cari", back: "Kembali" };'],
    ["6w", COMPONENT, "<p>{errorText(error)}</p>\n<p>{errors.name?.message}</p>\n<p>{fieldState.error?.message}</p>"],
    ["6x", COMPONENT, '<Button>{busy ? "Menyimpan..." : "Simpan"}</Button>\n<TextField label="Nama Divisi" />'],
    ["6y", COMPONENT, 'import { DataTable } from "@hris/ui/data-table";'],
    ["6y", "packages/ui/src/components/x.tsx", 'import { useTable } from "@tanstack/react-table";'],
    ["6x", COMPONENT, "// This is a comment with a full stop.\nconst rows = data?.items ?? [];\nreturn a.b.c.d;"],
    ["6x", COMPONENT, "{/* A retry sends the same key, so it must not change. */}"],
    ["6x", `${HR}/features/x/x.labels.ts`, 'export const X_TEXT = { empty: "Belum ada divisi di sini." };'],
];

test.each(PASSES)("%s allows %s: %s", (_id, path, content) => {
    const { code, out } = run({ [path]: `${content}\n` });
    expect(out).toContain("no hit");
    expect(code).toBe(0);
});

test("a test file may use keys, a toast assertion, and module state", () => {
    const content = 'let rights = ["employee:read"];\nexpect(toast.error).not.toHaveBeenCalled();\n';
    expect(run({ [`${HR}/features/x/x.test.ts`]: content }).code).toBe(0);
});

test("6p knows each key of the API registry, also with a new action word", () => {
    const { out } = run({
        [COMPONENT]: 'const key = "account:rights_change";\n',
        "apps/api/internal/platform/permission/keys.go": 'const X Key = "account:rights_change"\n',
    });
    expect(out).toContain("[6p]");
});

test("a folder without vite.config.ts is no web app", () => {
    expect(run({ "apps/api/src/x.tsx": '<p className="bg-red-500" />\n' }).code).toBe(0);
});

describe("6j import cycles", () => {
    const feature = (app: string, from: string, to: string) => ({
        [`apps/${app}/src/features/${from}/${from}.queries.ts`]: `import { x } from "#/features/${to}/${to}.schema";\n`,
    });

    test("two features of one app import each other", () => {
        const { code, out } = run({ ...feature("hr-web", "b", "a"), ...feature("hr-web", "a", "b") });
        expect(out).toContain("[6j]");
        expect(out).toContain("a -> b -> a");
        expect(code).toBe(1);
    });

    test("one direction passes, and each app has its own graph", () => {
        expect(run({ ...feature("hr-web", "a", "b"), ...feature("employee-web", "b", "a") }).code).toBe(0);
    });
});
