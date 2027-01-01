import { AppError } from "@hris/web-core/app-error";
import { createQueryClient } from "@hris/web-core/query-client";
import { waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { ACCOUNT } from "../../../test/mock-api";
import { createPageSession } from "./page-session";

const assign = vi.fn();
const reload = vi.fn();
const heard: unknown[] = [];
let other: BroadcastChannel;

beforeEach(() => {
    setUrl("http://localhost:3201/c/1?tab=2");
    vi.spyOn(window.location, "assign").mockImplementation(assign);
    vi.spyOn(window.location, "reload").mockImplementation(reload);
    other = new BroadcastChannel("hris-hr");
    other.onmessage = ({ data }) => heard.push(data);
});
/** happy-dom only: it moves the address of the window without a navigation. */
const setUrl = (url: string) =>
    (window as unknown as { happyDOM: { setURL: (to: string) => void } }).happyDOM.setURL(url); // reason: a test global

afterEach(() => {
    other.close();
    heard.length = 0;
    vi.clearAllMocks();
    vi.restoreAllMocks();
});

const dead = () =>
    Promise.reject(
        new AppError({ status: 401, code: "unauthenticated", message: "x", details: [], requestId: "request-1" }),
    );
const TARGET = "/login?reason=ended&redirect=%2Fc%2F1%3Ftab%3D2";

function setup() {
    const queryClient = createQueryClient(() => page.end("ended"));
    const page = createPageSession(queryClient);
    const close = page.open(ACCOUNT);
    return { queryClient, page, close };
}

test("five reads with a 401 lead to one sign-in page that returns here (AC33, BR25)", async () => {
    const { queryClient, close } = setup();
    queryClient.setQueryData(["secret"], "data of Sari");
    await Promise.allSettled([1, 2, 3, 4, 5].map((n) => queryClient.query({ queryKey: [n], queryFn: dead })));
    expect(assign).toHaveBeenCalledExactlyOnceWith(TARGET);
    expect(queryClient.getQueryData(["secret"])).toBeUndefined();
    close();
});

test.each([
    ["the end of the session", (page: ReturnType<typeof setup>["page"]) => page.end("ended")],
    ["a sign-out", (page: ReturnType<typeof setup>["page"]) => page.leave()],
])("%s says that the page leaves before the address changes, so no draft can ask (FS14)", (_name, go) => {
    const { page, close } = setup();
    const told = vi.fn();
    page.onLeft(told);
    let known = false;
    assign.mockImplementationOnce(() => {
        known = page.hasLeft();
    });
    expect(page.hasLeft()).toBe(false);
    go(page);
    expect(assign).toHaveBeenCalledOnce();
    expect(known).toBe(true);
    expect(told).toHaveBeenCalledOnce();
    close();
});

test("a dead session on the sign-in page leaves nothing: the next sign-in shows its pages (AC35)", () => {
    setUrl("http://localhost:3201/login");
    const { page, close } = setup();
    page.end("ended");
    expect(assign).not.toHaveBeenCalled();
    expect(page.hasLeft()).toBe(false);
    close();
});

test("the end of a session reaches the other tabs (AC34, FD10)", async () => {
    const { page, close } = setup();
    page.end("ended");
    await waitFor(() => expect(heard).toContainEqual({ account: "", keys: [] }));
    close();
});

test("a refresh reads the keys again here and names them to the other tabs, without data (FD05, FD10)", async () => {
    const { queryClient, page, close } = setup();
    queryClient.setQueryData(["company", "group", "list"], "rows");
    queryClient.setQueryData(["other"], "rows");
    page.refresh(["company", "group"]);
    expect(queryClient.getQueryState(["company", "group", "list"])?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(["other"])?.isInvalidated).toBe(false);
    await waitFor(() => expect(heard).toContainEqual({ account: ACCOUNT, keys: [["company", "group"]] }));
    close();
    // An answer that arrives after the end of the page does not break on the closed channel.
    expect(() => page.refresh(["company", "group"])).not.toThrow();
});

test("a tab of the same Account keeps its page; a new or ended sign-in loads it again (AB16, AC34)", async () => {
    const { close } = setup();
    other.postMessage({ account: ACCOUNT, keys: [] });
    await new Promise((done) => setTimeout(done, 20));
    expect(reload).not.toHaveBeenCalled();
    other.postMessage({ account: "another-account", keys: [] });
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
    close();
});

test("a sign-out in another tab wins over a draft of this one (FS14, W1)", async () => {
    const { page, close } = setup();
    let known = false;
    reload.mockImplementationOnce(() => {
        known = page.hasLeft();
    });
    other.postMessage({ account: "", keys: [] });
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
    expect(known).toBe(true);
    close();
});

test("a sign-out clears the cache, tells the tabs, and loads the sign-in page without a reason (AC51, FS14)", async () => {
    const { queryClient, page, close } = setup();
    queryClient.setQueryData(["secret"], "data of Sari");
    page.leaving();
    // A read that answers 401 while the sign-out runs must not add its own navigation.
    page.end("ended");
    const listen = vi.spyOn(window, "addEventListener");
    page.leave();
    expect(assign).toHaveBeenCalledExactlyOnceWith("/login");
    expect(queryClient.getQueryData(["secret"])).toBeUndefined();
    await waitFor(() => expect(heard).toContainEqual({ account: "", keys: [] }));
    // Back from the history of the browser: the page loads again and the server decides (AB17).
    // Only the listener of this sign-out: the tests before this one left their own on the window.
    const [, restored] = listen.mock.calls.find(([type]) => type === "pageshow") ?? [];
    (restored as EventListener)(Object.assign(new Event("pageshow"), { persisted: true })); // reason: a function
    expect(reload).toHaveBeenCalledOnce();
    close();
});
