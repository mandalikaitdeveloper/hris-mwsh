import { afterEach, expect, test, vi } from "vitest";
import { createServerFnFetch } from "./server-fn-fetch";

afterEach(() => vi.unstubAllGlobals());

test("a body that the web server refuses has its own text, without a build header (S06)", async () => {
    vi.stubGlobal("fetch", async () => new Response(null, { status: 413 }));
    await expect(createServerFnFetch(() => "1")("/_serverFn/x")).rejects.toMatchObject({
        status: 413,
        code: "payload_too_large",
    });
});
