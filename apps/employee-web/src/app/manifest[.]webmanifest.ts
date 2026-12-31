import { createFileRoute } from "@tanstack/react-router";
import { webManifest } from "#/lib/manifest";
import { env } from "#/server/env";

export const Route = createFileRoute("/manifest.webmanifest")({
    server: {
        handlers: {
            // public: a phone reads the manifest without a session, and it names the deployment only (AC57).
            GET: () =>
                new Response(JSON.stringify(webManifest(env.APP_NAME)), {
                    headers: { "Content-Type": "application/manifest+json" },
                }),
        },
    },
});
