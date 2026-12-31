import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { createFileRoute } from "@tanstack/react-router";
import { env } from "#/server/env";

/** The only four names. The path of a request never becomes a file name. */
const FILES: Record<string, string> = {
    "192": "icon-192.png",
    "512": "icon-512.png",
    "maskable-512": "icon-maskable-512.png",
    "apple-180": "icon-apple-180.png",
};

export const Route = createFileRoute("/bff/icon/$size")({
    server: {
        handlers: {
            // public: the icon of the deployment shows before a sign-in (AC57).
            GET: async ({ params }) => {
                if (!Object.hasOwn(FILES, params.size)) return new Response(null, { status: 404 });
                const file = FILES[params.size] as string; // reason: checked with hasOwn above
                const own = env.APP_ICON_DIR && (await readFile(join(env.APP_ICON_DIR, file)).catch(() => undefined));
                // Without an own file the default of `public/` answers.
                if (!own) return new Response(null, { status: 302, headers: { Location: `/icon-${params.size}.png` } });
                return new Response(new Uint8Array(own), { headers: { "Content-Type": "image/png" } });
            },
        },
    },
});
