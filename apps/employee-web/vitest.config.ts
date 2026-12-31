import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import { defineConfig } from "vitest/config";

const shared = { resolve: { tsconfigPaths: true } };

export default defineConfig({
    test: {
        projects: [
            {
                ...shared,
                // The Start plugin compiles the server functions, so a test runs the real guard chain.
                plugins: [tanstackStart({ router: { routesDirectory: "app" } })],
                test: {
                    name: "server",
                    // The cache skips the plugin on the next run, and then no server function has an id.
                    fsModuleCache: false,
                    environment: "node",
                    include: ["src/**/*.test.ts"],
                    // Vitest empties CSS imports. The manifest reads the color tokens from this file (`?raw`).
                    css: { include: [/packages\/ui\/src\/styles\.css/] },
                    setupFiles: ["test/env.ts"],
                },
            },
            {
                ...shared,
                test: {
                    name: "ui",
                    environment: "happy-dom",
                    include: ["src/**/*.test.tsx"],
                    setupFiles: ["test/env.ts", "test/dom.ts"],
                },
            },
        ],
    },
});
