import { defineConfig } from "vitest/config";

export default defineConfig({
    test: {
        projects: [
            {
                test: {
                    name: "ui",
                    environment: "happy-dom",
                    include: ["test/**/*.test.{ts,tsx}", "src/**/*.test.{ts,tsx}"],
                    setupFiles: ["test/dom.ts"],
                },
            },
        ],
    },
});
