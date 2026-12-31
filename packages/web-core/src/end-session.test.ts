import { QueryClient } from "@tanstack/react-query";
import { afterEach, expect, test, vi } from "vitest";
import { createEndSession } from "./end-session";
import { createTabSync } from "./tab-sync";

afterEach(() => vi.unstubAllGlobals());

function page(pathname: string, search = "") {
    const location = { pathname, search, assign: vi.fn(), reload: vi.fn() };
    const window = Object.assign(new EventTarget(), { location });
    vi.stubGlobal("window", window);
    return { location, window };
}

function setup(pathname: string, search?: string) {
    const shown = page(pathname, search);
    const queryClient = new QueryClient();
    queryClient.setQueryData(["employee"], { name: "Sari" });
    const tabs = { ended: vi.fn() };
    const end = createEndSession({ queryClient, tabs, signInPath: "/login" });
    return { ...shown, queryClient, tabs, end };
}

test("AC33: the cache goes, the other tabs hear it, and the sign-in opens with the way back", () => {
    const { end, queryClient, tabs, location } = setup("/c/1/divisions", "?status=active&page=2");
    end("ended");
    expect(queryClient.getQueryData(["employee"])).toBeUndefined();
    expect(tabs.ended).toHaveBeenCalledOnce();
    expect(location.assign).toHaveBeenCalledWith(
        "/login?reason=ended&redirect=%2Fc%2F1%2Fdivisions%3Fstatus%3Dactive%26page%3D2",
    );
});

test("five 401 at the same time make one navigation", () => {
    const { end, tabs, location } = setup("/group");
    for (let call = 0; call < 5; call += 1) end("ended");
    expect(location.assign).toHaveBeenCalledOnce();
    expect(tabs.ended).toHaveBeenCalledOnce();
});

test.each(["/login", "/login/code", "/login/setup"])("on the sign-in page %s nothing happens (AC35)", (pathname) => {
    const { end, queryClient, tabs, location } = setup(pathname);
    end("ended");
    expect(location.assign).not.toHaveBeenCalled();
    expect(tabs.ended).not.toHaveBeenCalled();
    expect(queryClient.getQueryData(["employee"])).toBeDefined();
});

test("a page whose path only starts like the sign-in is a page of the app", () => {
    const { end, location } = setup("/logins");
    end("ended");
    expect(location.assign).toHaveBeenCalledOnce();
});

test("an ended page that comes back from the history loads again, so it shows no data (AB17)", () => {
    const { end, window, location } = setup("/group");
    end("ended");
    window.dispatchEvent(Object.assign(new Event("pageshow"), { persisted: false }));
    expect(location.reload).not.toHaveBeenCalled();
    window.dispatchEvent(Object.assign(new Event("pageshow"), { persisted: true }));
    expect(location.reload).toHaveBeenCalledOnce();
});

test("AC34: the other tabs of the app load again, and this one hears nothing more", async () => {
    const { location } = page("/group");
    const mine = createTabSync("end-app", "acc-1", vi.fn());
    const other = createTabSync("end-app", "acc-1", vi.fn());
    const end = createEndSession({ queryClient: new QueryClient(), tabs: mine, signInPath: "/login" });
    await new Promise((resolve) => setTimeout(resolve, 50));
    end("ended");
    mine.ended(); // a second call on the closed channel does nothing
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(location.reload).toHaveBeenCalledOnce();
    other.close();
});
