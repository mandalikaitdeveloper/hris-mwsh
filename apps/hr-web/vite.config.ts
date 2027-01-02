import tailwindcss from "@tailwindcss/vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import react from "@vitejs/plugin-react";
import { nitro } from "nitro/vite";
import { defineConfig } from "vite";

const build = process.env.BUILD_ID ?? Date.now().toString(36);

export default defineConfig({
    // Read by the server only (`src/lib/app-build.ts`). A tab compares it with the release that made its page (FA15).
    define: { "import.meta.env.VITE_BUILD_ID": JSON.stringify(build) },
    resolve: { tsconfigPaths: true },
    server: { port: 3201 },
    plugins: [
        tailwindcss(),
        // Start blocks `*.server.*` and files with the `server-only` marker in the browser code: the build fails (FA02).
        tanstackStart({ router: { routesDirectory: "app" } }),
        // The plugin gives the map worker, a static file, its own policy at run time (ADR 0029).
        nitro({ preset: "bun", plugins: ["./src/server/worker-policy.ts"] }),
        react(),
    ],
});
