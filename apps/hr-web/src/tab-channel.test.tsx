// The tab channel across the parts of the app (FD10, AB16, AC34). The channel is real; only server functions are fakes.
import { createQueryClient } from "@hris/web-core/query-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, renderHook, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createPageSession } from "#/components/layout/page-session";
import { SignedIn } from "#/components/layout/signed-in";
import { SwitchReceive } from "#/features/session/components/switch-receive";
import { useSignedIn } from "#/features/session/components/use-signed-in";
import { renderAt, session } from "../test/frame";
import { COMPANY } from "../test/mock-api";

const server = vi.hoisted(() => ({ read: vi.fn(), signOut: vi.fn(), receive: vi.fn() }));
vi.mock("#/features/session/current-session.functions", () => ({ currentSessionFn: server.read }));
vi.mock("#/features/session/context-rights.functions", () => ({
    contextRightsFn: async () => ({ permissions: [], references: [] }),
}));
vi.mock("#/features/session/sign-out.functions", () => ({ signOutFn: server.signOut }));
vi.mock("#/features/session/switch.functions", () => ({ receiveSwitchFn: server.receive }));

const reload = vi.fn();
beforeEach(() => {
    vi.spyOn(window.location, "reload").mockImplementation(reload);
    vi.spyOn(window.location, "assign").mockImplementation(() => {});
    vi.spyOn(window.location, "replace").mockImplementation(() => {});
});
afterEach(() => {
    vi.clearAllMocks();
    vi.restoreAllMocks();
});

/** The signed-in layout of Sari, as one tab of the app holds it. */
async function openLayout() {
    const queryClient = createQueryClient(() => page.end("ended"));
    const page = createPageSession(queryClient);
    return renderAt(
        `/c/${COMPANY}`,
        () => (
            <SignedIn
                initial={session()}
                pageSession={page}
                appName="Contoh HR"
                environment="production"
                collapsed={false}
                onCollapsedChange={() => {}}
            >
                <p>isi halaman</p>
            </SignedIn>
        ),
        queryClient,
    );
}

const provider = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
);

test("AB16: a sign-in in another tab loads the open layout again", async () => {
    await openLayout();
    const { result } = renderHook(useSignedIn, { wrapper: provider });
    act(() => result.current());
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
});

test("AB16: a change from the other app in another tab loads the open layout again", async () => {
    await openLayout();
    server.receive.mockResolvedValue({ next: "code" });
    window.history.replaceState(null, "", "/switch/receive#key-1.state-1");
    render(<SwitchReceive />, { wrapper: provider });
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
});

test("AC34: a sign-out in one layout reaches another layout", async () => {
    server.signOut.mockResolvedValue(undefined);
    await openLayout();
    const second = await openLayout();
    // Two tabs of one Account open: neither loads again.
    await new Promise((done) => setTimeout(done, 20));
    expect(reload).not.toHaveBeenCalled();

    const [trigger] = within(second.container).getAllByRole("button", { name: /Sari Wulandari/ });
    await userEvent.click(trigger as HTMLElement); // reason: the sidebar comes first
    await userEvent.click(within(screen.getByRole("menu")).getByRole("menuitem", { name: "Keluar" }));
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
});
