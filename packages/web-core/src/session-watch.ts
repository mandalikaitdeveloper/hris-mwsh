/**
 * Watches for the end of the session of a signed-in page (BR25, BR37, ADR 0019). Browser only. A timer stops while a
 * computer sleeps, so each look compares the ends with the clock, and no look trusts a count of ticks.
 */
import { AppError } from "./app-error";
import { clockOffset, type SessionEnd, sessionEnd, type SessionEnds } from "./session-end";

const TICK_MS = 5_000;

/** A session answer with the clock of the web server at that answer. */
export type SessionClock = SessionEnds & { server_now: string };

type Options = {
    session: SessionClock;
    /** The page clock when the answer arrived, when the watcher starts later than that. */
    receivedAt?: number;
    onState: (state: SessionEnd) => void;
    /** Reads the session again. `background` marks a read that must not move the idle end (S31). */
    refresh: (background: boolean) => Promise<SessionClock>;
};

/** Returns its cleanup. A new session answer, for example after "Tetap Masuk", starts a new watcher. */
export function watchSessionEnd({ session, receivedAt = Date.now(), onState, refresh }: Options): () => void {
    let ends = session;
    let offset = clockOffset(session.server_now, receivedAt);
    let asked = "";
    let shown = "";
    let asking = false;
    let dead = false;
    let stopped = false;

    const read = () => sessionEnd(ends, offset, Date.now());
    const question = ({ state }: SessionEnd) => `${state} ${ends.idle_ends_at} ${ends.expires_at}`;

    function report(next: SessionEnd) {
        const key = `${next.state} ${next.minutes}`;
        if (key === shown) return;
        shown = key;
        onState(next);
    }

    async function ask() {
        if (asking) return;
        asking = true;
        try {
            ends = await refresh(true);
            offset = clockOffset(ends.server_now, Date.now());
        } catch (cause) {
            // Any other failure leaves the known ends: they still hold.
            dead = cause instanceof AppError && cause.code === "unauthenticated";
        }
        asking = false;
        if (stopped) return;
        const next: SessionEnd = dead ? { state: "over", minutes: 0 } : read();
        asked = question(next);
        report(next);
    }

    /** `check`: a sign that the session may have ended elsewhere, so ask even when the known ends are far. */
    function look(check: boolean) {
        if (dead) return;
        const next = read();
        // Before a warning or the end, ask once: another tab can have moved the end.
        if (check || (next.state !== "ok" && asked !== question(next))) void ask();
        else if (!asking) report(next);
    }

    const visible = () => {
        if (document.visibilityState === "visible") look(true);
    };
    const restored = (event: Event) => {
        if ((event as PageTransitionEvent).persisted) look(true); // reason: a `pageshow` event
    };
    const focused = () => look(true);

    const timer = setInterval(() => look(false), TICK_MS);
    document.addEventListener("visibilitychange", visible);
    window.addEventListener("pageshow", restored);
    window.addEventListener("focus", focused);
    look(false);

    return () => {
        stopped = true;
        clearInterval(timer);
        document.removeEventListener("visibilitychange", visible);
        window.removeEventListener("pageshow", restored);
        window.removeEventListener("focus", focused);
    };
}
