import { render, waitFor } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { beforeEach, expect, test, vi } from "vitest";
import type { RouterContext } from "#/lib/router-context";
import { currentSessionFn } from "../session.functions";
import type { CurrentSession } from "../session.server";
import { useSessionEnd } from "./use-session-end";

vi.mock("../session.functions", () => ({ currentSessionFn: vi.fn() }));
const read = vi.mocked(currentSessionFn);

beforeEach(() => vi.clearAllMocks());

const now = Date.now();
const session: CurrentSession = {
    account_id: "33333333-3333-4333-8333-333333333333",
    name: "Budi Santoso",
    company_name: "PT Contoh Satu",
    hr_app_href: null,
    expires_at: null,
    idle_ends_at: new Date(now + 86_400_000).toISOString(),
    server_now: new Date(now).toISOString(),
};

function mount() {
    const endSession = vi.fn();
    const tabs: RouterContext["tabs"] = {};
    function Probe() {
        useSessionEnd(session, { endSession, tabs });
        return null;
    }
    const view = render(
        <QueryClientProvider client={new QueryClient()}>
            <Probe />
        </QueryClientProvider>,
    );
    return { endSession, tabs, ...view };
}

const visible = () => document.dispatchEvent(new Event("visibilitychange"));
const restored = () => window.dispatchEvent(Object.assign(new Event("pageshow"), { persisted: true }));

test.each([
    ["a visible tab", visible],
    ["a page from the history", restored],
])("BR25: %s with a dead session ends it on the one path, asked in the background (S31)", async (_, sign) => {
    read.mockResolvedValue(null);
    const { endSession } = mount();
    expect(read).not.toHaveBeenCalled();
    sign();
    await waitFor(() => expect(endSession).toHaveBeenCalledWith("ended"));
    expect(read.mock.calls[0]?.[0]).toEqual({ data: { background: true } });
});

test("a live session ends nothing", async () => {
    read.mockResolvedValue(session);
    const { endSession } = mount();
    visible();
    await waitFor(() => expect(read).toHaveBeenCalled());
    await new Promise((resolve) => setTimeout(resolve));
    expect(endSession).not.toHaveBeenCalled();
});

test("FD10: the layout channel carries the account id, sits in the context, and closes with the layout", async () => {
    const other = new BroadcastChannel("hris-employee");
    const heard: unknown[] = [];
    other.onmessage = ({ data }) => heard.push(data);
    const { tabs, unmount } = mount();
    await waitFor(() => expect(heard).toContainEqual({ account: session.account_id, keys: [] }));
    expect(tabs.current).toBeDefined();
    unmount();
    expect(tabs.current).toBeUndefined();
    other.close();
});
