// The manifest of the installable app and the head that names it (AC54, AC57, N7).
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Route as rootRoute } from "#/app/__root"; // at the top: its transform does not count into a test

const saved = { ...process.env };
beforeEach(() => vi.resetModules()); // `env.ts` reads the variables once per server start
afterEach(() => {
    process.env = { ...saved };
});

type Manifest = Record<string, unknown> & {
    name: string;
    icons: { src: string; sizes: string; purpose?: string }[];
};

async function manifest(): Promise<{ response: Response; body: Manifest }> {
    const { Route } = await import("#/app/manifest[.]webmanifest");
    const handlers = Route.options.server?.handlers as { GET: () => Response | Promise<Response> }; // reason: one method
    const response = await handlers.GET();
    return { response, body: (await response.clone().json()) as Manifest };
}

test("AC54: the manifest has what a browser needs to offer the install", async () => {
    const { response, body } = await manifest();
    expect(response.headers.get("content-type")).toContain("application/manifest+json");
    expect(body).toMatchObject({ id: "/", start_url: "/", scope: "/", display: "standalone", lang: "id" });
    expect(body.icons).toEqual([
        { src: "/bff/icon/192", sizes: "192x192", type: "image/png" },
        { src: "/bff/icon/512", sizes: "512x512", type: "image/png" },
        { src: "/bff/icon/maskable-512", sizes: "512x512", type: "image/png", purpose: "maskable" },
    ]);
});

test("AC54: the colors are the tokens of the design", async () => {
    const tokens = readFileSync(createRequire(import.meta.url).resolve("@hris/ui/styles.css"), "utf8");
    const token = (name: string) => new RegExp(`--${name}: (#[0-9a-f]{6});`).exec(tokens)?.[1];
    const { body } = await manifest();
    expect(body.background_color).toBe(token("background"));
    expect(body.theme_color).toBe(token("sidebar"));
});

test.each(["Contoh Karyawan", "Nama Kedua"])("AC57: the manifest is named %s by the environment", async (name) => {
    process.env.APP_NAME = name;
    const { body } = await manifest();
    expect(body.name).toBe(name);
});

test("AC54: the head links the manifest and preloads the body font once", () => {
    const head = rootRoute.options.head as (context: unknown) => { links: Record<string, string>[] };
    const { links } = head({ loaderData: { name: "HRIS Karyawan" } });
    expect(links).toContainEqual({ rel: "manifest", href: "/manifest.webmanifest" });
    const preload = links.filter((link) => link.rel === "preload");
    expect(preload).toEqual([
        {
            rel: "preload",
            as: "font",
            type: "font/woff2",
            href: expect.stringContaining("poppins-latin-400"),
            crossOrigin: "anonymous",
        },
    ]);
});
