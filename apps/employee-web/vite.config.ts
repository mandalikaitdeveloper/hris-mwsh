import tailwindcss from "@tailwindcss/vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import react from "@vitejs/plugin-react";
import { nitro } from "nitro/vite";
import { defineConfig } from "vite";
import { serviceWorker } from "./service-worker.plugin";

const build = process.env.BUILD_ID ?? Date.now().toString(36);

export default defineConfig({
    // Read by the server only (`src/lib/app-build.ts`). A tab compares it with the release that made its page (FA15).
    define: { "import.meta.env.VITE_BUILD_ID": JSON.stringify(build) },
    resolve: { tsconfigPaths: true },
    server: { port: 3202 },
    plugins: [
        tailwindcss(),
        // Start blocks `*.server.*` and files with the `server-only` marker in the browser code: the build fails (FA02).
        tanstackStart({ router: { routesDirectory: "app" } }),
        nitro({ preset: "bun" }),
        react(),
        serviceWorker(), // last: it lists the files that the others made
    ],
});
