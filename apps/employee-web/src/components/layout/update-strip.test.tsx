import { NEW_BUILD_EVENT } from "@hris/web-core/server-fn-fetch";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { watchAppUpdate } from "#/lib/app-update";
import { UpdateStrip } from "./update-strip";

// The service worker itself is proven in `lib/app-update.test.ts`. Here only the strip is under test.
vi.mock("#/lib/app-update", () => ({ watchAppUpdate: vi.fn(() => () => {}) }));
afterEach(() => vi.restoreAllMocks());

test("a newer release shows a strip with Muat Ulang and never reloads by itself (FA15, DS-EMP06)", () => {
    const reload = vi.spyOn(window.location, "reload").mockImplementation(() => {});
    render(<UpdateStrip />);
    expect(screen.queryByRole("button", { name: "Muat Ulang" })).toBeNull();
    act(() => void window.dispatchEvent(new Event(NEW_BUILD_EVENT)));
    screen.getByRole("button", { name: "Muat Ulang" });
    expect(screen.getByRole("status").textContent).toContain("Versi baru tersedia.");
    expect(reload).not.toHaveBeenCalled();
});

test("AC54: a waiting version starts only with Muat Ulang (FA14, DS-EMP06)", async () => {
    const activate = vi.fn();
    vi.mocked(watchAppUpdate).mockImplementation((onReady) => {
        onReady(activate);
        return () => {};
    });
    render(<UpdateStrip />);
    screen.getByRole("status");
    expect(activate).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: "Muat Ulang" }));
    expect(activate).toHaveBeenCalledOnce();
});
