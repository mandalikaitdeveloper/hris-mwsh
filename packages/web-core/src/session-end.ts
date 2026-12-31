/**
 * When a session ends, seen from the page (BR37, ADR 0019). The clock of a computer can be wrong, so the page keeps
 * only its difference to the clock of the web server, and reads the time again on each look: a timer stops while a
 * computer sleeps.
 */
const WARN_MS = 2 * 60_000;

export type SessionEnds = { expires_at?: string | null; idle_ends_at: string };
export type SessionEnd = { state: "ok" | "warn-idle" | "warn-fixed" | "over"; minutes: number };

/** How far the page clock is ahead of the web server, measured at the answer. */
export const clockOffset = (serverNow: string, pageNow: number) => pageNow - Date.parse(serverNow);

/** `minutes` is the time left, rounded up. The fixed end wins when it is not later than the idle end. */
export function sessionEnd({ expires_at, idle_ends_at }: SessionEnds, offset: number, pageNow: number): SessionEnd {
    const idle = Date.parse(idle_ends_at);
    const fixed = expires_at ? Date.parse(expires_at) : Number.POSITIVE_INFINITY;
    const left = Math.min(idle, fixed) - (pageNow - offset);
    const minutes = Math.max(0, Math.ceil(left / 60_000));
    if (left <= 0) return { state: "over", minutes };
    if (left > WARN_MS) return { state: "ok", minutes };
    return { state: fixed <= idle ? "warn-fixed" : "warn-idle", minutes };
}
