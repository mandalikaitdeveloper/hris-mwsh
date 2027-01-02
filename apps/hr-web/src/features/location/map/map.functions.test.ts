// The real server function inside a real Start request. No API call happens.
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { inRequest, useMockApi } from "../../../../test/request";

const saved = { ...process.env };
beforeEach(() => vi.resetModules()); // `env.ts` reads the variables once per server start
afterEach(() => {
    process.env = { ...saved };
    vi.unstubAllGlobals();
});

const style = async (cookie?: string) => {
    const { mapStyleFn } = await import("./map.functions");
    return inRequest(() => mapStyleFn(), { cookie });
};

test("the browser learns the style address of the deployment, without an API call (FA02, FA10)", async () => {
    const api = useMockApi();
    process.env.MAP_STYLE_URL = "https://tiles.example.test/styles/liberty";
    expect((await style()).value).toEqual({ styleUrl: "https://tiles.example.test/styles/liberty" });
    expect(api.seen).toHaveLength(0);
});

test("without the setting there is no style address", async () => {
    useMockApi();
    process.env.MAP_STYLE_URL = "";
    expect((await style()).value).toEqual({ styleUrl: null });
});
