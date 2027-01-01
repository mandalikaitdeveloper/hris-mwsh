import { afterEach, expect, test, vi } from "vitest";
import { createTabSync } from "./tab-sync";

const open: { close: () => void }[] = [];
afterEach(() => {
    for (const sync of open.splice(0)) sync.close();
    vi.unstubAllGlobals();
});

function tab(account: string, onKeys = vi.fn()) {
    const sync = createTabSync("test-app", account, onKeys);
    open.push(sync);
    return { sync, onKeys };
}

const delivered = () => new Promise((resolve) => setTimeout(resolve, 50));

test("another tab of the same Account gets the changed keys, never data (FD10)", async () => {
    const reload = vi.fn();
    vi.stubGlobal("window", { location: { reload } });
    const first = tab("acc-1");
    const second = tab("acc-1");
    await delivered();
    first.sync.changed(["company", "a"]);
    await delivered();
    expect(second.onKeys).toHaveBeenLastCalledWith([["company", "a"]]);
    expect(reload).not.toHaveBeenCalled();
});

test("a sign-in or sign-out of another Account loads the open tab again, once (FD10)", async () => {
    const reload = vi.fn();
    vi.stubGlobal("window", { location: { reload } });
    const first = tab("acc-1");
    await delivered();
    const other = tab("");
    other.sync.changed(["x"]);
    await delivered();
    expect(reload).toHaveBeenCalledOnce();
    expect(first.onKeys).not.toHaveBeenCalled();
});

test("the page hears of the reload before it runs, and only for another Account (FS14)", async () => {
    const order: string[] = [];
    vi.stubGlobal("window", { location: { reload: () => order.push("reload") } });
    const onReload = () => order.push("told");
    open.push(createTabSync("test-app", "acc-1", vi.fn(), onReload));
    const same = tab("acc-1");
    await delivered();
    expect(order).toEqual([]);
    same.sync.close(); // it would load again too
    tab("");
    await delivered();
    expect(order).toEqual(["told", "reload"]);
});

test("a message of another shape does nothing, and the next good one still counts (FT03)", async () => {
    const reload = vi.fn();
    vi.stubGlobal("window", { location: { reload } });
    const { onKeys } = tab("acc-1");
    const raw = new BroadcastChannel("hris-test-app"); // a tab of an older release
    open.push(raw);
    const wrong = [
        null,
        "acc-2",
        {},
        { account: "acc-2" },
        { account: 2, keys: [] },
        { keys: [["company"]] },
        { account: "acc-1", keys: "company" },
        { account: "acc-1", keys: ["company"] },
        { account: "acc-2", keys: [["company"], null] },
    ];
    for (const message of wrong) raw.postMessage(message);
    await delivered();
    expect(onKeys).not.toHaveBeenCalled();
    expect(reload).not.toHaveBeenCalled();
    raw.postMessage({ account: "acc-1", keys: [["company"]] });
    await delivered();
    expect(onKeys).toHaveBeenCalledExactlyOnceWith([["company"]]);
    raw.postMessage({ account: "acc-2", keys: [] });
    await delivered();
    expect(reload).toHaveBeenCalledOnce();
});
