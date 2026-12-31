// The joins between the parts that separate tasks built, on the real route tree and the real layouts. Only the server
// functions are fakes. A file of its own: the app renders the whole document, and React then needs a document that no
// other root marked as listened to.
import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { createMemoryHistory, createRouter, RouterProvider } from "@tanstack/react-router";
import { setupRouterSsrQueryIntegration } from "@tanstack/react-router-ssr-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createRouterContext } from "#/lib/router-context";
import { routeTree } from "#/routeTree.gen";
import { currentSessionFn } from "../session.functions";
import type { CurrentSession } from "../session.server";
import { liveSessionFn, signInFn } from "../sign-in.functions";

vi.mock("#/lib/app-info", () => ({ appInfoFn: vi.fn(async () => ({ name: "HRIS Karyawan" })) }));
vi.mock("../session.functions", () => ({ currentSessionFn: vi.fn(), signOutFn: vi.fn() }));
vi.mock("../sign-in.functions", () => ({ signInFn: vi.fn(), liveSessionFn: vi.fn() }));

const now = Date.now();
const budi: CurrentSession = {
    account_id: "33333333-3333-4333-8333-333333333333",
    name: "Budi Santoso",
    company_name: "PT Contoh Satu",
    hr_app_href: null,
    expires_at: null,
    idle_ends_at: new Date(now + 86_400_000).toISOString(),
    server_now: new Date(now).toISOString(),
};

beforeEach(() => vi.clearAllMocks());
afterEach(() => vi.restoreAllMocks());

/** The whole app in the browser, as `router.tsx` builds it. */
function openApp(address: string) {
    const context = createRouterContext();
    const history = createMemoryHistory({ initialEntries: [address] });
    const router = createRouter({ routeTree, context, history });
    setupRouterSsrQueryIntegration({ router, queryClient: context.queryClient });
    window.history.replaceState(null, "", address);
    render(<RouterProvider router={router} />, { container: document });
    return { router, context };
}

test("the sign-in page goes back to the page that the layout named (BR25)", async () => {
    vi.mocked(liveSessionFn).mockResolvedValue(false);
    vi.mocked(currentSessionFn).mockResolvedValue(budi);
    vi.mocked(signInFn).mockResolvedValue(undefined);
    const { router } = openApp("/login?reason=ended&redirect=%2F%3Ftab%3D1");
    await userEvent.type(await screen.findByLabelText("Email atau Nama Pengguna"), "budi");
    await userEvent.type(screen.getByLabelText("Kata Sandi"), "rahasia");
    await userEvent.click(screen.getByRole("button", { name: "Masuk" }));
    await waitFor(() => expect(router.state.location.href).toBe("/?tab=1"));
    await screen.findByRole("heading", { name: "Selamat datang, Budi Santoso" });
});

test("BR25: the end of a session leaves no strip and no data of the person", async () => {
    const assign = vi.spyOn(window.location, "assign").mockImplementation(() => {});
    vi.mocked(currentSessionFn).mockResolvedValueOnce(budi);
    const { context } = openApp("/");
    await screen.findByRole("heading", { name: "Selamat datang, Budi Santoso" });
    vi.mocked(currentSessionFn).mockRejectedValue(
        new AppError({
            status: 401,
            code: "unauthenticated",
            message: ERROR_TEXT.unauthenticated,
            details: [],
            requestId: "",
        }),
    );
    document.dispatchEvent(new Event("visibilitychange"));
    await waitFor(() => expect(assign).toHaveBeenCalledWith("/login?reason=ended&redirect=%2F"));
    expect(context.queryClient.getQueryData(["session"])).toBeUndefined();
    expect(screen.queryByText("Tidak ada koneksi. Anda belum dapat mengirim data.")).toBeNull();
    expect(screen.queryByRole("button", { name: "Muat Ulang" })).toBeNull();
});
