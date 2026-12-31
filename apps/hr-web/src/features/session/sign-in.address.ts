import { safeRedirect } from "@hris/web-core/safe-redirect";

/** Where the browser goes next. The target stays in the address over the code and the setup page, a path only. */
export function nextAddress(next: "session" | "code" | "setup", target: string | undefined) {
    const path = safeRedirect(target);
    if (next === "session") return path;
    return path === "/" ? `/login/${next}` : `/login/${next}?${new URLSearchParams({ redirect: path })}`;
}
