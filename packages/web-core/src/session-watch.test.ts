import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { webError } from "./app-error";
import { appError } from "./server/api-error";
import { watchSessionEnd } from "./session-watch";

/** An HR session of 08.00, last used 10.00: the fixed end is 20.00, the idle end 10.30 (BR7). */
const at = (time: string) => new Date(`2027-01-04T${time}Z`);
const iso = (time: string) => at(time).toISOString();
const answer = (now: string, idle = "10:30:00") => ({
    expires_at: iso("20:00:00"),
    idle_ends_at: iso(idle),
    server_now: iso(now),
});

let shown: EventTarget;
let doc: EventTarget & { visibilityState: string };
const stops: (() => void)[] = [];

beforeEach(() => {
    vi.useFakeTimers({ now: at("10:00:00") });
    shown = new EventTarget();
    doc = Object.assign(new EventTarget(), { visibilityState: "visible" });
    vi.stubGlobal("window", shown);
    vi.stubGlobal("document", doc);
});
afterEach(() => {
    for (const stop of stops.splice(0)) stop();
    vi.useRealTimers();
    vi.unstubAllGlobals();
});

function watch(refresh: (background: boolean) => Promise<ReturnType<typeof answer>>) {
    const onState = vi.fn();
    const call = vi.fn(refresh);
    const stop = watchSessionEnd({ session: answer("10:00:00"), onState, refresh: call });
    stops.push(stop);
    return { onState, refresh: call, stop, last: () => onState.mock.lastCall?.[0] };
}

const tick = () => vi.advanceTimersByTimeAsync(5_000);
const unused = () => Promise.resolve(answer("10:28:00"));
const dead = () => Promise.reject(appError(401, "unauthenticated", "r"));
const restore = (persisted: boolean) => shown.dispatchEvent(Object.assign(new Event("pageshow"), { persisted }));

test("AC52: nothing is asked while the end is far", async () => {
    const { refresh, last } = watch(unused);
    await vi.advanceTimersByTimeAsync(60_000);
    expect(refresh).not.toHaveBeenCalled();
    expect(last()).toEqual({ state: "ok", minutes: 29 });
});

test("AC52: the warning shows at 10.28, after one background read", async () => {
    const { refresh, onState, last } = watch(() => Promise.resolve(answer("10:28:00")));
    vi.setSystemTime(at("10:27:55"));
    await tick();
    expect(refresh).toHaveBeenCalledExactlyOnceWith(true);
    expect(last()).toEqual({ state: "warn-idle", minutes: 2 });
    await vi.advanceTimersByTimeAsync(30_000);
    expect(refresh).toHaveBeenCalledOnce();
    expect(onState.mock.calls.filter(([state]) => state.state === "warn-idle")).toHaveLength(1);
});

test("AC52: another tab moved the end, so no warning shows", async () => {
    const { onState, last } = watch(() => Promise.resolve(answer("10:28:00", "10:59:00")));
    vi.setSystemTime(at("10:28:00"));
    await tick();
    expect(last()).toEqual({ state: "ok", minutes: 31 });
    expect(onState.mock.calls.every(([state]) => state.state === "ok")).toBe(true);
});

test("a sleeping computer: one tick after 40 minutes asks once and reports the end", async () => {
    const { refresh, last } = watch(dead);
    vi.setSystemTime(at("10:40:00"));
    await tick();
    expect(refresh).toHaveBeenCalledExactlyOnceWith(true);
    expect(last()).toEqual({ state: "over", minutes: 0 });
});

test("a sleeping computer: another tab kept the session alive, so it is not over", async () => {
    const { last } = watch(() => Promise.resolve(answer("10:40:00", "11:00:00")));
    vi.setSystemTime(at("10:40:00"));
    await tick();
    expect(last()).toEqual({ state: "ok", minutes: 20 });
});

test("the end asks again after a warning, because the end can have moved", async () => {
    const { refresh, last } = watch(() => Promise.resolve(answer(new Date().toISOString().slice(11, 19))));
    vi.setSystemTime(at("10:28:00"));
    await tick();
    vi.setSystemTime(at("10:30:00"));
    await tick();
    expect(refresh).toHaveBeenCalledTimes(2);
    expect(last()).toEqual({ state: "over", minutes: 0 });
});

test.each([
    ["back from the history", () => restore(true)],
    ["a tab that becomes visible", () => doc.dispatchEvent(new Event("visibilitychange"))],
    ["a window that gets the focus", () => shown.dispatchEvent(new Event("focus"))],
])("AC33: %s asks the API and sees a session that ended elsewhere", async (_name, act) => {
    const { refresh, last } = watch(dead);
    act();
    await vi.advanceTimersByTimeAsync(0);
    expect(refresh).toHaveBeenCalledExactlyOnceWith(true);
    expect(last()).toEqual({ state: "over", minutes: 0 });
});

test("a first show of the page and a hidden tab ask nothing", async () => {
    const { refresh } = watch(dead);
    restore(false);
    doc.visibilityState = "hidden";
    doc.dispatchEvent(new Event("visibilitychange"));
    await vi.advanceTimersByTimeAsync(0);
    expect(refresh).not.toHaveBeenCalled();
});

test("signs at the same moment share one read", async () => {
    const { refresh } = watch(() => Promise.resolve(answer("10:00:00")));
    doc.dispatchEvent(new Event("visibilitychange"));
    shown.dispatchEvent(new Event("focus"));
    await vi.advanceTimersByTimeAsync(0);
    expect(refresh).toHaveBeenCalledOnce();
});

test("without a network the known ends still warn", async () => {
    const { last } = watch(() => Promise.reject(webError(0, "no_connection")));
    vi.setSystemTime(at("10:28:00"));
    await tick();
    expect(last()).toEqual({ state: "warn-idle", minutes: 2 });
});

test("the clock of the answer counts, also when the watcher starts later", async () => {
    const onState = vi.fn();
    vi.setSystemTime(at("10:10:00"));
    const receivedAt = at("10:00:00").getTime();
    stops.push(watchSessionEnd({ session: answer("10:00:00"), receivedAt, onState, refresh: vi.fn() }));
    expect(onState).toHaveBeenLastCalledWith({ state: "ok", minutes: 20 });
});

test("the cleanup ends the ticks, the listeners, and a late answer", async () => {
    let late: (value: ReturnType<typeof answer>) => void = () => {};
    const { refresh, onState, stop } = watch(() => new Promise((resolve) => (late = resolve)));
    shown.dispatchEvent(new Event("focus"));
    stop();
    const reports = onState.mock.calls.length;
    late(answer("10:00:00", "10:01:00"));
    vi.setSystemTime(at("11:00:00"));
    shown.dispatchEvent(new Event("focus"));
    restore(true);
    await tick();
    expect(refresh).toHaveBeenCalledOnce();
    expect(onState).toHaveBeenCalledTimes(reports);
});

test("AC52: a page clock that is 40 minutes wrong changes nothing", async () => {
    vi.setSystemTime(at("10:40:00"));
    const { refresh, last } = watch(() => Promise.resolve(answer("10:28:00")));
    expect(last()).toEqual({ state: "ok", minutes: 30 });
    vi.setSystemTime(at("11:08:00"));
    await tick();
    expect(refresh).toHaveBeenCalledOnce();
    expect(last()).toMatchObject({ state: "warn-idle" });
});
