import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import type { Plugin } from "vite";

const OFFLINE = "/offline.html";
const ICON = "/bff/icon/192";

/** Writes /sw.js during the browser build: `src/sw.js` with the list of the hashed build files and the icon (FA13). */
export function serviceWorker(): Plugin {
    return {
        name: "hris-service-worker",
        apply: "build",
        applyToEnvironment: ({ name }) => name === "client",
        generateBundle(_options, bundle) {
            const files = Object.keys(bundle).filter((name) => /^assets\/.+\.(js|css|woff2)$/.test(name));
            const precache = [OFFLINE, ICON, ...files.map((name) => `/${name}`).sort()];
            const source = readFileSync(new URL("./src/sw.js", import.meta.url), "utf8");
            const offline = readFileSync(new URL(`./public${OFFLINE}`, import.meta.url), "utf8");
            const version = createHash("sha256")
                .update(source + offline + precache.join())
                .digest("hex")
                .slice(0, 12);
            const head = `const VERSION = "${version}";\nconst PRECACHE = ${JSON.stringify(precache)};\n`;
            this.emitFile({ type: "asset", fileName: "sw.js", source: head + source });
        },
    };
}
