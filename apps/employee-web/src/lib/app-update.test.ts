// How the page learns of a new version and starts it only on demand (AC54, FA14, DS-EMP06).
import { NEW_BUILD_EVENT } from "@hris/web-core/server-fn-fetch";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { watchAppUpdate } from "./app-update";

class Worker extends EventTarget {
    state = "installed";
    postMessage = vi.fn();
}

let registration: EventTarget & { waiting: Worker | null; installing: Worker | null; update: () => Promise<void> };
let serviceWorker: EventTarget & { controller: object | null; register: ReturnType<typeof vi.fn> };
let reload: ReturnType<typeof vi.fn>;
let hidden = false;

beforeEach(() => {
    registration = Object.assign(new EventTarget(), {
        waiting: null as Worker | null,
        installing: null as Worker | null,
        update: vi.fn(async () => {}),
    });
    serviceWorker = Object.assign(new EventTarget(), {
        controller: {} as object | null,
        register: vi.fn(async () => registration),
    });
    reload = vi.fn();
    hidden = false;
    vi.stubEnv("PROD", true);
    vi.stubGlobal("navigator", { serviceWorker });
    vi.stubGlobal("window", Object.assign(new EventTarget(), { location: { reload } }));
    vi.stubGlobal("document", Object.defineProperty(new EventTarget(), "hidden", { get: () => hidden }));
});
afterEach(() => {
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
});

const settle = () => new Promise((resolve) => setTimeout(resolve));

test("AC54: the worker is registered at the root and checked without the HTTP cache", async () => {
    watchAppUpdate(vi.fn());
    await settle();
    expect(serviceWorker.register).toHaveBeenCalledWith("/sw.js", { updateViaCache: "none" });
});

test("AC54: a waiting version is offered, and it starts and reloads only when asked (FA14)", async () => {
    const waiting = new Worker();
    registration.waiting = waiting;
    const onReady = vi.fn();
    watchAppUpdate(onReady);
    await settle();
    expect(onReady).toHaveBeenCalledOnce();
    expect(waiting.postMessage).not.toHaveBeenCalled();

    serviceWorker.dispatchEvent(new Event("controllerchange")); // another tab: no reload by itself
    expect(reload).not.toHaveBeenCalled();

    onReady.mock.calls[0]?.[0]();
    expect(waiting.postMessage).toHaveBeenCalledWith("activate");
    expect(reload).not.toHaveBeenCalled();
    serviceWorker.dispatchEvent(new Event("controllerchange"));
    expect(reload).toHaveBeenCalledOnce();
});

test("AC54: a version that another tab already started just loads the page", async () => {
    const waiting = new Worker();
    registration.waiting = waiting;
    const onReady = vi.fn();
    watchAppUpdate(onReady);
    await settle();
    waiting.state = "activated";
    onReady.mock.calls[0]?.[0]();
    expect(reload).toHaveBeenCalledOnce();
});

test("AC54: a version that installs later is offered too", async () => {
    const onReady = vi.fn();
    watchAppUpdate(onReady);
    await settle();
    const installing = new Worker();
    registration.installing = installing;
    registration.dispatchEvent(new Event("updatefound"));
    registration.waiting = installing;
    installing.dispatchEvent(new Event("statechange"));
    expect(onReady).toHaveBeenCalledOnce();
});

test("AC54: the first install is no update", async () => {
    serviceWorker.controller = null;
    registration.waiting = new Worker();
    const onReady = vi.fn();
    watchAppUpdate(onReady);
    await settle();
    expect(onReady).not.toHaveBeenCalled();
});

test("AC54: an open app asks again when it shows and when the server is newer, never while hidden", async () => {
    watchAppUpdate(vi.fn());
    await settle();
    hidden = true;
    document.dispatchEvent(new Event("visibilitychange"));
    expect(registration.update).not.toHaveBeenCalled();
    hidden = false;
    document.dispatchEvent(new Event("visibilitychange"));
    window.dispatchEvent(new Event(NEW_BUILD_EVENT));
    expect(registration.update).toHaveBeenCalledTimes(2);
});

test("AC54: the cleanup stops the checks", async () => {
    const stop = watchAppUpdate(vi.fn());
    await settle();
    stop();
    document.dispatchEvent(new Event("visibilitychange"));
    expect(registration.update).not.toHaveBeenCalled();
});

test("AC54: a development server registers no worker", async () => {
    vi.stubEnv("PROD", false);
    watchAppUpdate(vi.fn());
    await settle();
    expect(serviceWorker.register).not.toHaveBeenCalled();
});
