import tailwindcss from "@tailwindcss/vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import react from "@vitejs/plugin-react";
import { nitro } from "nitro/vite";
import { defineConfig } from "vite";

export default defineConfig({
    resolve: { tsconfigPaths: true },
    server: { port: 3201 },
    plugins: [
        tailwindcss(),
        // Start blocks `*.server.*` and files with the `server-only` marker in the browser code: the build fails (FA02).
        tanstackStart({ router: { routesDirectory: "app" } }),
        nitro({ preset: "bun" }),
        react(),
    ],
});
