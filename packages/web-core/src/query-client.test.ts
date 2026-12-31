import { afterEach, expect, test, vi } from "vitest";
import { webError } from "./app-error";
import { createQueryClient } from "./query-client";
import { appError } from "./server/api-error";

afterEach(() => vi.unstubAllGlobals());

async function run(cause: unknown) {
    vi.stubGlobal("window", {});
    const ended = vi.fn();
    const client = createQueryClient(ended);
    const fn = vi.fn(() => Promise.reject(cause));
    await client.query({ queryKey: ["x"], queryFn: fn, retryDelay: 0 }).catch(() => {});
    await client
        .getMutationCache()
        .build(client, { mutationFn: () => Promise.reject(cause) })
        .execute(undefined)
        .catch(() => {});
    return { ended, fn };
}

test("a 401 with the code unauthenticated ends the session, for a read and a save (N5)", async () => {
    const { ended, fn } = await run(appError(401, "unauthenticated", "r"));
    expect(ended).toHaveBeenCalledTimes(2);
    expect(fn).toHaveBeenCalledTimes(1);
});

test("a wrong password at a sign-in form is no end of a session", async () => {
    const { ended } = await run(appError(401, "invalid_credentials", "r"));
    expect(ended).not.toHaveBeenCalled();
});

test("a lost network repeats a read at most twice (FD13)", async () => {
    const { fn, ended } = await run(webError(0, "no_connection"));
    expect(fn).toHaveBeenCalledTimes(3);
    expect(ended).not.toHaveBeenCalled();
});

test("a fault of the code is no lost network, so the read does not repeat (FD13)", async () => {
    const { fn } = await run(new TypeError("x is not a function"));
    expect(fn).toHaveBeenCalledTimes(1);
});
