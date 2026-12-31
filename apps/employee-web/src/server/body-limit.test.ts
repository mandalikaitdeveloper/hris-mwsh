import { fileURLToPath } from "node:url";
import { createNitro } from "nitro/builder";
import { expect, test } from "vitest";

const root = fileURLToPath(new URL("../..", import.meta.url));

// The web server reads a body before the validator of a server function runs, so the server itself sets the limit.
test("the built server takes its body limit of 64 KB from the server entry of the app (S06)", async () => {
    const nitro = await createNitro({ rootDir: root });
    const entry = nitro.options.serverEntry || undefined;
    await nitro.close();
    expect(entry?.handler).toBe(`${root}server.ts`);
    const { default: options } = await import(/* @vite-ignore */ `${root}server.ts`);
    expect(options).toEqual({ maxRequestBodySize: 64 * 1024 });
});
