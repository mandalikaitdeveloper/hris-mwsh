import assert from "node:assert/strict";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { generate, operationGates } from "./generate";

const operation = (extension: Record<string, string>) => ({
    ...extension,
    responses: { "204": { description: "No Content" } },
});

const document = (paths: Record<string, unknown>) => ({
    openapi: "3.1.0",
    info: { title: "Small", version: "1" },
    paths,
});

test("each operation gets the gate of its extension", () => {
    const gates = operationGates(
        document({
            "/auth/sign-out": { post: operation({ "x-permission": "public" }) },
            "/hr/session": { get: operation({ "x-permission": "session" }) },
            "/hr/accounts/{id}": {
                parameters: [],
                get: operation({ "x-permission": "account:access" }),
            },
            "/hr/options": { get: operation({ "x-reference": "employee" }) },
        }),
    );
    assert.deepEqual(gates, {
        "POST /auth/sign-out": { public: true },
        "GET /hr/session": { session: true },
        "GET /hr/accounts/{id}": { permission: "account:access" },
        "GET /hr/options": { reference: "employee" },
    });
});

test("an operation without x-permission fails the generation and is named (H08)", () => {
    const bad = document({ "/hr/open": { delete: operation({}) } });
    assert.throws(() => operationGates(bad), /DELETE \/hr\/open/);
});

test("the two files are written from the document", async () => {
    const out = await mkdtemp(join(tmpdir(), "api-client-"));
    try {
        await generate(document({ "/hr/session": { get: operation({ "x-permission": "session" }) } }), out);
        const schema = await readFile(join(out, "schema.d.ts"), "utf8");
        const operations = await readFile(join(out, "operations.ts"), "utf8");
        assert.match(schema, /"\/hr\/session"/);
        assert.match(operations, /"GET \/hr\/session": \{"session":true\}/);
        assert.match(operations, /as const;/);
    } finally {
        await rm(out, { recursive: true });
    }
});
