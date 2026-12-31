import { expect, test } from "vitest";
import { clockOffset, sessionEnd } from "./session-end";

/** An HR session of 08.00: the fixed end is 20.00 (BR7). Times are UTC for a simple read. */
const at = (time: string) => Date.parse(`2027-01-04T${time}Z`);
const iso = (time: string) => new Date(at(time)).toISOString();
const ends = (idle: string) => ({ expires_at: iso("20:00:00"), idle_ends_at: iso(idle) });

/** The page clock is 40 minutes ahead of the web server: only the difference counts (N4). */
const WRONG = 40 * 60_000;

test("AC52: without use since 10.00 the warning shows at 10.28, and after Tetap Masuk the idle end is 10.59", () => {
    const offset = clockOffset(iso("10:00:00"), at("10:00:00") + WRONG);
    const state = (time: string, idle: string) => sessionEnd(ends(idle), offset, at(time) + WRONG);

    expect(state("10:27:59", "10:30:00").state).toBe("ok");
    expect(state("10:28:00", "10:30:00")).toEqual({ state: "warn-idle", minutes: 2 });
    expect(state("10:29:00", "10:30:00")).toEqual({ state: "warn-idle", minutes: 1 });
    // The read of "Tetap Masuk" at 10.29 answers a new idle end.
    expect(state("10:29:00", "10:59:00")).toEqual({ state: "ok", minutes: 30 });
    expect(state("10:59:00", "10:59:00")).toEqual({ state: "over", minutes: 0 });
});

test("AC53: at 19.58 the fixed end comes first and offers no way to stay", () => {
    const offset = clockOffset(iso("19:58:00"), at("19:58:00") - WRONG);
    const state = (time: string) => sessionEnd(ends("20:28:00"), offset, at(time) - WRONG);

    expect(state("19:57:59").state).toBe("ok");
    expect(state("19:58:00")).toEqual({ state: "warn-fixed", minutes: 2 });
    expect(state("20:00:00")).toEqual({ state: "over", minutes: 0 });
});

test("AC53: the fixed end wins also when both ends are the same moment", () => {
    expect(sessionEnd(ends("20:00:00"), 0, at("19:59:00"))).toEqual({ state: "warn-fixed", minutes: 1 });
});

test("AC52: an employee session has no fixed end", () => {
    const own = { expires_at: null, idle_ends_at: iso("20:00:00") };
    expect(sessionEnd(own, 0, at("19:59:00"))).toEqual({ state: "warn-idle", minutes: 1 });
});
