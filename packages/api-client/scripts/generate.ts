// Writes `src/schema.d.ts` and `src/operations.ts` from the contract of the API (FD01). Both files are ignored by Git.
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import openapiTS, { astToString } from "openapi-typescript";

export type Gate = { permission: string } | { reference: string } | { session: true } | { public: true };

type Operation = { "x-permission"?: string; "x-reference"?: string };
type Document = { paths?: Record<string, unknown> };

const METHODS = ["get", "put", "post", "delete", "patch"];

function gate(name: string, { "x-permission": permission, "x-reference": reference }: Operation): Gate {
    if (permission === "public") return { public: true };
    if (permission === "session") return { session: true };
    if (permission) return { permission };
    // An options endpoint declares a reference in place of a permission (S27).
    if (reference) return { reference };
    throw new Error(`${name} declares no x-permission (H08)`);
}

/** One gate per operation, keyed "METHOD /path". An operation without one stops the generation. */
export function operationGates({ paths = {} }: Document): Record<string, Gate> {
    const entries = Object.entries(paths).flatMap(([path, item]) =>
        Object.entries(item as object) // reason: a path item is an object
            .filter(([method]) => METHODS.includes(method))
            .map(([method, operation]) => {
                const name = `${method.toUpperCase()} ${path}`;
                return [name, gate(name, operation as Operation)] as const; // reason: a method key holds an operation
            }),
    );
    return Object.fromEntries(entries);
}

const BANNER = "// Generated from apps/api/openapi.json. Never edit (FD01).\n";

export async function generate(document: Document, outDir: string) {
    const rows = Object.entries(operationGates(document))
        .map(([name, value]) => `    ${JSON.stringify(name)}: ${JSON.stringify(value)},`)
        .join("\n");
    const types = astToString(await openapiTS(document as Parameters<typeof openapiTS>[0])); // reason: read from JSON
    await mkdir(outDir, { recursive: true });
    await writeFile(join(outDir, "schema.d.ts"), BANNER + types);
    await writeFile(
        join(outDir, "operations.ts"),
        `${BANNER}export const operations = {\n${rows}\n} as const;\nexport type Operation = keyof typeof operations;\n`,
    );
}

if (import.meta.main) {
    const source = join(import.meta.dirname, "../../../apps/api/openapi.json");
    await generate(JSON.parse(await readFile(source, "utf8")), join(import.meta.dirname, "../src"));
}
