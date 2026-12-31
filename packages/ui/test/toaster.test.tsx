import { act, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

const real = await vi.importActual<typeof import("sonner")>("sonner");
let failures = 0;

// A fresh module for each test: it remembers the page that shows the toasts.
beforeEach(() => {
    vi.resetModules();
    vi.doMock("sonner", () => {
        if (failures-- > 0) throw new Error("offline");
        return real;
    });
});
afterEach(() => {
    failures = 0;
    real.toast.dismiss();
});

const open = () => import("../src/components/toaster");
const region = () => document.querySelector("section[aria-live]");

test("the toasts load after the page, and one that comes first still shows (FA16, DS-M01)", async () => {
    const { Toaster, toast } = await open();
    render(<Toaster />);
    expect(region()).toBeNull();
    act(() => toast.success("Perubahan disimpan"));
    await screen.findByText("Perubahan disimpan");
    expect(region()).not.toBeNull();
});

test("after a load that failed, the next toast loads the code again and shows", async () => {
    failures = 1;
    const { Toaster, toast } = await open();
    render(<Toaster />);
    await waitFor(() => expect(failures).toBeLessThan(1));
    expect(region()).toBeNull();
    act(() => toast.success("Divisi dihapus"));
    await screen.findByText("Divisi dihapus");
});
