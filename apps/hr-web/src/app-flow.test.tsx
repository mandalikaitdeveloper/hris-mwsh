// From the signed-in layout to the sign-in pages and back, on the real route tree. Only server functions are fakes.
import { createQueryClient } from "@hris/web-core/query-client";
import { QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { createPageSession } from "#/components/layout/page-session";
import { routeTree } from "#/routeTree.gen";
import { session } from "../test/frame";
import { COMPANY } from "../test/mock-api";

const server = vi.hoisted(() => ({ read: vi.fn(), signIn: vi.fn(), code: vi.fn(), state: vi.fn() }));
vi.mock("#/lib/app-info", () => ({ appInfoFn: async () => ({ name: "Contoh HR", environment: "production" }) }));
vi.mock("#/features/session/current-session.functions", () => ({ currentSessionFn: server.read }));
vi.mock("#/features/session/sign-in.functions", () => ({
    liveSessionFn: async () => false,
    signInFn: server.signIn,
    signInStateFn: server.state,
    finishWithCodeFn: server.code,
    startOverFn: vi.fn(),
}));
vi.mock("#/features/session/start.functions", () => ({
    sidebarFn: async () => ({ collapsed: false }),
    saveSidebarFn: vi.fn(),
    rememberContextFn: vi.fn(async () => {}),
    startFn: vi.fn(),
}));

afterEach(() => {
    vi.clearAllMocks();
    vi.restoreAllMocks();
});

const PAGE = `/c/${COMPANY}?tab=2`;

async function open(address: string) {
    const queryClient = createQueryClient(() => {});
    const router = createRouter({
        routeTree,
        context: { queryClient, pageSession: createPageSession(queryClient) },
        history: createMemoryHistory({ initialEntries: [address] }),
    });
    await act(() => router.load());
    render(
        <QueryClientProvider client={queryClient}>
            <RouterProvider router={router} />
        </QueryClientProvider>,
    );
    return router;
}

/** The sign-in form of the person; after it, the session read answers. */
async function typeSignIn() {
    await userEvent.type(await screen.findByLabelText("Email atau Nama Pengguna"), "sari");
    await userEvent.type(screen.getByLabelText("Kata Sandi"), "rahasia");
    await userEvent.click(screen.getByRole("button", { name: "Masuk" }));
}
const signsIn = () => server.read.mockResolvedValue(session());
const atPage = (router: Awaited<ReturnType<typeof open>>) =>
    waitFor(() => expect(router.state.location.href).toBe(PAGE));

/** The address that the watcher and the first 401 write, from the real path of the end. */
function endedAddress() {
    const assign = vi.spyOn(window.location, "assign").mockImplementation(() => {});
    window.history.replaceState(null, "", PAGE);
    createPageSession(createQueryClient(() => {})).end("ended");
    return String(assign.mock.calls[0]?.[0]);
}

test("the guard of the layout writes a redirect that /login keeps, and that page opens after the sign-in", async () => {
    server.read.mockResolvedValue(null);
    server.signIn.mockImplementation(async () => {
        signsIn();
        return { next: "session" };
    });
    const router = await open(PAGE);
    expect(router.state.location.pathname).toBe("/login");
    await typeSignIn();
    await atPage(router);
});

test("AC33: the address of an ended session shows the alert, and its page opens after the sign-in", async () => {
    server.signIn.mockImplementation(async () => {
        signsIn();
        return { next: "session" };
    });
    server.read.mockResolvedValue(null);
    const router = await open(endedAddress());
    expect((await screen.findByRole("status")).textContent).toContain("Waktu masuk Anda sudah berakhir");
    await typeSignIn();
    await atPage(router);
});

test("the redirect stays over the code page", async () => {
    server.read.mockResolvedValue(null);
    server.signIn.mockResolvedValue({ next: "code" });
    server.state.mockResolvedValue({ next: "code", needs_password: false, has_device: false });
    server.code.mockImplementation(async () => {
        signsIn();
        return { next: "session" };
    });
    const router = await open(endedAddress());
    await typeSignIn();
    await userEvent.type(await screen.findByLabelText("Kode Verifikasi"), "123456");
    await userEvent.click(screen.getByRole("button", { name: "Lanjut" }));
    await atPage(router);
});
