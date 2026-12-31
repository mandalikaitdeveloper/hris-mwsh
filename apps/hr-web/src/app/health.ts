import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/health")({
    server: {
        handlers: {
            // public: a liveness check of the web server. It calls nothing (FA10).
            GET: () => new Response(null, { status: 204 }),
        },
    },
});
