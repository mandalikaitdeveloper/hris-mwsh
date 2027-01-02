// The real server function inside a real Start request. No API call happens.
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useMockApi } from "../../../../test/request";

const saved = { ...process.env };
beforeEach(() => vi.resetModules()); // `env.ts` reads the variables once per server start
afterEach(() => {
    process.env = { ...saved };
    vi.unstubAllGlobals();
});

const style = async (cookie?: string) => {
    // After `resetModules`, the request helper and the function must share one `AppError` class.
    const { inRequest } = await import("../../../../test/request");
    const { mapStyleFn } = await import("./map.functions");
    return inRequest(() => mapStyleFn(), { cookie });
};

test("a signed-in person learns the style address of the deployment, after the session read only (FS01)", async () => {
    const api = useMockApi();
    process.env.MAP_STYLE_URL = "https://tiles.example.test/styles/liberty";
    expect((await style()).value).toEqual({ styleUrl: "https://tiles.example.test/styles/liberty" });
    expect(api.seen).toHaveLength(1);
});

test("without a session the address stays on the server, and no API call happens (FS01)", async () => {
    const api = useMockApi();
    process.env.MAP_STYLE_URL = "https://tiles.example.test/styles/liberty?key=1";
    const { value, error } = await style("");
    expect(value).toBeUndefined();
    expect(error).toMatchObject({ status: 401, code: "unauthenticated" });
    expect(api.seen).toHaveLength(0);
});

test("without the setting there is no style address", async () => {
    useMockApi();
    process.env.MAP_STYLE_URL = "";
    expect((await style()).value).toEqual({ styleUrl: null });
});
