import { beforeAll } from "vitest";

/**
 * Loads the whole server of the app before the first test of a file.
 * Start imports the route tree on the first request, not with the server entry. Vitest transforms each module then:
 * 3 to 6 s on a free computer, and more under load. Only this step has a longer limit; each test keeps its 5 s.
 */
export function loadServerFirst() {
    beforeAll(async () => {
        const { default: server } = await import("@tanstack/react-start/server-entry");
        await server.fetch(new Request("http://localhost:3202/health")); // it calls no API
    }, 60_000);
}
