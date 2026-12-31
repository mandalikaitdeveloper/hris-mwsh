// The tab channel across the parts (FD10, AB16): the signed-in layout hears the sign-in form and the change from the
// HR app, over a real channel. Only the server functions are fakes.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import type { CurrentSession } from "../session.server";
import { signInFn } from "../sign-in.functions";
import { receiveSwitchFn } from "../switch.functions";
import { SignInForm } from "./sign-in-form";
import { SwitchReceive } from "./switch-receive";
import { useSessionEnd } from "./use-session-end";

vi.mock("#/lib/use-app-name", () => ({ useAppName: () => "HRIS Karyawan" }));
vi.mock("../session.functions", () => ({ currentSessionFn: vi.fn(), signOutFn: vi.fn() }));
vi.mock("../sign-in.functions", () => ({ signInFn: vi.fn() }));
vi.mock("../switch.functions", () => ({ receiveSwitchFn: vi.fn() }));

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

let reload: ReturnType<typeof vi.spyOn>;
beforeEach(() => {
    vi.clearAllMocks();
    reload = vi.spyOn(window.location, "reload").mockImplementation(() => {});
    vi.spyOn(window.location, "replace").mockImplementation(() => {});
});
afterEach(() => vi.restoreAllMocks());

const inProvider = (node: ReactNode) =>
    render(<QueryClientProvider client={new QueryClient()}>{node}</QueryClientProvider>);

/** An open signed-in tab of Budi, with the tab channel of the layout. */
function signedInTab() {
    function Tab() {
        useSessionEnd(budi, { endSession: vi.fn(), tabs: {} });
        return null;
    }
    inProvider(<Tab />);
}

test("AB16: a sign-in of another person loads the signed-in tab of Budi again", async () => {
    signedInTab();
    vi.mocked(signInFn).mockResolvedValue(undefined);
    inProvider(<SignInForm onSignedIn={() => {}} />);
    await userEvent.type(screen.getByLabelText("Email atau Nama Pengguna"), "sari");
    await userEvent.type(screen.getByLabelText("Kata Sandi"), "rahasia");
    expect(reload).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: "Masuk" }));
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
});

test("AB16: a change from the HR app loads the signed-in tab of Budi again", async () => {
    signedInTab();
    vi.mocked(receiveSwitchFn).mockResolvedValue({ signedIn: true });
    window.history.replaceState(null, "", "/switch/receive#key-1.state-1");
    inProvider(<SwitchReceive />);
    await waitFor(() => expect(reload).toHaveBeenCalledOnce());
});
