const HERE = "http://here.invalid";

function localPath(target: string): string | null {
    const url = URL.parse(target, HERE); // null for `//[`, where `new URL` throws
    return url?.origin === HERE ? url.pathname + url.search : null;
}

/** Only a path of this site (FS04). It checks its result again: the parser turns `/.//evil.test` into `//evil.test`. */
export function safeRedirect(target: string | undefined, fallback = "/"): string {
    const path = target?.startsWith("/") ? localPath(target) : null;
    return path !== null && localPath(path) === path ? path : fallback;
}
