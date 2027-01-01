import { createServerEntry, getResponseHeaders } from "@tanstack/react-start/server";
import { runWithStartContext } from "@tanstack/start-storage-context";
import { vi } from "vitest";
import { startInstance } from "#/start";
import { mockApi } from "./mock-api";

const SIGNED_IN = "__Host-hris-employee-session=token-1";

/** Runs `call` inside a real Start request: cookies, `start.ts`, and every guard. Only `fetch` is a fake (FQ03). */
export async function inRequest<T>(call: () => Promise<T> | T, { cookie = SIGNED_IN }: { cookie?: string } = {}) {
    let outcome: { value?: T; error?: unknown } = {};
    let cookies: string[] = [];
    const startOptions = await startInstance.getOptions();
    const entry = createServerEntry({
        fetch: async (request) => {
            const context = {
                request,
                startOptions,
                handlerType: "serverFn" as const,
                contextAfterGlobalMiddlewares: {},
                getRouter: () => Promise.reject(new Error("a server function needs no router")),
            };
            try {
                outcome = { value: await runWithStartContext(context, async () => call()) };
            } catch (error) {
                outcome = { error };
            }
            cookies = getResponseHeaders().getSetCookie();
            return new Response();
        },
    });
    await entry.fetch(new Request("http://localhost:3202/", { headers: { cookie } }));
    return { ...outcome, cookies };
}

export function useMockApi(options?: Parameters<typeof mockApi>[0]) {
    const api = mockApi(options);
    vi.stubGlobal("fetch", api.handle);
    return api;
}
