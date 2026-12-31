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
