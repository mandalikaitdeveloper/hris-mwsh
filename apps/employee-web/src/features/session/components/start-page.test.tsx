import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { onlineManager, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import type { CurrentSession } from "../session.server";
import { signOutFn } from "../session.functions";
import { StartPage } from "./start-page";

vi.mock("../session.functions", () => ({ signOutFn: vi.fn() }));
const send = vi.mocked(signOutFn);
let replace: ReturnType<typeof vi.spyOn>;

beforeEach(() => {
    vi.clearAllMocks();
    replace = vi.spyOn(window.location, "replace").mockImplementation(() => {});
});
afterEach(() => {
    vi.restoreAllMocks();
    onlineManager.setOnline(true);
});

const session: CurrentSession = {
    account_id: "33333333-3333-4333-8333-333333333333",
    name: "Budi Santoso",
    company_name: "PT Contoh Satu",
    hr_app_href: null,
    expires_at: null,
    idle_ends_at: "2099-01-31T00:00:00Z",
    server_now: "2099-01-01T00:00:00Z",
};

function renderPage(change: Partial<CurrentSession> = {}) {
    const queryClient = new QueryClient();
    queryClient.setQueryData(["session"], session);
    const ended = vi.fn();
    render(
        <QueryClientProvider client={queryClient}>
            <StartPage session={{ ...session, ...change }} appName="HRIS Karyawan" tabs={{ current: { ended } }} />
        </QueryClientProvider>,
    );
    return { queryClient, ended };
}
const signOut = () => screen.getByRole("button", { name: "Keluar" });

test("the start page shows the app, the person, and the Company, with a 44px sign-out", () => {
    renderPage();
    screen.getByText("HRIS Karyawan");
    screen.getByRole("heading", { name: "Selamat datang, Budi Santoso" });
    screen.getByText("PT Contoh Satu");
    expect(signOut().className).toContain("h-11");
});

test("AC49: without a role there is no button for the HR app", () => {
    renderPage();
    expect(screen.queryByRole("link", { name: "Buka Aplikasi HR" })).toBeNull();
    expect(screen.queryByText("Buka Aplikasi HR")).toBeNull();
});

test("AC49: with a role the button opens the change of the HR app", () => {
    renderPage({ hr_app_href: "http://hr.test/switch" });
    const link = screen.getByRole("link", { name: "Buka Aplikasi HR" });
    expect(link.getAttribute("href")).toBe("http://hr.test/switch");
    expect(link.className).toContain("h-11");
});

test("AC51: a sign-out clears the cache, tells the tabs, and leaves with a full load", async () => {
    send.mockResolvedValue(undefined);
    const { queryClient, ended } = renderPage();
    await userEvent.click(signOut());
    await waitFor(() => expect(replace).toHaveBeenCalledWith("/login"));
    expect(ended).toHaveBeenCalledOnce();
    expect(queryClient.getQueryData(["session"])).toBeUndefined();
});

test("AB17: the page that the browser brings back loads again", async () => {
    const reload = vi.spyOn(window.location, "reload").mockImplementation(() => {});
    send.mockResolvedValue(undefined);
    const listen = vi.spyOn(window, "addEventListener");
    renderPage();
    await userEvent.click(signOut());
    await waitFor(() => expect(replace).toHaveBeenCalled());
    // Only the listener of this sign-out: the window keeps those of the tests before.
    const restored = listen.mock.calls.filter(([type]) => type === "pageshow").map(([, listener]) => listener);
    expect(restored).toHaveLength(1);
    (restored[0] as EventListener)(Object.assign(new Event("pageshow"), { persisted: false }));
    expect(reload).not.toHaveBeenCalled();
    (restored[0] as EventListener)(Object.assign(new Event("pageshow"), { persisted: true }));
    expect(reload).toHaveBeenCalledOnce();
});

test("a failure of the API still leaves: the web server removed the cookie", async () => {
    send.mockRejectedValue(
        new AppError({ status: 503, code: "unavailable", message: "x", details: [], requestId: "" }),
    );
    renderPage();
    await userEvent.click(signOut());
    await waitFor(() => expect(replace).toHaveBeenCalledWith("/login"));
});

test("DS-EMP05: without a network the person stays signed in and reads why", async () => {
    onlineManager.setOnline(false);
    send.mockRejectedValue(
        new AppError({
            status: 0,
            code: "no_connection",
            message: ERROR_TEXT.no_connection,
            details: [],
            requestId: "",
        }),
    );
    const { ended } = renderPage();
    await userEvent.click(signOut());
    expect((await screen.findByRole("alert")).textContent).toBe(ERROR_TEXT.no_connection);
    expect(replace).not.toHaveBeenCalled();
    expect(ended).not.toHaveBeenCalled();
});
