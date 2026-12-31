import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { InstallInvitation } from "./install-invitation";

const INVITE = "Pasang aplikasi ini agar lebih cepat dibuka dari layar utama.";
const STEPS = "Pilih Bagikan, lalu Tambah ke Layar Utama.";

beforeEach(() => {
    window.dispatchEvent(new Event("appinstalled")); // forgets the event of an earlier test
    localStorage.clear();
});
afterEach(() => vi.restoreAllMocks());

/** The event of Chromium: it is kept, and `prompt()` runs only in a click. */
function offerInstall() {
    const prompt = vi.fn(async () => {});
    const event = Object.assign(new Event("beforeinstallprompt", { cancelable: true }), { prompt });
    act(() => void window.dispatchEvent(event));
    return { event, prompt };
}
function onIos() {
    vi.spyOn(navigator, "userAgent", "get").mockReturnValue(
        "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Version/18.0 Mobile/15E148 Safari/604.1",
    );
}
function standalone() {
    vi.spyOn(window, "matchMedia").mockImplementation(
        (query) => ({ matches: query === "(display-mode: standalone)" }) as MediaQueryList, // reason: only `matches` is read
    );
}

test("an Android phone that names itself a Mac is not iOS", () => {
    vi.spyOn(navigator, "userAgent", "get").mockReturnValue(
        "Mozilla/5.0 (Linux; Android 15; Pixel 9) Mobile Safari/537.36",
    );
    vi.spyOn(navigator, "platform", "get").mockReturnValue("MacIntel");
    Object.defineProperty(navigator, "maxTouchPoints", { configurable: true, value: 5 });
    render(<InstallInvitation />);
    expect(screen.queryByText(STEPS)).toBeNull();
    offerInstall();
    screen.getByRole("button", { name: "Pasang" });
    Reflect.deleteProperty(navigator, "maxTouchPoints");
});

test("AC54: without an offer of the browser there is no invitation", () => {
    render(<InstallInvitation />);
    expect(screen.queryByText(INVITE)).toBeNull();
});

test("AC54: the offer is kept, and Pasang opens the prompt in the click (DS-EMP07)", async () => {
    render(<InstallInvitation />);
    const { event, prompt } = offerInstall();
    expect(event.defaultPrevented).toBe(true);
    screen.getByText(INVITE);
    expect(prompt).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: "Pasang" }));
    expect(prompt).toHaveBeenCalledOnce();
    expect(screen.queryByText(INVITE)).toBeNull(); // the event works once
});

test("AC54: an offer that came before the page shows is not lost", () => {
    offerInstall();
    render(<InstallInvitation />);
    screen.getByText(INVITE);
});

test("AC54: Nanti closes it for good, with a flag that holds no personal data (FS14, AB17)", async () => {
    const { unmount } = render(<InstallInvitation />);
    offerInstall();
    await userEvent.click(screen.getByRole("button", { name: "Nanti" }));
    expect(screen.queryByText(INVITE)).toBeNull();
    expect({ ...localStorage }).toEqual({ "hris-employee-install-dismissed": "1" });
    unmount();
    offerInstall();
    render(<InstallInvitation />);
    expect(screen.queryByText(INVITE)).toBeNull();
});

test("AC54: the installed app does not invite", () => {
    standalone();
    render(<InstallInvitation />);
    offerInstall();
    expect(screen.queryByText(INVITE)).toBeNull();
});

test("AC54: on iOS the steps replace the button (DS-EMP07)", async () => {
    onIos();
    render(<InstallInvitation />);
    screen.getByText(INVITE);
    screen.getByText(STEPS);
    expect(screen.queryByRole("button", { name: "Pasang" })).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Nanti" }));
    expect(screen.queryByText(STEPS)).toBeNull();
});

test("AC54: a browser that refuses storage still closes the invitation", async () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
        throw new Error("refused");
    });
    render(<InstallInvitation />);
    offerInstall();
    await userEvent.click(screen.getByRole("button", { name: "Nanti" }));
    expect(screen.queryByText(INVITE)).toBeNull();
});
