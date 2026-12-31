import { createIsomorphicFn } from "@tanstack/react-start";

/**
 * The release that made this page. The page carries it in a `meta` tag, not in the JavaScript: an id in the code would
 * change the name of every file on each release, and the browser would load them all again.
 */
export const appBuild = createIsomorphicFn()
    .server(() => import.meta.env.VITE_BUILD_ID)
    .client(() => document.querySelector<HTMLMetaElement>('meta[name="app-build"]')?.content ?? "");
